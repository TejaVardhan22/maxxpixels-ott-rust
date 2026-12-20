package service

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

type collectOTPEntry struct {
	Attempts  int
	OTP       string
	ExpiresAt time.Time
}

// ProducerDomainService manages producer onboarding, profile editing, password resets, collect submissions, and producer portal analytics.
type ProducerDomainService struct {
	jwtSecret string
	repo      repositories.ProducerAdminRepository
	email     *notification.EmailSender

	async        *async.Dispatcher
	allowRate    func(context.Context, string, int64, time.Duration) (bool, int64)
	collectOTPMu sync.RWMutex
	collectOTPs  map[string]collectOTPEntry
}

// NewProducerDomainService creates a ProducerDomainService.
func NewProducerDomainService(
	repo repositories.ProducerAdminRepository,
	email *notification.EmailSender,

	asyncDispatcher *async.Dispatcher,
	jwtSecret string,
	rateStore httpx.RateLimitStore,
) *ProducerDomainService {
	return &ProducerDomainService{
		jwtSecret: jwtSecret,
		repo:      repo,
		email:     email,

		async:       asyncDispatcher,
		allowRate:   httpx.NewRateLimiter(rateStore),
		collectOTPs: make(map[string]collectOTPEntry),
	}
}

func producerLoginURL() string {
	loginURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PRODUCER_PORTAL_URL")), "/")
	if loginURL == "" {
		return "https://producer.maxxpixels.com/login"
	}
	if !strings.HasSuffix(loginURL, "/login") {
		return loginURL + "/login"
	}
	return loginURL
}

func (s *ProducerDomainService) ListProducers(ctx context.Context) (map[string]interface{}, error) {
	rows, err := s.repo.ListProducers(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": rows, "items": rows, "total": len(rows)}, nil
}

func (s *ProducerDomainService) GetProducer(ctx context.Context, id int64) (map[string]interface{}, error) {
	row, err := s.repo.GetProducerByID(ctx, id)
	if err != nil {
		return nil, NotFoundErr("not found")
	}
	return row, nil
}

func (s *ProducerDomainService) ListProducerContent(ctx context.Context, producerID int64) (map[string]interface{}, error) {
	rows, err := s.repo.ListProducerContent(ctx, producerID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": rows, "items": rows, "total": len(rows)}, nil
}

func (s *ProducerDomainService) SetProducerApproval(ctx context.Context, id int64, approve bool) (map[string]interface{}, error) {
	return s.SetProducerApprovalWithReason(ctx, id, approve, "")
}

func (s *ProducerDomainService) SetProducerApprovalWithReason(ctx context.Context, id int64, approve bool, reason string) (map[string]interface{}, error) {
	status := "APPROVED"
	if !approve {
		status = "REJECTED"
	}
	if err := s.repo.UpdateProducerStatusWithReason(ctx, id, status, reason, time.Now().UTC()); err != nil {
		return nil, err
	}
	return map[string]interface{}{"id": id, "status": status, "reason": reason}, nil
}

func (s *ProducerDomainService) ListContentSubmissions(ctx context.Context, status string) (map[string]interface{}, error) {
	rows, err := s.repo.ListContentSubmissions(ctx, status)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"submissions": rows, "data": rows, "items": rows, "total": len(rows)}, nil
}

func (s *ProducerDomainService) CountPendingSubmissions(ctx context.Context) (int64, error) {
	return s.repo.CountPendingSubmissions(ctx)
}

func (s *ProducerDomainService) ReviewContentSubmission(ctx context.Context, id int64, approve bool, reason string) (map[string]interface{}, error) {
	if id <= 0 {
		return nil, BadRequestErr("invalid submission id")
	}
	if err := s.repo.ReviewContentSubmission(ctx, id, approve, reason, time.Now().UTC()); err != nil {
		return nil, err
	}
	status := "APPROVED"
	if !approve {
		status = "REJECTED"
	}
	return map[string]interface{}{"status": "ok", "id": id, "reviewStatus": status}, nil
}

func (s *ProducerDomainService) ResetProducerPassword(ctx context.Context, id int64, requestedPw string) (map[string]interface{}, error) {
	newPw := strings.TrimSpace(requestedPw)
	if newPw == "" {
		newPw = cryptorand.Text()
	}
	hash, err := portalPasswordHash(newPw)
	if err != nil {
		return nil, err
	}
	email, err := s.repo.ResetProducerPassword(ctx, id, string(hash))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundErr("producer account not found")
	}
	if err != nil {
		return nil, err
	}
	if email != "" && s.email != nil {
		subj, msg := notification.ProducerPasswordResetEmail(email, newPw, producerLoginURL())
		if s.async != nil {
			s.async.Go("email.producer.reset_password", func(bg context.Context) {
				if err := s.email.Send(bg, email, subj, msg); err != nil {
					s.repo.RecordNotificationHistory(bg, "EMAIL", email, subj, "Password reset sent", "failed", err.Error())
				} else {
					s.repo.RecordNotificationHistory(bg, "EMAIL", email, subj, "Password reset sent", "sent", "ok")
				}
			})
		} else {
			if err := s.email.Send(ctx, email, subj, msg); err != nil {
				s.repo.RecordNotificationHistory(ctx, "EMAIL", email, subj, "Password reset sent", "failed", err.Error())
			} else {
				s.repo.RecordNotificationHistory(ctx, "EMAIL", email, subj, "Password reset sent", "sent", "ok")
			}
		}
	}
	return map[string]interface{}{"status": "ok", "email": email, "newPassword": newPw}, nil
}

