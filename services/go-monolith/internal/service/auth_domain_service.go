package service

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

type loginOTPStore interface {
	StoreLoginOTP(ctx context.Context, key, code string, ttl time.Duration) error
	ConsumeLoginOTP(ctx context.Context, key, code string) (string, error)
}

type tvPairSession struct {
	Code         string                 `json:"code"`
	DeviceName   string                 `json:"deviceName"`
	Platform     string                 `json:"platform"`
	Status       string                 `json:"status"`
	UserID       int64                  `json:"userId,omitempty"`
	AccessToken  string                 `json:"accessToken,omitempty"`
	RefreshToken string                 `json:"refreshToken,omitempty"`
	User         map[string]interface{} `json:"user,omitempty"`
	ExpiresAt    time.Time              `json:"expiresAt"`
}

// AuthDomainService orchestrates OTP auth, user profiles, devices, TV pairing, and referrals.
type AuthDomainService struct {
	repo                repositories.AuthAccountRepository
	tokenManager        *auth.TokenManager
	redis               *cache.Store
	otpStore            loginOTPStore
	deviceLoginStore    deviceLoginStore
	portalEmail         *notification.EmailSender
	portalAuthenticator *portalAuthenticator
	portalPolicy        func(context.Context, int64) SecurityPolicy
	allowRate           func(context.Context, string, int64, time.Duration) (bool, int64)
	uploader            StorageUploader
	async               *async.Dispatcher
	httpClient          *http.Client
	tvCodesMu           sync.RWMutex
	tvCodes             map[string]*tvPairSession
}

func (s *AuthDomainService) SetPortalEmail(sender *notification.EmailSender) {
	s.portalEmail = sender
}

func (s *AuthDomainService) SetPortalPolicy(policy func(context.Context, int64) SecurityPolicy) {
	s.portalPolicy = policy
}

// NewAuthDomainService creates an AuthDomainService.
func NewAuthDomainService(
	repo repositories.AuthAccountRepository,
	tokenManager *auth.TokenManager,
	redis *cache.Store,
	uploader StorageUploader,
	asyncDispatcher *async.Dispatcher,
) *AuthDomainService {
	if repo != nil {
		repo.EnsureDevicesSchema()
	}
	return &AuthDomainService{
		repo:             repo,
		tokenManager:     tokenManager,
		redis:            redis,
		otpStore:         redis,
		deviceLoginStore: redis,
		allowRate:        httpx.NewRateLimiter(redis),
		uploader:         uploader,
		async:            asyncDispatcher,
		httpClient:       &http.Client{Timeout: 20 * time.Second},
		tvCodes:          make(map[string]*tvPairSession),
	}
}

// NormalizeIndianPhone normalizes a raw Indian phone number into +91XXXXXXXXXX and XXXXXXXXXX.
func NormalizeIndianPhone(raw string) (plus91 string, last10 string, ok bool) {
	digits := make([]rune, 0, len(raw))
	for _, ch := range strings.TrimSpace(raw) {
		if ch >= '0' && ch <= '9' {
			digits = append(digits, ch)
		}
	}
	s := string(digits)
	s = strings.TrimPrefix(s, "91")
	if len(s) >= 10 {
		s = s[len(s)-10:]
	}
	if len(s) != 10 {
		return "", "", false
	}
	return "+91" + s, s, true
}