func (s *ProducerDomainService) OnboardProducer(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	getS := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := body[k]; ok && v != nil {
				sv := strings.TrimSpace(fmt.Sprintf("%v", v))
				if sv != "" && sv != "<nil>" {
					return sv
				}
			}
		}
		return ""
	}
	getF := func(keys ...string) float64 {
		for _, k := range keys {
			if v, ok := body[k]; ok {
				switch t := v.(type) {
				case float64:
					return t
				case int:
					return float64(t)
				case int64:
					return float64(t)
				case string:
					if n, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
						return n
					}
				}
			}
		}
		return 0
	}

	studioName := getS("studioName", "companyName", "studio_name", "company_name")
	if studioName == "" {
		return nil, BadRequestErr("studioName required")
	}
	producerName := getS("producerName", "contactPerson", "producer_name", "contact_person", "fullName")
	contactEmail := strings.ToLower(getS("contactEmail", "contact_email", "email", "producerEmail", "producer_email"))
	phone := getS("contactPhone", "phone", "phoneNumber", "mobile", "mobileNumber")
	pan := getS("panNumber", "pan_number")
	aadhar := getS("aadharNumber", "aadhaarNumber", "aadhar_number")
	gst := getS("gstNumber", "gst_number")
	bankName := getS("bankName", "bank_name")
	bankAcc := getS("bankAccountNumber", "bank_account_number", "accountNumber")
	ifsc := getS("ifscCode", "ifsc_code", "bankIfsc")
	panDoc := getS("panDocUrl", "pan_doc_url", "panDocument")
	aadharDoc := getS("aadharDocUrl", "aadhar_doc_url", "aadhaarDocUrl", "aadharDocument")
	bankDoc := getS("bankDocUrl", "bank_doc_url", "bankDocument")
	agreementDoc := getS("agreementUrl", "agreement_url", "signedAgreementUrl", "signed_agreement_url", "agreementDocument")
	revShare := getF("defaultRevenueSharePercentage", "revenueSharePercent", "revenue_share_percent", "revenueShare")
	if revShare <= 0 {
		revShare = 70
	}

	email := contactEmail
	if email == "" {
		slug := strings.ToLower(studioName)
		var b strings.Builder
		prevDash := false
		for _, ch := range slug {
			if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
				b.WriteRune(ch)
				prevDash = false
			} else if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
		base := strings.Trim(b.String(), "-")
		if base == "" {
			base = "producer"
		}
		email = base + "@studio.maxxpixels.com"
		if s.repo.EmailExists(ctx, email) {
			email = fmt.Sprintf("%s-%d@studio.maxxpixels.com", base, time.Now().Unix()%10000)
		}
	}

	rawPw := cryptorand.Text()
	hash, err := portalPasswordHash(rawPw)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()

	profile := map[string]interface{}{
		"company_name": studioName, "studio_name": studioName,
		"contact_person": producerName, "email": email, "phone": phone,
		"pan_number": pan, "aadhar_number": aadhar, "gst_number": gst,
		"bank_name": bankName, "bank_account_number": bankAcc, "ifsc_code": ifsc, "bank_ifsc": ifsc,
		"pan_doc_url": panDoc, "aadhar_doc_url": aadharDoc, "bank_doc_url": bankDoc,
		"agreement_url": agreementDoc, "signed_agreement_url": agreementDoc,
		"revenue_share": revShare, "revenue_share_percent": revShare,
		"status": "APPROVED", "kyc_status": "PENDING", "onboarding_status": "COMPLETED", "is_active": true,
		"updated_at": now,
	}

	existingID, _, err := s.repo.OnboardProducer(ctx, email, studioName, producerName, phone, string(hash), profile, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, BadRequestErr("This account cannot be onboarded as a producer")
	}
	if err != nil {
		return nil, err
	}

	if s.email != nil {
		subj, emailBody := notification.ProducerOnboardEmail(studioName, email, rawPw, producerLoginURL())
		if s.async != nil {
			s.async.Go("email.producer.onboard", func(bg context.Context) {
				if err := s.email.Send(bg, email, subj, emailBody); err != nil {
					s.repo.RecordNotificationHistory(bg, "EMAIL", email, subj, "Login details sent", "failed", err.Error())
				} else {
					s.repo.RecordNotificationHistory(bg, "EMAIL", email, subj, "Login details sent", "sent", "ok")
				}
			})
		} else {
			if err := s.email.Send(ctx, email, subj, emailBody); err != nil {
				s.repo.RecordNotificationHistory(ctx, "EMAIL", email, subj, "Login details sent", "failed", err.Error())
			} else {
				s.repo.RecordNotificationHistory(ctx, "EMAIL", email, subj, "Login details sent", "sent", "ok")
			}
		}
	}

	return map[string]interface{}{
		"id": existingID, "studioName": studioName, "companyName": studioName, "producerName": producerName,
		"contactEmail": email, "contactPhone": phone, "loginEmail": email, "loginPassword": rawPw,
		"defaultRevenueSharePercentage": revShare, "status": "APPROVED",
	}, nil
}

func (s *ProducerDomainService) UpdateProducerDetails(ctx context.Context, id int64, body map[string]interface{}) (map[string]interface{}, error) {
	hasKey := func(keys ...string) bool {
		for _, k := range keys {
			if _, ok := body[k]; ok {
				return true
			}
		}
		return false
	}
	getS := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := body[k]; ok && v != nil {
				sv := strings.TrimSpace(fmt.Sprintf("%v", v))
				if sv != "" && sv != "<nil>" {
					return sv
				}
			}
		}
		return ""
	}
	getF := func(keys ...string) (float64, bool) {
		for _, k := range keys {
			if v, ok := body[k]; ok && v != nil {
				switch t := v.(type) {
				case float64:
					return t, true
				case int:
					return float64(t), true
				case int64:
					return float64(t), true
				case string:
					if n, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
						return n, true
					}
				}
			}
		}
		return 0, false
	}

	newEmail := ""
	if hasKey("contactEmail", "contact_email", "email") {
		newEmail = strings.ToLower(getS("contactEmail", "contact_email", "email"))
	}
	hasProfile, userID, conflict, err := s.repo.CheckProducerUpdateTarget(ctx, id, newEmail)
	if err != nil {
		return nil, NotFoundErr("producer not found")
	}
	if conflict {
		return nil, ConflictErr("email already in use by another account")
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{"updated_at": now}
	if hasKey("studioName", "companyName", "studio_name", "company_name") {
		v := getS("studioName", "companyName", "studio_name", "company_name")
		updates["company_name"] = v
		updates["studio_name"] = v
	}
	if hasKey("producerName", "contactPerson", "producer_name", "contact_person", "fullName") {
		updates["contact_person"] = getS("producerName", "contactPerson", "producer_name", "contact_person", "fullName")
	}
	if newEmail != "" {
		updates["email"] = newEmail
	}
	newPhone := ""
	if hasKey("contactPhone", "phone", "phoneNumber", "mobile", "mobileNumber") {
		newPhone = getS("contactPhone", "phone", "phoneNumber", "mobile", "mobileNumber")
		updates["phone"] = newPhone
		updates["phone_number"] = newPhone
	}
	if hasKey("aadharNumber", "aadhaarNumber", "aadhar_number") {
		updates["aadhar_number"] = getS("aadharNumber", "aadhaarNumber", "aadhar_number")
	}
	if hasKey("panNumber", "pan_number") {
		updates["pan_number"] = getS("panNumber", "pan_number")
	}
	if hasKey("gstNumber", "gst_number") {
		updates["gst_number"] = getS("gstNumber", "gst_number")
	}
	if hasKey("bankName", "bank_name") {
		updates["bank_name"] = getS("bankName", "bank_name")
	}
	if hasKey("bankAccountNumber", "bank_account_number", "accountNumber") {
		updates["bank_account_number"] = getS("bankAccountNumber", "bank_account_number", "accountNumber")
	}
	if hasKey("ifscCode", "ifsc_code", "bankIfsc") {
		v := getS("ifscCode", "ifsc_code", "bankIfsc")
		updates["ifsc_code"] = v
		updates["bank_ifsc"] = v
	}
	if hasKey("panDocUrl", "pan_doc_url", "panDocument") {
		updates["pan_doc_url"] = getS("panDocUrl", "pan_doc_url", "panDocument")
	}
	if hasKey("aadharDocUrl", "aadhar_doc_url", "aadhaarDocUrl", "aadharDocument") {
		updates["aadhar_doc_url"] = getS("aadharDocUrl", "aadhar_doc_url", "aadhaarDocUrl", "aadharDocument")
	}
	if hasKey("bankDocUrl", "bank_doc_url", "bankDocument") {
		updates["bank_doc_url"] = getS("bankDocUrl", "bank_doc_url", "bankDocument")
	}
	if hasKey("agreementUrl", "agreement_url", "signedAgreementUrl", "signed_agreement_url", "agreementDocument") {
		v := getS("agreementUrl", "agreement_url", "signedAgreementUrl", "signed_agreement_url", "agreementDocument")
		updates["agreement_url"] = v
		updates["signed_agreement_url"] = v
	}
	if revShare, ok := getF("defaultRevenueSharePercentage", "revenueSharePercent", "revenue_share_percent", "revenueShare"); ok {
		updates["revenue_share"] = revShare
		updates["revenue_share_percent"] = revShare
	}
	if hasKey("status") {
		if st := strings.ToUpper(getS("status")); st != "" {
			updates["status"] = st
		}
	}
	if hasKey("kycStatus", "kyc_status") {
		if ks := strings.ToUpper(getS("kycStatus", "kyc_status")); ks != "" {
			updates["kyc_status"] = ks
		}
	}

	userUpdates := map[string]interface{}{"updated_at": now}
	if newEmail != "" {
		userUpdates["email"] = newEmail
	}
	if v, ok := updates["contact_person"].(string); ok && v != "" {
		userUpdates["full_name"] = v
	}
	if hasKey("contactPhone", "phone", "phoneNumber", "mobile", "mobileNumber") {
		if strings.TrimSpace(newPhone) == "" {
			userUpdates["phone"] = nil
		} else {
			userUpdates["phone"] = newPhone
		}
	}

	return s.repo.UpdateProducerProfile(ctx, id, hasProfile, userID, updates, userUpdates, now)
}