func (s *AuthDomainService) verifyOTPCaptcha(ctx context.Context, token string, required bool) error {
	token = strings.TrimSpace(token)
	if token == "" && !required {
		return nil
	}
	secret := strings.TrimSpace(os.Getenv("RECAPTCHA_SECRET_KEY"))
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("RECAPTCHA_SECRET"))
	}
	if secret == "" {
		return NewServiceError(http.StatusServiceUnavailable, "Verification is temporarily unavailable")
	}
	invalid := NewServiceJSONError(http.StatusBadRequest, map[string]interface{}{
		"code": "OTP_CAPTCHA_REQUIRED", "message": "Complete the verification challenge and try again.",
	})
	if token == "" || token == "unconfigured" || token == "recaptcha-fallback" || len(token) > 8192 {
		return invalid
	}
	unavailable := NewServiceError(http.StatusServiceUnavailable, "Verification is temporarily unavailable")
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	form := url.Values{"secret": {secret}, "response": {token}}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, "https://www.google.com/recaptcha/api/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return unavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return unavailable
	}
	defer resp.Body.Close()
	var verification struct {
		Success  bool     `json:"success"`
		Hostname string   `json:"hostname"`
		Errors   []string `json:"error-codes"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 32<<10)).Decode(&verification) != nil {
		return unavailable
	}
	if !verification.Success || verification.Hostname == "" || len(verification.Errors) > 0 {
		return invalid
	}
	hosts := strings.TrimSpace(os.Getenv("RECAPTCHA_ALLOWED_HOSTS"))
	if hosts == "" {
		hosts = "maxxpixels.com,www.maxxpixels.com"
	}
	for _, host := range strings.Split(hosts, ",") {
		if strings.EqualFold(strings.TrimSpace(host), verification.Hostname) {
			return nil
		}
	}
	return invalid
}

func (s *AuthDomainService) sendSmsOTPMsg91(ctx context.Context, phoneLast10, otp string) string {
	authKey := strings.TrimSpace(os.Getenv("MSG91_AUTH_KEY"))
	templateID := strings.TrimSpace(os.Getenv("MSG91_TEMPLATE_ID"))
	senderID := strings.TrimSpace(os.Getenv("MSG91_SENDER_ID"))
	if senderID == "" {
		senderID = "MAXXPX"
	}
	formattedMobile := "91" + phoneLast10
	if authKey == "" || templateID == "" {
		log.Print("[OTP DISPATCH] MSG91 not configured")
		return "FALLBACK_LOGGER"
	}
	payload := map[string]interface{}{
		"template_id": templateID, "flow_id": templateID, "sender": senderID, "short_url": "0",
		"mobiles": formattedMobile, "otp": otp, "OTP": otp, "var1": otp, "VAR1": otp, "code": otp,
		"recipients": []map[string]string{{"mobiles": formattedMobile, "otp": otp, "OTP": otp, "var1": otp, "VAR1": otp, "code": otp}},
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://control.msg91.com/api/v5/flow/", strings.NewReader(string(b)))
	req.Header.Set("authkey", authKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("accept", "application/json")
	if res, err := s.httpClient.Do(req); err == nil {
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		var parsed map[string]interface{}
		hasErr := res.StatusCode < 200 || res.StatusCode >= 300
		if json.Unmarshal(body, &parsed) == nil {
			if t, _ := parsed["type"].(string); strings.EqualFold(t, "error") {
				hasErr = true
			}
			if st, _ := parsed["status"].(string); strings.EqualFold(st, "error") {
				hasErr = true
			}
		}
		log.Printf("[MSG91 FLOW] status=%d", res.StatusCode)
		if !hasErr {
			return "MSG91"
		}
	} else {
		log.Printf("[MSG91 FLOW] error: %v", err)
	}

	params := url.Values{"template_id": {templateID}, "mobile": {formattedMobile}, "otp": {otp}}
	req2, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://control.msg91.com/api/v5/otp?"+params.Encode(), nil)
	req2.Header.Set("authkey", authKey)
	req2.Header.Set("accept", "application/json")
	if res, err := s.httpClient.Do(req2); err == nil {
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		var parsed map[string]interface{}
		hasErr := res.StatusCode < 200 || res.StatusCode >= 300
		if json.Unmarshal(body, &parsed) == nil {
			if t, _ := parsed["type"].(string); strings.EqualFold(t, "error") {
				hasErr = true
			}
			if st, _ := parsed["status"].(string); strings.EqualFold(st, "error") {
				hasErr = true
			}
		}
		log.Printf("[MSG91 OTP] status=%d", res.StatusCode)
		if !hasErr {
			return "MSG91"
		}
	} else {
		log.Print("[MSG91 OTP] request failed")
	}
	return "FALLBACK_AFTER_ERROR"
}

func bodyStr(body map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := body[k]; ok {
			sv := strings.TrimSpace(fmt.Sprintf("%v", v))
			if sv != "" && sv != "<nil>" {
				return sv
			}
		}
	}
	return ""
}

func (s *AuthDomainService) findUserByPhone(ctx context.Context, raw string) (map[string]interface{}, error) {
	plus, last10, ok := NormalizeIndianPhone(raw)
	clean := strings.TrimSpace(raw)
	if !ok {
		plus = clean
		last10 = clean
	}
	return s.repo.FindUserByPhones(ctx, []string{clean, plus, last10})
}

// SendOTP validates the request, enforces account status, generates OTP, stores it in Redis, and dispatches SMS.
func (s *AuthDomainService) SendOTP(ctx context.Context, body map[string]interface{}, browser bool) (map[string]interface{}, error) {
	rawPhone := bodyStr(body, "mobileNumber", "mobile_number", "phone", "mobile", "phoneNumber", "phone_number", "identifier")
	plus, last10, ok := NormalizeIndianPhone(rawPhone)
	if !ok {
		return nil, BadRequestErr("Valid mobile number is required")
	}
	required := browser || strings.EqualFold(strings.TrimSpace(os.Getenv("REQUIRE_VIEWER_OTP_CAPTCHA")), "true")
	if err := s.verifyOTPCaptcha(ctx, bodyStr(body, "recaptchaToken", "recaptcha_token", "captchaToken", "captcha_token", "g-recaptcha-response"), required); err != nil {
		return nil, err
	}
	mode := strings.ToLower(bodyStr(body, "mode"))
	isReg := mode == "register"
	for _, k := range []string{"isRegister", "is_register"} {
		if v, ok := body[k]; ok {
			if b, ok2 := v.(bool); ok2 && b {
				isReg = true
			}
		}
	}

	existing, _ := s.findUserByPhone(ctx, plus)
	if existing != nil {
		if !AccountAllowsLogin(bodyStr(existing, "status")) {
			return nil, ForbiddenErr("Your account is blocked or suspended. Please contact support.")
		}
		existingID := repository.ToInt64(existing["id"])
		producerOnly := s.repo.IsProducerOnlyUser(ctx, existingID)
		if isReg {
			if !producerOnly {
				return nil, ConflictErr("User already exists")
			}
			// Producer-only accounts are allowed to register for a Viewer (ROLE_USER) role via OTP.
		} else if producerOnly {
			return nil, ForbiddenErr("This mobile number belongs to a Producer account. Please register as a Viewer (User) first to watch or take a subscription.")
		}
	} else if !isReg {
		return nil, NotFoundErr("This mobile number is not registered. Please sign up to create an account.")
	}
	if allowed, _ := s.allowRate(ctx, "otp-dispatch:"+plus, 3, time.Minute); !allowed {
		return nil, NewServiceError(http.StatusTooManyRequests, "Too many OTP requests. Try again shortly.")
	}

	random, err := cryptorand.Int(cryptorand.Reader, big.NewInt(1000000))
	if err != nil {
		return nil, NewServiceError(503, "OTP service unavailable")
	}
	otpCode := fmt.Sprintf("%06d", random.Int64())
	if err := s.otpStore.StoreLoginOTP(ctx, "otp:"+plus, otpCode, 5*time.Minute); err != nil {
		slog.Warn("viewer OTP", "stage", "store", "outcome", "unavailable", "browser", browser)
		return nil, NewServiceError(503, "OTP service unavailable")
	}
	provider := s.sendSmsOTPMsg91(ctx, last10, otpCode)
	if provider != "MSG91" {
		return nil, NewServiceError(503, "Unable to send OTP")
	}

	slog.Info("viewer OTP", "stage", "dispatch", "outcome", "sent", "browser", browser)
	return map[string]interface{}{
		"accepted": true, "success": true, "phone": plus, "mobile": plus, "identifier": plus,
		"otpSent": true, "expiresInSeconds": 300, "provider": provider, "message": "OTP sent successfully",
	}, nil
}

// VerifyOTP verifies the submitted OTP, creates or updates the user, registers device, and issues JWT tokens.
func (s *AuthDomainService) VerifyOTP(ctx context.Context, body map[string]interface{}) (response map[string]interface{}, verifyErr error) {
	if token := bodyStr(body, "deviceReplacementToken"); token != "" {
		return s.completeOTPDeviceReplacement(ctx, token, body)
	}
	rawPhone := bodyStr(body, "mobileNumber", "mobile_number", "phone", "mobile", "phoneNumber", "phone_number", "identifier")
	submitted := bodyStr(body, "otp", "code")
	plus, _, ok := NormalizeIndianPhone(rawPhone)
	if !ok || submitted == "" {
		return nil, BadRequestErr("Phone number and OTP are required")
	}

	browser, _ := body["browserSession"].(bool)
	result, err := s.otpStore.ConsumeLoginOTP(ctx, "otp:"+plus, submitted)
	if err != nil {
		slog.Warn("viewer OTP", "stage", "verify", "outcome", "store_unavailable", "browser", browser)
		return nil, NewServiceError(503, "OTP service unavailable")
	}
	switch result {
	case "verified":
		// The OTP has been consumed. Track failures in the following login stages
		// separately, without recording the phone number, OTP or credentials.
		defer func() {
			if verifyErr != nil {
				status, _, _ := ExtractServiceError(verifyErr)
				slog.Warn("viewer OTP", "stage", "session", "outcome", "failed_after_verification", "status", status, "browser", browser)
			} else {
				slog.Info("viewer OTP", "stage", "session", "outcome", "signed_in", "browser", browser)
			}
		}()
	case "invalid":
		return nil, BadRequestErr("Invalid OTP entered")
	case "locked":
		return nil, NewServiceJSONError(400, map[string]interface{}{"code": "OTP_ATTEMPTS_EXCEEDED", "message": "Maximum OTP verification attempts exceeded. Please request a new OTP."})
	case "expired":
		slog.Info("viewer OTP", "stage", "verify", "outcome", "expired_or_consumed", "browser", browser)
		return nil, NewServiceJSONError(400, map[string]interface{}{"code": "OTP_EXPIRED", "message": "OTP has expired or was already used. Please request a new OTP."})
	default:
		slog.Warn("viewer OTP", "stage", "verify", "outcome", "unexpected_store_result", "browser", browser)
		return nil, NewServiceError(503, "OTP service unavailable")
	}

	mode := strings.ToLower(bodyStr(body, "mode"))
	isReg := mode == "register"
	for _, k := range []string{"isRegister", "is_register"} {
		if v, ok := body[k]; ok {
			if b, ok2 := v.(bool); ok2 && b {
				isReg = true
			}
		}
	}
	fullName := bodyStr(body, "fullName", "full_name", "name")
	first := bodyStr(body, "firstName", "first_name")
	last := bodyStr(body, "lastName", "last_name")
	if fullName == "" && (first != "" || last != "") {
		fullName = strings.TrimSpace(first + " " + last)
	}
	if fullName == "" {
		fullName = "OTT Viewer"
	}
	email := strings.ToLower(bodyStr(body, "email"))

	userRow, _ := s.findUserByPhone(ctx, plus)
	now := time.Now().UTC()
	var userID int64
	isNew := false
	userRoleActivated := false
	if userRow == nil {
		if !isReg {
			return nil, NotFoundErr("This mobile number is not registered. Please register first.")
		}
		if email != "" {
			if existingByEmail, errEmail := s.repo.FindUserByEmail(ctx, email); errEmail == nil && existingByEmail != nil {
				return nil, ConflictErr("This email is already linked to an existing account. Please register with the mobile number on your Producer account or use a different email address.")
			}
		}
		isNew = true
		uuid := fmt.Sprintf("%d-%d", now.UnixNano(), time.Now().UnixNano()%100000)
		var err error
		userID, err = s.repo.CreateOTPUser(ctx, uuid, email, plus, fullName, now)
		if err != nil {
			return nil, err
		}
	} else {
		userID = repository.ToInt64(userRow["id"])
		if !AccountAllowsLogin(bodyStr(userRow, "status")) {
			return nil, UnauthorizedErr("Your account has been suspended. Please contact support.")
		}
		producerOnly := s.repo.IsProducerOnlyUser(ctx, userID)
		if isReg {
			if !producerOnly {
				return nil, ConflictErr("User already exists")
			}
			if err := s.repo.GrantUserRoleAndProfile(ctx, userID, fullName, "", plus, now); err != nil {
				return nil, err
			}
			userRoleActivated = true
		} else {
			if producerOnly {
				return nil, ForbiddenErr("This mobile number belongs to a Producer account. Please register as a Viewer (User) first to watch or take a subscription.")
			}
			_ = s.repo.UpdateUserLogin(ctx, userID, "", now)
		}
	}

	devIn := extractDeviceUpsertInput(body, "ANDROID")
	if devIn.DeviceID != "" {
		if devErr := s.checkAndUpsertDevice(ctx, userID, devIn, now, true); devErr != nil {
			supportsReplacement, _ := body["supportsDeviceReplacement"].(bool)
			if supportsReplacement && !isReg {
				return nil, s.offerOTPDeviceReplacement(ctx, userID, devIn, devErr)
			}
			return nil, devErr
		}
	}

	return s.issueViewerOTPSession(ctx, userID, devIn.DeviceID, isNew, userRoleActivated)
}

func (s *AuthDomainService) issueViewerOTPSession(ctx context.Context, userID int64, deviceID string, isNew, userRoleActivated bool) (map[string]interface{}, error) {
	roleNames, _ := s.repo.GetUserRoleNames(ctx, userID)
	u, err := s.repo.GetUserSummaryByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	uEmail, _ := u["email"].(string)
	uPhone, _ := u["phone"].(string)
	uFullName, _ := u["full_name"].(string)
	uUUID, _ := u["uuid"].(string)
	uAvatar, _ := u["avatar_url"].(string)

	isBuy, activeSub := s.repo.HasActiveSubscription(ctx, userID)
	isBuyInt := 0
	packageName := "Free"
	if isBuy {
		isBuyInt = 1
		if pn, ok := activeSub["planName"].(string); ok && strings.TrimSpace(pn) != "" {
			packageName = pn
		} else {
			packageName = "VIP Membership"
		}
	}

	access, err := s.tokenManager.SignDeviceAccessToken(userID, uEmail, uPhone, ViewerLoginRoles(roleNames), deviceID, 0)
	if err != nil {
		return nil, fmt.Errorf("sign viewer access token: %w", err)
	}
	refresh, err := s.tokenManager.IssueDeviceRefreshToken(ctx, userID, deviceID, 0)
	if err != nil {
		return nil, fmt.Errorf("issue refresh session: %w", err)
	}

	return map[string]interface{}{
		"accessToken": access, "refreshToken": refresh, "tokenType": "Bearer", "isNewUser": isNew, "userRoleActivated": userRoleActivated,
		"is_buy": isBuyInt, "isBuy": isBuyInt, "is_subscribed": isBuy, "isSubscribed": isBuy,
		"package_name": packageName, "packageName": packageName, "subscription": activeSub,
		"avatar_url": uAvatar, "avatarUrl": uAvatar, "image": uAvatar,
		"user": map[string]interface{}{
			"id": userID, "uuid": uUUID, "email": uEmail, "phone": uPhone, "phoneNumber": uPhone, "mobile_number": uPhone, "fullName": uFullName, "roles": roleNames,
			"avatar_url": uAvatar, "avatarUrl": uAvatar, "image": uAvatar,
			"is_buy": isBuyInt, "isBuy": isBuyInt, "is_subscribed": isBuy, "isSubscribed": isBuy,
			"package_name": packageName, "packageName": packageName,
		},
	}, nil
}

// GetMe returns the authenticated user's compact profile and active subscription status.
func (s *AuthDomainService) GetMe(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	var (
		u         map[string]interface{}
		isBuy     bool
		activeSub map[string]interface{}
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		u, err = s.repo.GetUserSummaryByID(gctx, userID)
		return err
	})
	g.Go(func() error {
		isBuy, activeSub = s.repo.HasActiveSubscription(gctx, userID)
		return nil
	})
	if err := g.Wait(); err != nil || u == nil {
		return map[string]interface{}{
			"id": userID, "uuid": "", "email": "", "phone": "", "fullName": "", "full_name": "", "status": "",
			"avatar_url": "", "avatarUrl": "", "image": "",
			"is_buy": 0, "isBuy": 0, "is_subscribed": false, "isSubscribed": false,
			"package_name": "Free", "packageName": "Free", "subscription": nil,
		}, nil
	}

	isBuyInt := 0
	packageName := "Free"
	if isBuy {
		isBuyInt = 1
		if pn, ok := activeSub["planName"].(string); ok && strings.TrimSpace(pn) != "" {
			packageName = pn
		} else {
			packageName = "VIP Membership"
		}
	}
	uFull, _ := u["full_name"].(string)
	uAv, _ := u["avatar_url"].(string)
	return map[string]interface{}{
		"id": userID, "uuid": u["uuid"], "email": u["email"], "phone": u["phone"],
		"fullName": uFull, "full_name": uFull, "status": u["status"],
		"avatar_url": uAv, "avatarUrl": uAv, "image": uAv,
		"is_buy": isBuyInt, "isBuy": isBuyInt, "is_subscribed": isBuy, "isSubscribed": isBuy,
		"package_name": packageName, "packageName": packageName, "subscription": activeSub,
	}, nil
}

// GetOrUpdateProfile handles profile updates (including base64 avatar upload) and returns the normalized profile.
func (s *AuthDomainService) GetOrUpdateProfile(ctx context.Context, userID int64, isWrite bool, body map[string]interface{}) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	if isWrite {
		getS := func(keys ...string) string {
			for _, k := range keys {
				if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
					return strings.TrimSpace(v)
				}
			}
			return ""
		}
		now := time.Now().UTC()
		upd := map[string]interface{}{"updated_at": now}
		if fn := getS("fullName", "full_name", "name"); fn != "" {
			upd["full_name"] = fn
		}
		em := strings.ToLower(getS("email"))
		ph := getS("phone", "mobile_number", "mobileNumber", "phoneNumber")
		if em != "" || ph != "" {
			current, err := s.repo.GetUserSummaryByID(ctx, userID)
			if err != nil {
				return nil, err
			}
			if em != "" && !strings.EqualFold(em, bodyStr(current, "email")) {
				return nil, BadRequestErr("Verify the new email address before changing it")
			}
			if ph != "" && ph != bodyStr(current, "phone") {
				submitted, _, valid := NormalizeIndianPhone(ph)
				onFile, _, _ := NormalizeIndianPhone(bodyStr(current, "phone"))
				if !valid || submitted != onFile {
					return nil, BadRequestErr("The sign-in phone number cannot be changed from this form")
				}
			}
		}
		if dob := getS("dateOfBirth", "date_of_birth", "dob"); dob != "" {
			upd["date_of_birth"] = dob
		}
		if prof := getS("profession"); prof != "" {
			upd["profession"] = prof
		}
		if pin := getS("pincode"); pin != "" {
			upd["pincode"] = pin
		}

		avatarURL := ""
		if b64 := getS("avatarBase64", "avatar_base64", "imageBase64", "image_base64"); b64 != "" {
			mimeType := getS("imageType", "image_type", "contentType")
			if idx := strings.Index(b64, ","); idx >= 0 && strings.HasPrefix(b64[:idx], "data:") {
				header := b64[:idx]
				b64 = b64[idx+1:]
				if mimeType == "" {
					if semi := strings.Index(header, ";"); semi > 5 {
						mimeType = header[5:semi]
					}
				}
			}
			if mimeType == "" {
				mimeType = "image/jpeg"
			}
			ext := ".jpg"
			switch strings.ToLower(mimeType) {
			case "image/png":
				ext = ".png"
			case "image/webp":
				ext = ".webp"
			case "image/gif":
				ext = ".gif"
			}
			rawBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
			if err != nil {
				rawBytes, err = base64.RawStdEncoding.DecodeString(strings.TrimSpace(b64))
			}
			if err != nil || len(rawBytes) == 0 {
				return nil, BadRequestErr("invalid avatar base64 payload")
			}
			if s.uploader == nil {
				return nil, NewServiceError(500, "storage uploader not configured")
			}
			filename := fmt.Sprintf("avatar_%d_%d%s", userID, now.UnixMilli(), ext)
			uploadedURL, err := s.uploader.UploadBytes("avatars", filename, rawBytes, mimeType)
			if err != nil {
				return nil, NewServiceError(500, "failed to upload profile picture: "+err.Error())
			}
			avatarURL = uploadedURL
			upd["avatar_url"] = avatarURL
		} else if av := getS("avatarUrl", "avatar_url", "image"); av != "" && !strings.HasPrefix(av, "file:") && !strings.HasPrefix(av, "content:") {
			if !validProfileAvatarURL(av) {
				return nil, BadRequestErr("Choose a valid image URL")
			}
			avatarURL = av
			upd["avatar_url"] = avatarURL
		}

		if err := s.repo.UpdateUserProfileFields(ctx, userID, upd); err != nil {
			return nil, err
		}
		if avatarURL != "" || upd["full_name"] != nil || body["kids_mode"] != nil || body["kidsMode"] != nil {
			profUpd := map[string]interface{}{"updated_at": now}
			if avatarURL != "" {
				profUpd["avatar_url"] = avatarURL
			}
			if fn, ok := upd["full_name"].(string); ok && fn != "" {
				profUpd["name"] = fn
			}
			if km, hasKM := body["kids_mode"]; hasKM && km != nil {
				profUpd["is_kids"] = repository.ToInt64(km) == 1 || km == true
			} else if km, hasKM := body["kidsMode"]; hasKM && km != nil {
				profUpd["is_kids"] = repository.ToInt64(km) == 1 || km == true
			}
			_ = s.repo.UpdateDefaultProfileFields(ctx, userID, profUpd)
		}
	}

	u, err := s.repo.GetUserSummaryByID(ctx, userID)
	if err != nil {
		return nil, NotFoundErr("user not found")
	}
	av, _ := u["avatar_url"].(string)
	if strings.TrimSpace(av) == "" {
		if pAvatar := s.repo.GetDefaultProfileAvatar(ctx, userID); pAvatar != "" {
			av = pAvatar
		}
	}
	isBuy, activeSub := s.repo.HasActiveSubscription(ctx, userID)
	isBuyInt := 0
	packageName := "Free"
	if isBuy {
		isBuyInt = 1
		if pn, ok := activeSub["planName"].(string); ok && strings.TrimSpace(pn) != "" {
			packageName = pn
		} else {
			packageName = "VIP Membership"
		}
	}
	prof := map[string]interface{}{
		"id": userID, "uuid": u["uuid"], "email": u["email"],
		"full_name": u["full_name"], "fullName": u["full_name"],
		"phone": u["phone"], "mobile_number": u["phone"], "phoneNumber": u["phone"],
		"date_of_birth": u["date_of_birth"], "dateOfBirth": u["date_of_birth"], "dob": u["date_of_birth"],
		"profession": u["profession"], "pincode": u["pincode"],
		"status":     u["status"],
		"avatar_url": av, "avatarUrl": av, "image": av,
		"is_buy": isBuyInt, "isBuy": isBuyInt, "is_subscribed": isBuy, "isSubscribed": isBuy,
		"package_name": packageName, "packageName": packageName, "subscription": activeSub,
	}
	return map[string]interface{}{
		"status": 200, "id": userID, "uuid": u["uuid"], "email": u["email"],
		"full_name": u["full_name"], "fullName": u["full_name"],
		"phone": u["phone"], "mobile_number": u["phone"], "phoneNumber": u["phone"],
		"date_of_birth": u["date_of_birth"], "dateOfBirth": u["date_of_birth"], "dob": u["date_of_birth"],
		"profession": u["profession"], "pincode": u["pincode"],
		"avatar_url": av, "avatarUrl": av, "image": av,
		"is_buy": isBuyInt, "isBuy": isBuyInt, "is_subscribed": isBuy, "isSubscribed": isBuy,
		"package_name": packageName, "packageName": packageName, "subscription": activeSub,
		"data": prof, "user": prof, "result": []interface{}{prof},
	}, nil
}

func validProfileAvatarURL(raw string) bool {
	if strings.ContainsAny(raw, "\\\r\n\t") || strings.HasPrefix(raw, "//") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return false
	}
	if u.IsAbs() {
		return (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != ""
	}
	return u.Host == "" && u.Path != ""
}

// DeleteAvatar clears the authenticated user's profile avatar URL.
func (s *AuthDomainService) DeleteAvatar(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	now := time.Now().UTC()
	_ = s.repo.UpdateUserProfileFields(ctx, userID, map[string]interface{}{"avatar_url": "", "updated_at": now})
	_ = s.repo.UpdateDefaultProfileFields(ctx, userID, map[string]interface{}{"avatar_url": "", "updated_at": now})
	return map[string]interface{}{
		"status": 200, "avatarUrl": "", "avatar_url": "", "image": "",
		"data": map[string]interface{}{"avatarUrl": "", "avatar_url": "", "image": ""},
	}, nil
}

// RefreshToken validates a refresh JWT and issues fresh access and refresh tokens.
func (s *AuthDomainService) RefreshToken(ctx context.Context, refreshToken string) (map[string]interface{}, error) {
	result, err := s.refreshToken(ctx, refreshToken, false)
	var rejection *ServiceError
	if errors.As(err, &rejection) && rejection.Status == http.StatusUnauthorized {
		return nil, NewServiceJSONError(http.StatusUnauthorized, map[string]interface{}{
			"code": "REFRESH_REJECTED", "message": rejection.Message,
			"error": rejection.Message, "status": http.StatusUnauthorized,
		})
	}
	return result, err
}

func (s *AuthDomainService) RefreshPortalToken(ctx context.Context, refreshToken string) (map[string]interface{}, error) {
	return s.refreshToken(ctx, refreshToken, true)
}

func (s *AuthDomainService) refreshToken(ctx context.Context, refreshToken string, portal bool) (map[string]interface{}, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil, BadRequestErr("refreshToken required")
	}
	if s.tokenManager == nil {
		return nil, NewServiceError(500, "token manager not configured")
	}
	claims, err := s.tokenManager.Parse(refreshToken)
	if err != nil {
		return nil, UnauthorizedErr("invalid or expired refresh token")
	}
	if claims.TokenType != "refresh" {
		return nil, UnauthorizedErr("invalid token type")
	}
	if portal != auth.IsPortalLoginMethod(claims.LoginMethod) {
		return nil, UnauthorizedErr("sign in again to continue")
	}
	uid, err := claims.ParsedUserID()
	if err != nil || uid <= 0 {
		return nil, UnauthorizedErr("invalid refresh token subject")
	}
	u, err := s.repo.GetUserSummaryByID(ctx, uid)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && u == nil) {
		return nil, UnauthorizedErr("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("check refresh account: %w", err)
	}
	if !AccountAllowsLogin(bodyStr(u, "status")) {
		return nil, UnauthorizedErr("account is unavailable")
	}
	roles, err := s.repo.GetUserRoleNames(ctx, uid)
	if err != nil {
		return nil, err
	}
	var ttl time.Duration
	if !portal {
		roles = ViewerLoginRoles(roles)
	} else {
		if claims.LoginMethod == auth.PortalProducerPassword && (s.portalPolicy == nil || !s.portalPolicy(ctx, uid).AllowsProducerPassword(roles)) {
			_ = s.tokenManager.RevokeRefreshToken(ctx, refreshToken)
			return nil, UnauthorizedErr("Sign in again with Google Authenticator")
		}
		switch claims.LoginMethod {
		case auth.PortalProducerTOTP, auth.PortalProducerPassword:
			roles = httpx.ProducerSessionRoles(roles)
		case auth.PortalTOTP:
			roles = httpx.LegacyPortalRoles(roles)
		}
		if !hasPortalRole(roles) || claims.DeviceID == "" {
			return nil, UnauthorizedErr("portal access is required")
		}
		ttl = min(auth.PortalAccessTTL, time.Until(claims.ExpiresAt.Time))
		if ttl <= 0 {
			return nil, UnauthorizedErr("sign in again to continue")
		}
	}
	email, _ := u["email"].(string)
	phone, _ := u["phone"].(string)
	if claims.DeviceID != "" {
		if err := s.CheckDeviceAccess(ctx, uid, claims.DeviceID, time.Unix(0, claims.DeviceAuthTime)); err != nil {
			if errors.Is(err, auth.ErrDeviceRevoked) {
				_ = s.tokenManager.RevokeRefreshToken(ctx, refreshToken)
				return nil, UnauthorizedErr("This device has been signed out")
			}
			return nil, fmt.Errorf("check refresh device: %w", err)
		}
	}
	access, err := s.tokenManager.SignDeviceAccessTokenAt(uid, email, phone, roles, claims.DeviceID, ttl, claims.AuthenticatedAt(), claims.LoginMethod)
	if err != nil {
		return nil, NewServiceError(500, "failed to sign access token")
	}
	newRefresh, err := s.tokenManager.RotateRefreshToken(ctx, refreshToken)
	if errors.Is(err, auth.ErrInvalidRefresh) {
		return nil, UnauthorizedErr("invalid or expired refresh session")
	}
	if err != nil {
		return nil, fmt.Errorf("rotate refresh session: %w", err)
	}
	user := map[string]interface{}{"id": uid, "email": email, "phone": phone, "fullName": u["full_name"], "roles": roles}
	data := map[string]interface{}{"accessToken": access, "refreshToken": newRefresh, "tokenType": "Bearer"}
	if !portal {
		// Android unwraps data before it reads the refreshed credentials.
		data["user"] = user
	}
	return map[string]interface{}{
		"success":          true,
		"status":           200,
		"accessToken":      access,
		"refreshToken":     newRefresh,
		"refreshExpiresIn": time.Until(claims.ExpiresAt.Time),
		"tokenType":        "Bearer",
		"user":             user,
		"data":             data,
	}, nil
}

func (s *AuthDomainService) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if s.tokenManager == nil || refreshToken == "" {
		return nil
	}
	if err := s.tokenManager.RevokeRefreshToken(ctx, refreshToken); err != nil {
		return err
	}
	claims, err := s.tokenManager.Parse(refreshToken)
	if err != nil || claims.TokenType != "refresh" || claims.DeviceID == "" || claims.DeviceAuthTime <= 0 {
		return nil
	}
	uid, err := claims.ParsedUserID()
	if err != nil || uid <= 0 {
		return nil
	}
	authenticatedAt := time.Unix(0, claims.DeviceAuthTime)
	if err := s.CheckDeviceAccess(ctx, uid, claims.DeviceID, authenticatedAt); err == nil {
		return s.repo.RevokeUserDevice(ctx, uid, claims.DeviceID)
	}
	return nil
}

func (s *AuthDomainService) LogoutAccess(r *http.Request, browserSession bool) error {
	if s.tokenManager == nil {
		return nil
	}
	var claims *auth.Claims
	var err error
	if browserSession {
		claims, err = s.tokenManager.ParseAccess(httpx.BrowserAccessCredential(r))
	} else {
		claims, err = s.tokenManager.RequestAccessClaims(r)
	}
	if err != nil {
		return nil
	}
	ctx := r.Context()
	revokeErr := s.tokenManager.RevokeAccessToken(ctx, claims)
	if uid, err := claims.ParsedUserID(); err == nil && uid > 0 && claims.DeviceID != "" && claims.DeviceAuthTime > 0 {
		authenticatedAt := time.Unix(0, claims.DeviceAuthTime)
		active, err := s.repo.DeviceAllowsCredential(ctx, uid, claims.DeviceID, authenticatedAt)
		if err == nil && active {
			return s.repo.RevokeUserDevice(ctx, uid, claims.DeviceID)
		}
		if err == nil {
			return nil
		}
	}
	return revokeErr
}

func normalizeDeviceTypeCode(raw interface{}) string {
	switch v := raw.(type) {
	case string:
		s := strings.ToUpper(strings.TrimSpace(v))
		switch s {
		case "1":
			return "ANDROID"
		case "2":
			return "IOS"
		case "3":
			return "WEB"
		case "4":
			return "TV"
		default:
			return s
		}
	case int:
		return normalizeDeviceTypeCode(fmt.Sprintf("%d", v))
	case int64:
		return normalizeDeviceTypeCode(fmt.Sprintf("%d", v))
	case float64:
		return normalizeDeviceTypeCode(fmt.Sprintf("%d", int(v)))
	default:
		return ""
	}
}

func bodyOptBool(body map[string]interface{}, keys ...string) *bool {
	for _, k := range keys {
		raw, ok := body[k]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case bool:
			b := v
			return &b
		case string:
			ls := strings.ToLower(strings.TrimSpace(v))
			if ls == "true" || ls == "1" {
				b := true
				return &b
			}
			if ls == "false" || ls == "0" {
				b := false
				return &b
			}
		case int:
			b := v != 0
			return &b
		case float64:
			b := v != 0
			return &b
		}
	}
	return nil
}

func extractDeviceUpsertInput(body map[string]interface{}, fallbackPlatform string) repositories.DeviceUpsertInput {
	platform := strings.ToUpper(bodyStr(body, "platform", "os"))
	if platform == "" {
		platform = strings.ToUpper(strings.TrimSpace(fallbackPlatform))
	}
	deviceType := ""
	for _, k := range []string{"deviceType", "device_type"} {
		if raw, exists := body[k]; exists && raw != nil {
			if dt := normalizeDeviceTypeCode(raw); dt != "" {
				deviceType = dt
				break
			}
		}
	}
	if deviceType == "" {
		deviceType = platform
	}
	deviceBrand := bodyStr(body, "deviceBrand", "device_brand", "brand")
	deviceModel := bodyStr(body, "deviceModel", "device_model", "model")
	deviceName := bodyStr(body, "deviceName", "device_name")
	if deviceName == "" && deviceModel != "" {
		if deviceBrand != "" && !strings.HasPrefix(strings.ToLower(deviceModel), strings.ToLower(deviceBrand)) {
			deviceName = deviceBrand + " " + deviceModel
		} else {
			deviceName = deviceModel
		}
	}
	return repositories.DeviceUpsertInput{
		DeviceID:       bodyStr(body, "deviceId", "device_id", "id"),
		DeviceName:     deviceName,
		DeviceBrand:    deviceBrand,
		DeviceModel:    deviceModel,
		DeviceType:     deviceType,
		Platform:       platform,
		OSName:         bodyStr(body, "osName", "os_name"),
		OSVersion:      bodyStr(body, "osVersion", "os_version"),
		BrowserName:    bodyStr(body, "browserName", "browser_name"),
		BrowserVersion: bodyStr(body, "browserVersion", "browser_version"),
		AppVersion:     bodyStr(body, "appVersion", "app_version"),
		AppBuild:       bodyStr(body, "appBuild", "app_build"),
		AppSource:      strings.ToUpper(bodyStr(body, "appSource", "app_source")),
		UserAgent:      bodyStr(body, "userAgent", "user_agent"),
		FCMToken:       bodyStr(body, "fcmToken", "fcm_token", "deviceToken", "device_token", "token"),
		IPAddress:      bodyStr(body, "ipAddress", "ip_address"),
		IsEmulator:     bodyOptBool(body, "isEmulator", "is_emulator"),
		IsTablet:       bodyOptBool(body, "isTablet", "is_tablet"),
	}
}

func (s *AuthDomainService) checkAndUpsertDevice(ctx context.Context, userID int64, input repositories.DeviceUpsertInput, now time.Time, freshLogin bool) error {
	if strings.TrimSpace(input.DeviceID) == "" || s.repo == nil {
		return nil
	}
	return s.repo.WithUserDeviceLock(ctx, userID, func(repo repositories.AuthAccountRepository) error {
		return upsertLoginDevice(ctx, repo, userID, input, now, freshLogin, "")
	})
}

func upsertLoginDevice(ctx context.Context, repo repositories.AuthAccountRepository, userID int64, input repositories.DeviceUpsertInput, now time.Time, freshLogin bool, replaceID string) error {
	exists, isActive, err := repo.GetUserDeviceByDeviceID(ctx, userID, input.DeviceID)
	if err != nil {
		return err
	}
	if exists && !isActive && !freshLogin {
		return ForbiddenErr("This device has been signed out. Sign in again.")
	}
	if !(exists && isActive) && !repo.IsAdminOrProducerUser(ctx, userID) {
		plan := repo.GetUserActivePlanLimits(ctx, userID)
		maxDevices := plan.MaxDevices
		if maxDevices <= 0 {
			maxDevices = 1
		}
		activeCnt, cntErr := repo.CountActiveUserDevices(ctx, userID)
		if cntErr != nil {
			return cntErr
		}
		if activeCnt == int64(maxDevices) && replaceID != "" {
			_, active, err := repo.GetUserDeviceByDeviceID(ctx, userID, replaceID)
			if err != nil {
				return err
			}
			if !active {
				return expiredDeviceReplacement()
			}
			if err := repo.RevokeUserDevice(ctx, userID, replaceID); err != nil {
				return err
			}
		} else if activeCnt >= int64(maxDevices) {
			rows, _ := repo.ListUserDevices(ctx, userID)
			activeDevs := make([]map[string]interface{}, 0, len(rows))
			for _, row := range rows {
				if act, _ := row["isActive"].(bool); act {
					activeDevs = append(activeDevs, map[string]interface{}{
						"id":           row["id"],
						"deviceId":     row["deviceId"],
						"deviceName":   row["deviceName"],
						"deviceBrand":  row["deviceBrand"],
						"deviceModel":  row["deviceModel"],
						"deviceType":   row["deviceType"],
						"platform":     row["platform"],
						"browserName":  row["browserName"],
						"osName":       row["osName"],
						"osVersion":    row["osVersion"],
						"lastActiveAt": row["lastActiveAt"],
					})
				}
			}
			planName := plan.Name
			if strings.TrimSpace(planName) == "" {
				planName = "Free"
			}
			return NewServiceJSONError(403, map[string]interface{}{
				"error":              "Device limit reached",
				"code":               "DEVICE_LIMIT_REACHED",
				"message":            fmt.Sprintf("Your %s plan allows up to %d logged-in device(s). Please log out an existing device to continue.", planName, maxDevices),
				"maxDevices":         maxDevices,
				"activeDevicesCount": activeCnt,
				"planName":           planName,
				"devices":            activeDevs,
			})
		}
	}
	input.AllowReactivate = freshLogin
	return repo.UpsertUserDevice(ctx, userID, input, now)
}

func (s *AuthDomainService) RegisterLoginDevice(ctx context.Context, userID int64, deviceID, platform string) error {
	input := extractDeviceUpsertInput(map[string]interface{}{"deviceId": deviceID, "platform": platform}, "WEB")
	return s.checkAndUpsertDevice(ctx, userID, input, time.Now().UTC(), true)
}

func (s *AuthDomainService) CheckDeviceAccess(ctx context.Context, userID int64, deviceID string, authenticatedAt time.Time) error {
	active, err := s.repo.DeviceAllowsCredential(ctx, userID, deviceID, authenticatedAt)
	if err != nil {
		return err
	}
	if !active {
		return auth.ErrDeviceRevoked
	}
	return nil
}

// RegisterDevice upserts a user device using verified JWT identity and camelCase/snake_case fields.
func (s *AuthDomainService) RegisterDevice(ctx context.Context, userID int64, fallbackPlatform string, body map[string]interface{}) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	in := extractDeviceUpsertInput(body, fallbackPlatform)
	if in.DeviceID == "" {
		return nil, BadRequestErr("deviceId is required")
	}
	if err := s.checkAndUpsertDevice(ctx, userID, in, time.Now().UTC(), false); err != nil {
		return nil, err
	}
	dev := map[string]interface{}{
		"deviceId":       in.DeviceID,
		"deviceName":     in.DeviceName,
		"deviceBrand":    in.DeviceBrand,
		"deviceModel":    in.DeviceModel,
		"deviceType":     in.DeviceType,
		"platform":       in.Platform,
		"osName":         in.OSName,
		"osVersion":      in.OSVersion,
		"browserName":    in.BrowserName,
		"browserVersion": in.BrowserVersion,
		"appVersion":     in.AppVersion,
		"appBuild":       in.AppBuild,
		"appSource":      in.AppSource,
	}
	return map[string]interface{}{"status": 200, "success": true, "data": dev, "device": dev}, nil
}

// ListDevices returns all registered devices for the authenticated user.
func (s *AuthDomainService) ListDevices(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, err := s.repo.ListUserDevices(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"status": 200, "data": rows, "result": rows, "devices": rows}, nil
}

// SaveDeviceToken persists an FCM/push device token for the authenticated user.
func (s *AuthDomainService) SaveDeviceToken(ctx context.Context, userID int64, fallbackPlatform string, body map[string]interface{}) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	in := extractDeviceUpsertInput(body, fallbackPlatform)
	if in.FCMToken == "" {
		return nil, BadRequestErr("token is required")
	}
	if in.DeviceID == "" {
		platSlug := strings.ToLower(in.Platform)
		if platSlug == "" {
			platSlug = "unknown"
		}
		in.DeviceID = "fcm-" + platSlug
	}
	if err := s.checkAndUpsertDevice(ctx, userID, in, time.Now().UTC(), false); err != nil {
		return nil, err
	}
	return map[string]interface{}{"status": 200, "success": true, "deviceId": in.DeviceID}, nil
}

// UploadAvatar uploads raw avatar bytes to Bunny/local storage and updates user & default profile.
func (s *AuthDomainService) UploadAvatar(ctx context.Context, userID int64, origFilename, contentType string, data []byte) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	if len(data) == 0 {
		return nil, BadRequestErr("failed to read file")
	}
	if s.uploader == nil {
		return nil, NewServiceError(500, "storage uploader not configured")
	}
	ext := strings.ToLower(filepath.Ext(origFilename))
	if ext == "" {
		ext = ".jpg"
	}
	name := fmt.Sprintf("avatar_%d_%d%s", userID, time.Now().UnixMilli(), ext)
	if contentType == "" {
		contentType = "image/jpeg"
	}
	avatarURL, err := s.uploader.UploadBytes("avatars", name, data, contentType)
	if err != nil {
		return nil, NewServiceError(500, "failed to upload avatar: "+err.Error())
	}
	now := time.Now().UTC()
	_ = s.repo.UpdateUserProfileFields(ctx, userID, map[string]interface{}{"avatar_url": avatarURL, "updated_at": now})
	_ = s.repo.UpdateDefaultProfileFields(ctx, userID, map[string]interface{}{"avatar_url": avatarURL, "updated_at": now})
	return map[string]interface{}{
		"data":      map[string]interface{}{"avatarUrl": avatarURL, "avatar_url": avatarURL, "image": avatarURL},
		"avatarUrl": avatarURL, "image": avatarURL,
	}, nil
}

// GetDeviceSummary aggregates user devices, profile count, active streams, and active plan limits concurrently.
func (s *AuthDomainService) GetDeviceSummary(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	var (
		rows               []map[string]interface{}
		profileCount       int64
		plan               repositories.DevicePlanLimits
		streamingDeviceIDs []string
		activeStreamsCount int64
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		rows, err = s.repo.ListUserDevices(gctx, userID)
		return err
	})
	g.Go(func() error {
		profileCount = s.repo.CountUserProfiles(gctx, userID)
		return nil
	})
	g.Go(func() error {
		plan = s.repo.GetUserActivePlanLimits(gctx, userID)
		return nil
	})
	g.Go(func() error {
		streamingDeviceIDs, activeStreamsCount, _ = s.repo.ListActiveStreamingDeviceIDs(gctx, userID, 3*time.Minute)
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	streamingSet := make(map[string]bool, len(streamingDeviceIDs))
	for _, id := range streamingDeviceIDs {
		streamingSet[id] = true
	}

	devs := make([]map[string]interface{}, 0, len(rows))
	active := 0
	for _, n := range rows {
		isActive, _ := n["isActive"].(bool)
		if isActive {
			active++
		}
		devID, _ := n["deviceId"].(string)
		devs = append(devs, map[string]interface{}{
			"id": n["id"], "deviceId": devID, "deviceName": n["deviceName"], "deviceBrand": n["deviceBrand"], "deviceModel": n["deviceModel"],
			"deviceType": n["deviceType"], "platform": n["platform"], "osName": n["osName"], "osVersion": n["osVersion"],
			"browserName": n["browserName"], "browserVersion": n["browserVersion"], "appVersion": n["appVersion"], "appSource": n["appSource"],
			"isActive": isActive, "isStreaming": isActive && streamingSet[devID], "lastActiveAt": n["lastActiveAt"], "createdAt": n["createdAt"],
		})
	}
	summary := map[string]interface{}{
		"plan": map[string]interface{}{
			"planName": plan.Name, "planStatus": "ACTIVE",
			"maxDevices": plan.MaxDevices, "maxConcurrentStreams": plan.MaxConcurrentStreams,
			"maxProfiles": plan.MaxProfiles, "maxResolution": plan.MaxResolution,
		},
		"usage": map[string]interface{}{
			"activeDevicesCount": active, "totalDevicesCount": len(devs),
			"activeConcurrentStreams": activeStreamsCount, "profilesCount": profileCount,
		},
		"devices": devs,
	}
	return map[string]interface{}{
		"data": summary, "result": summary,
		"plan": summary["plan"], "usage": summary["usage"], "devices": devs,
	}, nil
}

// LogoutOtherDevices deactivates all user devices except currentDeviceID.
func (s *AuthDomainService) LogoutOtherDevices(ctx context.Context, userID int64, currentDeviceID string) error {
	if userID <= 0 {
		return UnauthorizedErr("unauthorized")
	}
	return s.repo.LogoutOtherDevices(ctx, userID, currentDeviceID)
}

// RevokeDevice deactivates a specific user device.
func (s *AuthDomainService) RevokeDevice(ctx context.Context, userID int64, deviceID string) error {
	if userID <= 0 {
		return UnauthorizedErr("unauthorized")
	}
	if deviceID == "" || deviceID == "summary" || deviceID == "logout-others" || deviceID == "register" {
		return NotFoundErr("not found")
	}
	return s.repo.RevokeUserDevice(ctx, userID, deviceID)
}

// GetReferrals returns a user's referral code, stats, history, and applied referral concurrently.
func (s *AuthDomainService) GetReferrals(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	var (
		totalInvited, pendingCount, rewardedCount, totalRewardDays int64
		history                                                    []map[string]interface{}
		applied                                                    map[string]interface{}
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		totalInvited, pendingCount, rewardedCount, totalRewardDays, err = s.repo.GetReferralStats(gctx, userID)
		return err
	})
	g.Go(func() error {
		var err error
		history, err = s.repo.ListReferralHistory(gctx, userID)
		return err
	})
	g.Go(func() error {
		applied, _ = s.repo.GetAppliedReferral(gctx, userID)
		return nil
	})
	_ = g.Wait()

	refCode := fmt.Sprintf("MXP%d", userID)
	return map[string]interface{}{
		"data": map[string]interface{}{
			"referralCode": refCode,
			"rewardConfig": map[string]interface{}{"rewardType": "DAYS", "rewardDays": 7},
			"stats": map[string]interface{}{
				"totalInvited": totalInvited, "pendingCount": pendingCount,
				"rewardedCount": rewardedCount, "totalRewardDays": totalRewardDays, "totalRewardAmount": 0,
			},
			"appliedReferral": applied,
			"history":         history,
		},
	}, nil
}

// ApplyReferral validates MXP<code> format, guards against self-referrals & duplicates, and creates a referral record.
func (s *AuthDomainService) ApplyReferral(ctx context.Context, userID int64, code string) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, BadRequestErr("referralCode required")
	}
	var referrerID int64
	if strings.HasPrefix(strings.ToUpper(code), "MXP") {
		fmt.Sscanf(strings.ToUpper(code), "MXP%d", &referrerID)
	}
	if referrerID <= 0 || referrerID == userID {
		return nil, BadRequestErr("Invalid referral code")
	}
	exists, _ := s.repo.CountUserReferralsAsReferred(ctx, userID)
	if exists > 0 {
		return nil, ConflictErr("Referral already applied")
	}
	if err := s.repo.CreateReferral(ctx, referrerID, userID, code, time.Now().UTC()); err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": map[string]interface{}{"status": "ok"}}, nil
}

func normalizeTVCode(raw string) string {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return s
}

func generateTVPairCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	out := make([]byte, 6)
	for i := range out {
		n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			out[i] = charset[(time.Now().UnixNano()+int64(i))%int64(len(charset))]
		} else {
			out[i] = charset[n.Int64()]
		}
	}
	return string(out)
}

func (s *AuthDomainService) saveTVSession(ctx context.Context, sess *tvPairSession) {
	now := time.Now().UTC()
	s.tvCodesMu.Lock()
	for k, existing := range s.tvCodes {
		if existing == nil || now.After(existing.ExpiresAt) {
			delete(s.tvCodes, k)
		}
	}
	s.tvCodes[sess.Code] = sess
	s.tvCodesMu.Unlock()
	if s.redis != nil {
		if b, err := json.Marshal(sess); err == nil {
			ttl := time.Until(sess.ExpiresAt)
			if ttl <= 0 {
				ttl = 10 * time.Minute
			}
			_ = s.redis.Set(ctx, "tv:pair:"+sess.Code, string(b), ttl)
		}
	}
}

func (s *AuthDomainService) loadTVSession(ctx context.Context, code string) (*tvPairSession, bool) {
	now := time.Now().UTC()
	s.tvCodesMu.RLock()
	sess, ok := s.tvCodes[code]
	s.tvCodesMu.RUnlock()
	if ok && sess != nil && now.Before(sess.ExpiresAt) {
		return sess, true
	}
	if s.redis != nil {
		if raw, rok := s.redis.Get(ctx, "tv:pair:"+code); rok && raw != "" {
			var parsed tvPairSession
			if json.Unmarshal([]byte(raw), &parsed) == nil && parsed.Code != "" && now.Before(parsed.ExpiresAt) {
				s.tvCodesMu.Lock()
				s.tvCodes[code] = &parsed
				s.tvCodesMu.Unlock()
				return &parsed, true
			}
		}
	}
	return nil, false
}

// GenerateTVCode creates a temporary 6-character pairing code for Smart TVs.
func (s *AuthDomainService) GenerateTVCode(ctx context.Context, body map[string]interface{}) map[string]interface{} {
	code := generateTVPairCode()
	deviceName, _ := body["deviceName"].(string)
	if strings.TrimSpace(deviceName) == "" {
		deviceName, _ = body["device_name"].(string)
	}
	if strings.TrimSpace(deviceName) == "" {
		deviceName = "Smart TV"
	}
	platform, _ := body["platform"].(string)
	if strings.TrimSpace(platform) == "" {
		platform = "ANDROID_TV"
	}
	sess := &tvPairSession{
		Code:       code,
		DeviceName: strings.TrimSpace(deviceName),
		Platform:   strings.ToUpper(strings.TrimSpace(platform)),
		Status:     "PENDING",
		ExpiresAt:  time.Now().UTC().Add(10 * time.Minute),
	}
	s.saveTVSession(ctx, sess)
	return map[string]interface{}{
		"status":     200,
		"code":       code,
		"tv_code":    code,
		"expires_in": 600,
		"data": map[string]interface{}{
			"code":      code,
			"expiresIn": 600,
			"status":    "PENDING",
		},
		"result": []map[string]interface{}{
			{
				"code":        code,
				"tv_code":     code,
				"unique_code": code,
				"status":      "PENDING",
				"expires_in":  600,
			},
		},
	}
}

// ActivateTVCode links a pending TV pairing code to the authenticated user and signs TV session tokens.
func (s *AuthDomainService) ActivateTVCode(ctx context.Context, userID int64, body map[string]interface{}) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rawCode := fmt.Sprintf("%v", repository.FirstNonNil(body["code"], body["tv_code"], body["unique_code"]))
	if rawCode == "<nil>" {
		rawCode = ""
	}
	code := normalizeTVCode(rawCode)
	if code == "" {
		return nil, BadRequestErr("TV pairing code is required")
	}
	sess, ok := s.loadTVSession(ctx, code)
	if !ok {
		return nil, NotFoundErr("Invalid or expired TV code")
	}

	deviceID := "tv-" + code
	userSummary := map[string]interface{}{"id": userID}
	uEmail, uPhone := "", ""
	roleNames := []string{"ROLE_USER"}
	if s.repo != nil {
		if u, err := s.repo.GetUserSummaryByID(ctx, userID); err == nil && u != nil {
			userSummary = u
			uEmail, _ = u["email"].(string)
			uPhone, _ = u["phone"].(string)
		}
		if roles, rErr := s.repo.GetUserRoleNames(ctx, userID); rErr == nil && len(roles) > 0 {
			roleNames = ViewerLoginRoles(roles)
		}
		_ = s.repo.UpsertUserDevice(ctx, userID, repositories.DeviceUpsertInput{
			DeviceID:   deviceID,
			DeviceName: sess.DeviceName,
			DeviceType: "TV",
			Platform:   sess.Platform,
		}, time.Now().UTC())
	}

	var accessTok, refreshTok string
	if s.tokenManager != nil {
		accessTok, _ = s.tokenManager.SignDeviceAccessToken(userID, uEmail, uPhone, roleNames, deviceID, 0)
		var err error
		refreshTok, err = s.tokenManager.IssueDeviceRefreshToken(ctx, userID, deviceID, 0)
		if err != nil {
			return nil, fmt.Errorf("issue TV refresh session: %w", err)
		}
	}

	updated := &tvPairSession{
		Code:         sess.Code,
		DeviceName:   sess.DeviceName,
		Platform:     sess.Platform,
		Status:       "ACTIVATED",
		UserID:       userID,
		AccessToken:  accessTok,
		RefreshToken: refreshTok,
		User:         userSummary,
		ExpiresAt:    sess.ExpiresAt,
	}
	var activated bool
	if s.redis != nil {
		payload, err := json.Marshal(updated)
		if err != nil {
			return nil, err
		}
		activated, err = s.redis.ActivateTVPair(ctx, "tv:pair:"+code, string(payload))
		if err != nil {
			return nil, err
		}
	} else {
		s.tvCodesMu.Lock()
		current := s.tvCodes[code]
		if current != nil && current.Status == "PENDING" && time.Now().Before(current.ExpiresAt) {
			s.tvCodes[code] = updated
			activated = true
		}
		s.tvCodesMu.Unlock()
	}
	if !activated {
		_ = s.tokenManager.RevokeRefreshToken(ctx, refreshTok)
		return nil, ConflictErr("TV pairing code is expired or already activated")
	}

	return map[string]interface{}{
		"status":  200,
		"message": "TV activated",
		"data": map[string]interface{}{
			"code":   code,
			"status": "ACTIVATED",
		},
		"result": []map[string]interface{}{
			{
				"code":   code,
				"status": "ACTIVATED",
			},
		},
	}, nil
}

// CheckTVCode checks the pairing state of a Smart TV code and returns signed tokens once activated.
func (s *AuthDomainService) CheckTVCode(ctx context.Context, rawCode string) (map[string]interface{}, error) {
	code := normalizeTVCode(rawCode)
	if code == "" {
		return nil, BadRequestErr("TV pairing code is required")
	}
	var sess *tvPairSession
	if s.redis != nil {
		raw, err := s.redis.ReadTVPairOnce(ctx, "tv:pair:"+code)
		if err != nil {
			return nil, err
		}
		if raw != "" {
			if err := json.Unmarshal([]byte(raw), &sess); err != nil {
				return nil, err
			}
		}
	} else {
		s.tvCodesMu.Lock()
		sess = s.tvCodes[code]
		if sess != nil && sess.Status == "ACTIVATED" {
			delete(s.tvCodes, code)
		}
		s.tvCodesMu.Unlock()
	}
	if sess == nil || !time.Now().Before(sess.ExpiresAt) {
		return nil, NotFoundErr("Invalid or expired TV code")
	}
	if sess.Status == "ACTIVATED" {
		return map[string]interface{}{
			"status":       200,
			"state":        "ACTIVATED",
			"activated":    true,
			"accessToken":  sess.AccessToken,
			"refreshToken": sess.RefreshToken,
			"token":        sess.AccessToken,
			"user":         sess.User,
			"data": map[string]interface{}{
				"code":         sess.Code,
				"status":       "ACTIVATED",
				"accessToken":  sess.AccessToken,
				"refreshToken": sess.RefreshToken,
				"user":         sess.User,
			},
			"result": []map[string]interface{}{
				{
					"code":          sess.Code,
					"status":        "ACTIVATED",
					"token":         sess.AccessToken,
					"access_token":  sess.AccessToken,
					"refresh_token": sess.RefreshToken,
					"user":          sess.User,
				},
			},
		}, nil
	}
	return map[string]interface{}{
		"status":    200,
		"state":     "PENDING",
		"activated": false,
		"data": map[string]interface{}{
			"code":   sess.Code,
			"status": "PENDING",
		},
		"result": []map[string]interface{}{
			{
				"code":   sess.Code,
				"status": "PENDING",
			},
		},
	}, nil
}

// VerifyParentalPIN verifies the authenticated user's parental control PIN or account password.
func (s *AuthDomainService) VerifyParentalPIN(ctx context.Context, userID int64, body map[string]interface{}) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rawPIN := fmt.Sprintf("%v", repository.FirstNonNil(body["pin"], body["password"], body["parent_control_password"]))
	if rawPIN == "<nil>" {
		rawPIN = ""
	}
	pin := strings.TrimSpace(rawPIN)
	if pin == "" {
		return nil, BadRequestErr("PIN is required")
	}
	const pinAttempts = 10
	allowed, _ := s.allowRate(ctx, fmt.Sprintf("parental-pin:%d", userID), pinAttempts, 15*time.Minute)
	if !allowed {
		return nil, NewServiceError(http.StatusTooManyRequests, "Too many PIN attempts. Try again later.")
	}
	verified := false
	if s.repo != nil {
		pwHash, storedPIN, err := s.repo.GetUserAuthSecrets(ctx, userID)
		if err == nil {
			switch {
			case strings.HasPrefix(storedPIN, "$2"):
				verified = bcrypt.CompareHashAndPassword([]byte(storedPIN), []byte(pin)) == nil
			case storedPIN != "":
				verified = subtle.ConstantTimeCompare([]byte(pin), []byte(storedPIN)) == 1
			case pwHash != "":
				verified = bcrypt.CompareHashAndPassword([]byte(pwHash), []byte(pin)) == nil
			}
		}
	}
	if !verified {
		return nil, UnauthorizedErr("Invalid PIN")
	}
	return map[string]interface{}{
		"status":   200,
		"verified": true,
		"message":  "PIN verified",
		"data":     map[string]interface{}{"verified": true},
		"result":   []map[string]interface{}{{"verified": true}},
	}, nil
}