func (s *ProducerDomainService) GetProducerPortalAnalytics(ctx context.Context, uid, selectedID int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	profile, pid, err := s.repo.GetProducerByRequestUser(ctx, uid)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) || pid == 0 {
		return nil, NotFoundErr("There is no active, approved producer profile linked to this account. Ask your MaxxPixels administrator to check your producer profile.")
	}
	rows, err := s.repo.ListProducerAnalyticsContent(ctx, pid)
	if err != nil {
		return nil, err
	}

	var totalViews, uniqueViews, adImpressions, vastAds int64
	var watchHours float64
	for i := range rows {
		rows[i].WatchHours = math.Round(rows[i].WatchHours*100) / 100
		totalViews += rows[i].TotalViews
		uniqueViews += rows[i].UniqueViews
		adImpressions += rows[i].AdImpressions
		vastAds += rows[i].VastAdsPlayed
		watchHours += rows[i].WatchHours
	}
	totalSubmissions := int64(len(rows))
	watchHours = math.Round(watchHours*100) / 100
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthlyViews := s.repo.GetProducerMonthlyViews(ctx, pid, monthStart, now.Add(time.Nanosecond))

	if selectedID > 0 {
		owned := false
		for _, item := range rows {
			if item.ID == selectedID {
				owned = true
				break
			}
		}
		if !owned {
			selectedID = 0
		}
	}
	if selectedID == 0 && len(rows) > 0 {
		selectedID = rows[0].ID
	}
	series := make([]map[string]interface{}, 0)
	if selectedID > 0 {
		series = make([]map[string]interface{}, 14)
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(7)
		for idx := 0; idx < 14; idx++ {
			offset := 13 - idx
			slot := idx
			g.Go(func() error {
				day := time.Now().AddDate(0, 0, -offset)
				start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
				end := start.Add(24 * time.Hour)
				views, uniq, ads, wh := s.repo.GetProducerDailySeriesPoint(gctx, selectedID, start, end)
				series[slot] = map[string]interface{}{
					"label": start.Format("02 Jan"), "views": views, "uniqueViews": uniq,
					"watchHours": wh, "adsRun": ads,
				}
				return nil
			})
		}
		_ = g.Wait()
	}

	return map[string]interface{}{
		"success": true,
		"profile": profile,
		"summary": map[string]interface{}{
			"totalSubmissions": totalSubmissions, "totalViews": totalViews, "monthlyViews": monthlyViews, "uniqueViews": uniqueViews,
			"watchHours": watchHours, "totalAdImpressions": adImpressions, "vastAdsPlayed": vastAds,
			"adsGateUniqueViews": 1000,
		},
		"content":           rows,
		"selectedContentId": selectedID,
		"series":            series,
	}, nil
}

func (s *ProducerDomainService) GetProducerPortalContent(ctx context.Context, uid, contentID int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	_, pid, err := s.repo.GetProducerByRequestUser(ctx, uid)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) || pid == 0 {
		return nil, NotFoundErr("producer profile not found")
	}
	if contentID > 0 {
		if !s.repo.IsContentOwnedByProducer(ctx, pid, contentID) {
			return nil, ForbiddenErr("content does not belong to producer")
		}
		tv, uv, adImp, adsRun, wh := s.repo.GetProducerContentPerformance(ctx, contentID)
		return map[string]interface{}{
			"contentId": contentID, "totalViews": tv, "uniqueViews": uv, "watchHours": wh,
			"adImpressions": adImp, "vastAdsPlayed": adImp, "adsRun": adsRun,
			"adsGateUniqueViews": 1000, "adsEnabled": uv >= 1000,
		}, nil
	}
	rows, err := s.repo.ListProducerContent(ctx, pid)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": rows, "items": rows, "total": len(rows)}, nil
}

func normalizeCollectDigits(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if len(digits) > 10 {
		digits = digits[len(digits)-10:]
	}
	return digits
}

func (s *ProducerDomainService) CollectSendOTP(ctx context.Context, rawPhone string) (map[string]interface{}, error) {
	digits := normalizeCollectDigits(rawPhone)
	if len(digits) < 10 {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Please enter a valid 10-digit mobile number."})
	}
	if allowed, _ := s.allowRate(ctx, "otp-dispatch:+91"+digits, 3, time.Minute); !allowed {
		return nil, NewServiceJSONError(http.StatusTooManyRequests, map[string]interface{}{"success": false, "message": "Too many OTP requests. Try again shortly."})
	}
	n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(900000))
	if err != nil {
		return nil, NewServiceError(503, "OTP service unavailable")
	}
	otp := fmt.Sprintf("%06d", 100000+n.Int64())

	now := time.Now().UTC()
	s.collectOTPMu.Lock()
	if s.collectOTPs == nil {
		s.collectOTPs = make(map[string]collectOTPEntry)
	}
	for k, v := range s.collectOTPs {
		if now.After(v.ExpiresAt) {
			delete(s.collectOTPs, k)
		}
	}
	s.collectOTPs[digits] = collectOTPEntry{OTP: otp, ExpiresAt: now.Add(10 * time.Minute)}
	s.collectOTPMu.Unlock()

	authKey := strings.TrimSpace(os.Getenv("MSG91_AUTH_KEY"))
	templateID := strings.TrimSpace(os.Getenv("MSG91_TEMPLATE_ID"))
	senderID := strings.TrimSpace(os.Getenv("MSG91_SENDER_ID"))
	if senderID == "" {
		senderID = "MAXXPX"
	}
	if authKey != "" && templateID != "" && s.async != nil {
		formattedMobile := "91" + digits
		if !s.async.Go("collect.send_otp", func(bg context.Context) {
			payload := map[string]interface{}{
				"template_id": templateID, "sender": senderID, "short_url": "0",
				"mobiles": formattedMobile, "otp": otp, "var1": otp,
			}
			b, _ := json.Marshal(payload)
			req, rErr := http.NewRequestWithContext(bg, http.MethodPost, "https://control.msg91.com/api/v5/flow/", strings.NewReader(string(b)))
			if rErr != nil {
				return
			}
			req.Header.Set("authkey", authKey)
			req.Header.Set("Content-Type", "application/json")
			client := &http.Client{Timeout: 10 * time.Second}
			if res, dErr := client.Do(req); dErr == nil {
				_ = res.Body.Close()
			}
		}) {
			return nil, NewServiceError(http.StatusServiceUnavailable, "OTP delivery queue is busy. Try again shortly.")
		}
	}
	return map[string]interface{}{"success": true, "message": "OTP sent"}, nil
}

func (s *ProducerDomainService) CollectVerifyOTP(ctx context.Context, rawPhone, otp string) (map[string]interface{}, error) {
	digits := normalizeCollectDigits(rawPhone)
	code := strings.TrimSpace(otp)
	if len(digits) < 10 || len(code) < 4 {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Valid mobile number and OTP required."})
	}
	s.collectOTPMu.Lock()
	entry, ok := s.collectOTPs[digits]
	if ok && time.Now().UTC().After(entry.ExpiresAt) {
		delete(s.collectOTPs, digits)
		ok = false
	}
	if ok {
		switch {
		case entry.OTP == code:
			delete(s.collectOTPs, digits)
		default:
			entry.Attempts++
			if entry.Attempts >= 5 {
				delete(s.collectOTPs, digits)
			} else {
				s.collectOTPs[digits] = entry
			}
			ok = false
		}
	}
	s.collectOTPMu.Unlock()

	if !ok {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Invalid or expired OTP."})
	}

	claims := jwt.MapClaims{
		"phone":   "+91" + digits,
		"purpose": "producer_collect",
		"exp":     time.Now().UTC().Add(30 * time.Minute).Unix(),
		"iat":     time.Now().UTC().Unix(),
	}
	if strings.TrimSpace(s.jwtSecret) == "" {
		return nil, NewServiceError(503, "Phone verification is unavailable")
	}
	tokStr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, NewServiceJSONError(500, map[string]interface{}{"success": false, "message": "Failed to generate verification token"})
	}
	return map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"otpToken": tokStr,
			"phone":    "+91" + digits,
		},
	}, nil
}

func (s *ProducerDomainService) CollectSubmit(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	otpTok, _ := body["otpToken"].(string)
	otpTok = strings.TrimSpace(otpTok)
	if otpTok == "" {
		return nil, NewServiceJSONError(401, map[string]interface{}{"success": false, "message": "Phone verification token is required."})
	}
	parsedTok, err := jwt.Parse(otpTok, func(t *jwt.Token) (interface{}, error) {
		if strings.TrimSpace(s.jwtSecret) == "" {
			return nil, errors.New("JWT signing secret missing")
		}
		return []byte(s.jwtSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || parsedTok == nil || !parsedTok.Valid {
		return nil, NewServiceJSONError(401, map[string]interface{}{"success": false, "message": "Invalid or expired phone verification token."})
	}
	claims, _ := parsedTok.Claims.(jwt.MapClaims)
	if purpose, _ := claims["purpose"].(string); purpose != "producer_collect" {
		return nil, NewServiceJSONError(401, map[string]interface{}{"success": false, "message": "Invalid verification token purpose."})
	}
	verifiedPhone, _ := claims["phone"].(string)

	strField := func(k string) string {
		if v, ok := body[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	title := strField("title")
	producerName := strField("producerName")
	productionName := strField("productionName")
	emailIDs := strField("emailIds")
	posterURL := strField("posterUrl")
	driveLink := strField("googleDriveLink")
	if title == "" || producerName == "" || productionName == "" || emailIDs == "" || posterURL == "" || driveLink == "" {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Missing required submission fields."})
	}
	contactPhone := strField("contactPhone")
	if contactPhone == "" {
		contactPhone = verifiedPhone
	}
	contentType := strField("contentType")
	if contentType == "" {
		contentType = "MOVIE"
	}
	rawTok := make([]byte, 16)
	_, _ = cryptorand.Read(rawTok)
	kycToken := hex.EncodeToString(rawTok)

	now := time.Now().UTC()
	row := map[string]interface{}{
		"content_type":           strings.ToUpper(contentType),
		"title":                  title,
		"language":               strField("language"),
		"one_line_brief":         strField("oneLineBrief"),
		"producer_name":          producerName,
		"production_name":        productionName,
		"producer_contact_phone": contactPhone,
		"producer_email":         emailIDs,
		"phone_verified":         true,
		"poster_1_url":           posterURL,
		"poster_2_url":           strField("bannerUrl"),
		"trailer_url":            strField("trailerUrl"),
		"google_drive_link":      driveLink,
		"status":                 "PENDING",
		"kyc_token":              kycToken,
		"created_at":             now,
		"updated_at":             now,
	}
	if s.repo == nil {
		return nil, NewServiceJSONError(500, map[string]interface{}{"success": false, "message": "Submission repository unavailable"})
	}
	id, err := s.repo.CreateCollectSubmission(ctx, row)
	if err != nil {
		return nil, fmt.Errorf("create producer submission: %w", err)
	}
	return map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"id":       id,
			"kycToken": kycToken,
			"status":   "PENDING",
		},
	}, nil
}

func (s *ProducerDomainService) CollectStatus(ctx context.Context, token string) (map[string]interface{}, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Token is required."})
	}
	if s.repo == nil {
		return nil, NewServiceJSONError(404, map[string]interface{}{"success": false, "message": "Submission not found."})
	}
	row, err := s.repo.GetCollectSubmissionByToken(ctx, token)
	if err != nil || row == nil {
		return nil, NewServiceJSONError(404, map[string]interface{}{"success": false, "message": "Submission link not found or expired."})
	}
	status := make(map[string]interface{})
	for _, field := range []string{"id", "contentType", "title", "productionName", "producerName", "status", "oneLineBrief", "reviewNotes"} {
		if value, ok := row[field]; ok {
			status[field] = value
		}
	}
	return map[string]interface{}{"success": true, "data": status}, nil
}

func (s *ProducerDomainService) CollectKYC(ctx context.Context, token string, body map[string]interface{}) (map[string]interface{}, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Token is required."})
	}
	if s.repo == nil {
		return nil, NewServiceJSONError(500, map[string]interface{}{"success": false, "message": "Submission repository unavailable"})
	}
	strField := func(k string) string {
		if v, ok := body[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	accepted, _ := body["agreementAccepted"].(bool)
	signedName := strField("agreementSignedName")
	aadhaar := strField("aadhaarNumber")
	aadhaarDoc := strField("aadhaarDocLink")
	pan := strings.ToUpper(strField("panNumber"))
	panDoc := strField("panDocLink")
	holder := strField("bankAccountHolder")
	acctNum := strField("bankAccountNumber")
	ifsc := strings.ToUpper(strField("bankIfscCode"))
	bankName := strField("bankName")
	if !accepted || signedName == "" || aadhaar == "" || aadhaarDoc == "" || pan == "" || panDoc == "" || holder == "" || acctNum == "" || ifsc == "" || bankName == "" {
		return nil, NewServiceJSONError(400, map[string]interface{}{"success": false, "message": "Please complete Agreement and all required KYC & bank details."})
	}
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"agreement_accepted":    true,
		"agreement_signed_name": signedName,
		"agreement_signed_at":   now,
		"agreement_status":      "SIGNED",
		"aadhaar_number":        aadhaar,
		"aadhaar_doc_link":      aadhaarDoc,
		"pan_number":            pan,
		"pan_doc_link":          panDoc,
		"bank_account_holder":   holder,
		"bank_account_number":   acctNum,
		"bank_ifsc_code":        ifsc,
		"bank_name":             bankName,
		"bank_cheque_link":      strField("bankChequeLink"),
		"status":                "KYC_SUBMITTED",
		"updated_at":            now,
	}
	if err := s.repo.UpdateCollectSubmissionKYC(ctx, token, updates); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NewServiceJSONError(404, map[string]interface{}{"success": false, "message": "Submission link is expired or closed for KYC changes."})
		}
		return nil, fmt.Errorf("update submission KYC: %w", err)
	}
	return map[string]interface{}{
		"success": true,
		"message": "Agreement & KYC submitted successfully",
		"data":    map[string]interface{}{"status": "KYC_SUBMITTED"},
	}, nil
}
