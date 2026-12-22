package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

// CommerceDomainService handles subscriptions, TVOD, coupons, Razorpay orders/webhooks/refunds/sync, and plans.
type CommerceDomainService struct {
	repo  repositories.CommerceAdminRepository
	cfg   *config.AppConfig
	email *notification.EmailSender

	async      *async.Dispatcher
	httpClient *http.Client
	refundOTPs loginOTPStore
}

// NewCommerceDomainService creates a CommerceDomainService.
func NewCommerceDomainService(
	repo repositories.CommerceAdminRepository,
	cfg *config.AppConfig,
	email *notification.EmailSender,

	asyncDispatcher *async.Dispatcher,
) *CommerceDomainService {
	if repo != nil {
		repo.EnsureWebhookEventsTable()
	}
	return &CommerceDomainService{
		repo:  repo,
		cfg:   cfg,
		email: email,

		async:      asyncDispatcher,
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *CommerceDomainService) GetPublicSubscriptionStatus(ctx context.Context, uid int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return map[string]interface{}{
			"status": 200, "is_subscribed": false, "isSubscribed": false,
			"is_buy": 0, "isBuy": 0, "subscription": nil, "data": nil,
		}, nil
	}
	activeSub, err := s.repo.LookupActiveSubscription(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("check current subscription: %w", err)
	}
	isSub := activeSub != nil
	isBuyInt := 0
	if isSub {
		isBuyInt = 1
	}
	if activeSub != nil {
		activeSub["is_buy"] = isBuyInt
		activeSub["isBuy"] = isBuyInt
		activeSub["is_subscribed"] = isSub
		activeSub["isSubscribed"] = isSub
	}
	return map[string]interface{}{
		"status": 200, "is_subscribed": isSub, "isSubscribed": isSub,
		"is_buy": isBuyInt, "isBuy": isBuyInt,
		"subscription": activeSub, "data": activeSub,
	}, nil
}

func isStaleAdminPlanDesc(s string) bool {
	return strings.Contains(strings.ToLower(s), "updated from admin portal")
}

func isPlanSingleUse(n map[string]interface{}) bool {
	for _, k := range []string{"singleUseOnly", "single_use_only"} {
		switch v := n[k].(type) {
		case bool:
			if v {
				return true
			}
		case int:
			if v != 0 {
				return true
			}
		case int64:
			if v != 0 {
				return true
			}
		case float64:
			if v != 0 {
				return true
			}
		case string:
			s := strings.TrimSpace(strings.ToLower(v))
			if s == "true" || s == "1" {
				return true
			}
		}
	}
	return false
}

func (s *CommerceDomainService) ListPublicSubscriptionPlans(ctx context.Context, uid int64) (map[string]interface{}, error) {
	var (
		activePlanID int64
		rows         []map[string]interface{}
	)
	g, gctx := errgroup.WithContext(ctx)
	if uid > 0 {
		g.Go(func() error {
			if isSub, activeSub := s.repo.HasActiveSubscription(gctx, uid); isSub && activeSub != nil {
				activePlanID = repository.ToInt64(activeSub["planId"])
				if activePlanID == 0 {
					activePlanID = repository.ToInt64(activeSub["plan_id"])
				}
			}
			return nil
		})
	}
	g.Go(func() error {
		var err error
		rows, err = s.repo.ListActivePlans(gctx)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	out := make([]map[string]interface{}, 0, len(rows))
	for _, n := range rows {
		planID := repository.ToInt64(n["id"])
		singleUse := isPlanSingleUse(n)
		if uid > 0 && singleUse && s.repo.HasUserUsedSingleUsePlan(ctx, uid, planID) {
			continue
		}
		if desc, ok := n["description"].(string); ok && isStaleAdminPlanDesc(desc) {
			n["description"] = ""
		}
		if v, ok := n["isActive"]; ok {
			n["active"] = v
		}
		if _, ok := n["currencyCode"]; !ok {
			n["currencyCode"] = "INR"
			n["currency_code"] = "INR"
		}
		if n["data"] == nil {
			n["data"] = []interface{}{}
		}
		if activePlanID > 0 && planID == activePlanID {
			n["is_active_plan"] = 1
			n["isActivePlan"] = true
			n["is_buy"] = 1
			n["isBuy"] = 1
		} else {
			n["is_active_plan"] = 0
			n["isActivePlan"] = false
		}
		out = append(out, n)
	}
	return map[string]interface{}{"plans": out, "data": out, "result": out, "status": 200, "message": "ok"}, nil
}

func (s *CommerceDomainService) ListPublicSubscriptions(ctx context.Context, uid int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, err := s.repo.ListSubscriptionsForUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"subscriptions": rows, "data": rows}, nil
}

func (s *CommerceDomainService) ListPublicPayments(ctx context.Context, uid int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, err := s.repo.ListPaymentsForUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"transactions": rows, "payments": rows, "data": rows}, nil
}

func (s *CommerceDomainService) ListTVODProducts(ctx context.Context) (map[string]interface{}, error) {
	rows, err := s.repo.ListTVODProducts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, n := range rows {
		price := repository.ToFloat64Any(n["price"])
		hours := repository.ToInt64(n["validityHours"])
		episodeOnly := n["price"] != nil && price == 0 && repository.IsSeriesType(n["contentType"])
		if !episodeOnly && (price <= 0 || hours <= 0) {
			continue
		}
		cid := repository.ToInt64(n["contentId"])
		itemID := cid
		if itemID == 0 {
			itemID = repository.ToInt64(n["id"])
		}
		title := repository.FirstNonNil(n["contentTitle"], n["title"], "")
		poster := repository.FirstNonNil(n["posterUrl"], n["poster_url"], "")
		landscape := repository.FirstNonNil(n["landscapeImageUrl"], n["landscape_image_url"], poster)
		out = append(out, map[string]interface{}{
			"id": itemID, "tvodId": n["id"], "contentId": cid, "content_id": cid,
			"title": title, "slug": n["slug"], "description": n["description"],
			"posterUrl": poster, "poster_url": poster,
			"landscapeImageUrl": landscape, "landscape_image_url": landscape,
			"contentType": n["contentType"], "content_type": n["contentType"],
			"originalLanguageCode": n["originalLanguageCode"],
			"durationSeconds":      n["durationSeconds"],
			"price":                price, "rentPrice": price, "rent_price": price,
			"is_rent": 1, "isRent": 1, "monetization": "TVOD",
			"purchaseType": n["purchaseType"], "purchase_type": n["purchaseType"],
			"validityHours": hours, "validity_hours": hours, "rentalDurationHours": hours, "rent_day": float64(hours) / 24,
			"currency": n["currency"], "isActive": true,
		})
	}
	return map[string]interface{}{"data": out, "result": out, "products": out}, nil
}

func (s *CommerceDomainService) ListTVODPurchases(ctx context.Context, uid int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, err := s.repo.ListActiveUserTVODPurchases(ctx, uid)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := make([]map[string]interface{}, 0)
	for _, n := range rows {
		exp := n["expiresAt"]
		if exp == nil {
			exp = n["validUntil"]
		}
		if t, ok := exp.(time.Time); ok && !t.IsZero() && t.Before(now) {
			continue
		} else if sv, ok := exp.(string); ok && sv != "" {
			if t, err := time.Parse(time.RFC3339Nano, sv); err == nil && t.Before(now) {
				continue
			}
			if t, err := time.Parse(time.RFC3339, sv); err == nil && t.Before(now) {
				continue
			}
		}
		cid := repository.ToInt64(n["contentId"])
		itemID := cid
		if itemID == 0 {
			itemID = repository.ToInt64(n["id"])
		}
		poster := repository.FirstNonNil(n["posterUrl"], n["poster_url"], "")
		landscape := repository.FirstNonNil(n["landscapeImageUrl"], n["landscape_image_url"], poster)
		out = append(out, map[string]interface{}{
			"id": itemID, "purchaseId": n["id"], "contentId": cid, "content_id": cid,
			"userId": n["userId"], "user_id": n["userId"],
			"title": n["title"], "slug": n["slug"], "description": n["description"],
			"posterUrl": poster, "poster_url": poster,
			"landscapeImageUrl": landscape, "landscape_image_url": landscape,
			"contentType": n["contentType"], "content_type": n["contentType"],
			"durationSeconds": n["durationSeconds"],
			"price":           repository.ToFloat64Any(n["price"]), "rentPrice": repository.ToFloat64Any(n["price"]),
			"purchaseType": n["purchaseType"],
			"status":       "ACTIVE", "purchasedAt": n["purchasedAt"],
			"expiresAt": exp, "validUntil": exp, "rent_expiry_date": exp,
			"is_rent": 1, "isRent": 1, "isRented": 1, "is_rented": 1,
		})
	}
	return map[string]interface{}{"data": out, "result": out, "purchases": out}, nil
}

func (s *CommerceDomainService) TVODRentalStatus(ctx context.Context, uid, contentID int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("Sign in to check your rental")
	}
	if contentID <= 0 {
		return nil, BadRequestErr("Content ID is required")
	}
	active, expiry, err := s.repo.GetActiveTVODRental(ctx, uid, contentID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"active": active, "expiresAt": expiry}, nil
}

func (s *CommerceDomainService) EpisodeRentalStatus(ctx context.Context, uid, contentID, episodeID int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("Sign in to check your rental")
	}
	if contentID <= 0 || episodeID <= 0 {
		return nil, BadRequestErr("Content and episode IDs are required")
	}
	active, expiry, err := s.repo.GetActiveEpisodeTVODRental(ctx, uid, contentID, episodeID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"active": active, "expiresAt": expiry}, nil
}

func (s *CommerceDomainService) PurchaseTVOD(ctx context.Context, uid int64, body map[string]interface{}) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("Authentication required for TVOD purchase")
	}
	if !s.repo.UserExists(ctx, uid) {
		return nil, UnauthorizedErr("User account not found")
	}
	if s.repo.IsProducerOnlyUser(ctx, uid) {
		return nil, ForbiddenErr("Producer-only accounts cannot purchase subscriptions. Please sign in or register with a regular viewer (USER) account.")
	}
	contentID := repository.ToInt64(repository.FirstNonNil(body["contentId"], body["content_id"], body["videoId"], body["video_id"], body["id"]))
	if contentID <= 0 {
		return nil, BadRequestErr("Content ID is required")
	}
	purchases, err := s.ListTVODPurchases(ctx, uid)
	if err != nil {
		return nil, err
	}
	if rows, ok := purchases["purchases"].([]map[string]interface{}); ok {
		for _, purchase := range rows {
			if repository.ToInt64(purchase["contentId"]) == contentID {
				return map[string]interface{}{"data": purchase, "result": []interface{}{purchase}, "status": "ok"}, nil
			}
		}
	}
	return nil, NewServiceError(http.StatusPaymentRequired, "Verify the rental payment before accessing this title")
}

// ValidateCoupon validates a coupon code and calculates the discount amount.
func (s *CommerceDomainService) ValidateCoupon(ctx context.Context, code string, amount float64) (map[string]interface{}, error) {
	return s.ValidateCouponWithPlan(ctx, code, amount, 0)
}

// ValidateCouponWithPlan validates a coupon code against optional plan scope and calculates the discount amount.
func (s *CommerceDomainService) ValidateCouponWithPlan(ctx context.Context, code string, amount float64, planID int64) (map[string]interface{}, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, BadRequestErr("code required")
	}
	n, err := s.repo.GetActiveCouponByCode(ctx, code)
	if err != nil {
		return nil, NotFoundErr("Invalid coupon")
	}
	if v, ok := n["isActive"].(bool); ok && !v {
		return nil, BadRequestErr("Coupon is inactive")
	}
	now := time.Now().UTC()
	if vf, ok := n["validFrom"].(time.Time); ok && !vf.IsZero() && now.Before(vf) {
		return nil, BadRequestErr("Coupon not yet valid")
	}
	if vu, ok := n["validUntil"].(time.Time); ok && !vu.IsZero() && now.After(vu) {
		return nil, BadRequestErr("Coupon has expired")
	}
	usageLimit := repository.ToInt64(n["usageLimit"])
	usedCount := repository.ToInt64(n["usedCount"])
	if usageLimit > 0 && usedCount >= usageLimit {
		return nil, BadRequestErr("Coupon usage limit reached")
	}
	if planID > 0 {
		if appPlan := repository.ToInt64(repository.FirstNonNil(n["applicablePlanId"], n["applicable_plan_id"], n["planId"])); appPlan > 0 && appPlan != planID {
			return nil, BadRequestErr("Coupon is not applicable for this subscription plan")
		}
	}
	discType := strings.ToUpper(fmt.Sprintf("%v", n["discountType"]))
	discVal := repository.ToFloat64Any(n["discountValue"])
	maxDisc := repository.ToFloat64Any(n["maxDiscountAmount"])
	if maxDisc == 0 {
		maxDisc = repository.ToFloat64Any(n["maximumDiscount"])
	}
	minAmt := repository.ToFloat64Any(n["minOrderAmount"])
	if minAmt == 0 {
		minAmt = repository.ToFloat64Any(n["minimumAmount"])
	}
	if minAmt > 0 && amount > 0 && amount < minAmt {
		return nil, BadRequestErr("Minimum order amount not met")
	}
	discount := discVal
	if discType == "PERCENT" || discType == "PERCENTAGE" {
		discount = amount * discVal / 100.0
	}
	if maxDisc > 0 && discount > maxDisc {
		discount = maxDisc
	}
	if discount < 0 {
		discount = 0
	}
	if amount > 0 && discount > amount {
		discount = amount
	}
	resp := map[string]interface{}{"code": code, "discountAmount": discount, "discount_amount": discount, "discountType": discType, "discountValue": discVal}
	return map[string]interface{}{"data": resp, "result": resp, "status": "ok"}, nil
}

// CreatePaymentOrder creates a Razorpay or 100%-coupon free payment order and returns checkout details.
func (s *CommerceDomainService) CreatePaymentOrder(ctx context.Context, uid int64, body map[string]interface{}) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("Authentication required to create a payment order")
	}
	if !s.repo.UserExists(ctx, uid) {
		return nil, UnauthorizedErr("User account not found")
	}
	if s.repo.IsProducerOnlyUser(ctx, uid) {
		return nil, ForbiddenErr("Producer-only accounts cannot purchase subscriptions. Please sign in or register with a regular viewer (USER) account.")
	}

	planID := repository.ToInt64(body["planId"])
	if planID == 0 {
		planID = repository.ToInt64(body["plan_id"])
	}
	if planID == 0 {
		planID = repository.ToInt64(body["package_id"])
	}
	if planID == 0 {
		planID = repository.ToInt64(body["packageId"])
	}
	contentID := repository.ToInt64(body["contentId"])
	if contentID == 0 {
		contentID = repository.ToInt64(body["content_id"])
	}
	if contentID == 0 {
		contentID = repository.ToInt64(body["video_id"])
	}
	episodeID := repository.ToInt64(repository.FirstNonNil(body["episodeId"], body["episode_id"]))
	if episodeID < 0 || (episodeID > 0 && (contentID <= 0 || planID > 0)) {
		return nil, BadRequestErr("Episode rental requires a series and episode ID")
	}
	couponCode := strings.ToUpper(strings.TrimSpace(fmt.Sprintf("%v", repository.FirstNonNil(body["couponCode"], body["coupon_code"]))))
	if couponCode == "<NIL>" {
		couponCode = ""
	}

	currency := "INR"
	baseAmount := 0.0
	itemTitle := "MaxxPixels Subscription"
	orderType := "SUBSCRIPTION"
	var planRow map[string]interface{}
	var rentalHours int64

	if planID > 0 {
		pn, err := s.repo.GetPlanByID(ctx, planID)
		if err != nil {
			return nil, NotFoundErr("This plan is unavailable. Choose an active subscription plan.")
		}
		if b, ok := pn["singleUseOnly"].(bool); ok && b {
			if s.repo.HasUserUsedSingleUsePlan(ctx, uid, planID) {
				return nil, BadRequestErr("This plan is for single-time use only and has already been used on your account.")
			}
		}
		// Always compute authoritative price from the database plan to prevent client amount/paise tampering.
		planPrice := repository.ToFloat64Any(pn["discountPrice"])
		if planPrice <= 0 {
			planPrice = repository.ToFloat64Any(pn["price"])
		}
		if planPrice <= 0 {
			return nil, BadRequestErr("Subscription plan price is not configured")
		}
		baseAmount = planPrice
		if v, ok := pn["currency"].(string); ok && strings.TrimSpace(v) != "" {
			currency = strings.ToUpper(strings.TrimSpace(v))
		}
		if v, ok := pn["name"].(string); ok && strings.TrimSpace(v) != "" {
			itemTitle = v
		}
		planRow = pn
	} else if contentID > 0 {
		orderType = "TVOD"
		var active bool
		var expiry *time.Time
		var err error
		if episodeID > 0 {
			active, expiry, err = s.repo.GetActiveEpisodeTVODRental(ctx, uid, contentID, episodeID)
		} else {
			active, expiry, err = s.repo.GetActiveTVODRental(ctx, uid, contentID)
		}
		if err != nil {
			return nil, fmt.Errorf("check existing TVOD rental: %w", err)
		}
		if active {
			return nil, NewServiceJSONError(http.StatusConflict, map[string]interface{}{
				"code": "TVOD_ALREADY_RENTED", "message": "You already have an active rental for this title.",
				"expiresAt": expiry,
			})
		}
		var offer map[string]interface{}
		if episodeID > 0 {
			offer, err = s.repo.GetEpisodeTVODOffer(ctx, contentID, episodeID)
		} else {
			offer, err = s.repo.GetTVODOffer(ctx, contentID)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundErr("This title is not available to rent")
		}
		if err != nil {
			return nil, err
		}
		baseAmount = repository.ToFloat64Any(offer["price"])
		rentalHours = repository.ToInt64(offer["validityHours"])
		if baseAmount <= 0 || rentalHours <= 0 {
			return nil, BadRequestErr("Rental price and duration are not configured")
		}
		if code := repository.StrVal(offer, "currency"); code != "" {
			currency = strings.ToUpper(code)
		}
		if title := repository.StrVal(offer, "contentTitle"); title != "" {
			itemTitle = "Rent: " + title
		}
	} else {
		return nil, BadRequestErr("Either planId or contentId is required to create a payment order")
	}

	discountAmount := 0.0
	finalAmount := baseAmount
	if couponCode != "" {
		if n, err := s.repo.GetActiveCouponByCode(ctx, couponCode); err == nil {
			if appPlan := repository.ToInt64(repository.FirstNonNil(n["applicablePlanId"], n["applicable_plan_id"], n["planId"])); appPlan > 0 && appPlan != planID {
				return nil, BadRequestErr("Coupon is not applicable for this purchase")
			}
			minimum := repository.ToFloat64Any(repository.FirstNonNil(n["minOrderAmount"], n["minimumAmount"]))
			if minimum > 0 && baseAmount < minimum {
				return nil, BadRequestErr("Minimum order amount not met")
			}
			nowC := time.Now().UTC()
			if vf, ok := n["validFrom"].(time.Time); ok && !vf.IsZero() && nowC.Before(vf) {
				return nil, BadRequestErr("Coupon not yet valid")
			}
			if vu, ok := n["validUntil"].(time.Time); ok && !vu.IsZero() && nowC.After(vu) {
				return nil, BadRequestErr("Coupon has expired")
			}
			if ul, uc := repository.ToInt64(n["usageLimit"]), repository.ToInt64(n["usedCount"]); ul > 0 && uc >= ul {
				return nil, BadRequestErr("Coupon usage limit reached")
			}
			perUser := int(repository.ToInt64(n["usagePerUser"]))
			if perUser <= 0 {
				perUser = 1
			}
			if used := s.repo.CountUserCouponRedemptions(ctx, uid, couponCode); int(used) >= perUser {
				return nil, BadRequestErr("You have already redeemed this coupon the maximum number of times.")
			}
			dt := strings.ToUpper(fmt.Sprintf("%v", n["discountType"]))
			dv := repository.ToFloat64Any(n["discountValue"])
			maxD := repository.ToFloat64Any(n["maxDiscountAmount"])
			if maxD == 0 {
				maxD = repository.ToFloat64Any(n["maximumDiscount"])
			}
			if dt == "PERCENT" || dt == "PERCENTAGE" {
				discountAmount = baseAmount * dv / 100
			} else {
				discountAmount = dv
			}
			if maxD > 0 && discountAmount > maxD {
				discountAmount = maxD
			}
			if discountAmount < 0 {
				discountAmount = 0
			}
			if discountAmount > finalAmount {
				discountAmount = finalAmount
			}
			finalAmount = baseAmount - discountAmount
		} else {
			couponCode = ""
		}
	}

	isAutopay := false
	if planRow != nil {
		if b, ok := planRow["isAutopayEligible"].(bool); ok && b {
			isAutopay = true
		}
	}
	for _, k := range []string{"enableAutopay", "enable_autopay", "autopay"} {
		if v, ok := body[k].(bool); ok && v {
			isAutopay = true
		}
	}
	billingPeriod := "MONTHLY"
	if planRow != nil {
		if v, ok := planRow["billingPeriod"].(string); ok && strings.TrimSpace(v) != "" {
			billingPeriod = v
		}
		if v, ok := planRow["billingCycle"].(string); ok && strings.TrimSpace(v) != "" && billingPeriod == "MONTHLY" {
			billingPeriod = v
		}
	}

	if orderType == "TVOD" && finalAmount > 0 && math.Round(finalAmount*100) < 100 {
		return nil, BadRequestErr("Razorpay rental payments must be at least 100 paise")
	}

	receipt := fmt.Sprintf("rcpt_%d_%d", time.Now().UnixMilli(), time.Now().UnixNano()%1000000)
	isFree := finalAmount <= 0
	keyID := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
	keySecret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
	var rzpOrderID string
	var rzpSubID interface{}
	isLive := false
	if isFree {
		rzpOrderID = fmt.Sprintf("free_%d_%d", time.Now().UnixMilli(), time.Now().UnixNano()%1000000)
	} else {
		if keyID == "" || keySecret == "" {
			return nil, NewServiceError(500, "Razorpay is not configured (RAZORPAY_KEY_ID/RAZORPAY_KEY_SECRET)")
		}
		if isAutopay && planRow != nil {
			rzpPlanID := strings.TrimSpace(fmt.Sprintf("%v", repository.FirstNonNil(planRow["razorpayPlanId"], planRow["razorpay_plan_id"])))
			if rzpPlanID != "" && rzpPlanID != "<nil>" {
				subBody := map[string]interface{}{
					"plan_id":         rzpPlanID,
					"total_count":     120,
					"quantity":        1,
					"customer_notify": 1,
					"notes":           map[string]interface{}{"userId": uid, "planId": planID, "orderType": orderType},
				}
				sb, _ := json.Marshal(subBody)
				sreq, _ := http.NewRequestWithContext(ctx, "POST", "https://api.razorpay.com/v1/subscriptions", strings.NewReader(string(sb)))
				sreq.SetBasicAuth(keyID, keySecret)
				sreq.Header.Set("Content-Type", "application/json")
				if sresp, serr := s.httpClient.Do(sreq); serr == nil {
					srb, _ := io.ReadAll(sresp.Body)
					sresp.Body.Close()
					if sresp.StatusCode >= 200 && sresp.StatusCode < 300 {
						var rzpSub map[string]interface{}
						_ = json.Unmarshal(srb, &rzpSub)
						if sid, _ := rzpSub["id"].(string); strings.TrimSpace(sid) != "" {
							rzpSubID = strings.TrimSpace(sid)
						}
					} else {
						log.Printf("[RAZORPAY SUBSCRIPTION] status=%d body=%s (falling back to order)", sresp.StatusCode, string(srb))
					}
				}
			}
		}
		amountPaise := int64(math.Round(finalAmount * 100))
		if amountPaise < 100 {
			amountPaise = 100
		}
		rzpBody := map[string]interface{}{"amount": amountPaise, "currency": currency, "receipt": receipt, "notes": map[string]interface{}{"userId": uid, "planId": planID, "contentId": contentID, "orderType": orderType}}
		b, _ := json.Marshal(rzpBody)
		req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.razorpay.com/v1/orders", strings.NewReader(string(b)))
		req.SetBasicAuth(keyID, keySecret)
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.httpClient.Do(req)
		if err != nil {
			return nil, NewServiceErrorWithCause(502, "Unable to create payment order", err)
		}
		defer resp.Body.Close()
		rb, _ := io.ReadAll(resp.Body)
		var rzp map[string]interface{}
		_ = json.Unmarshal(rb, &rzp)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			log.Printf("[RAZORPAY ORDER] status=%d body=%s", resp.StatusCode, string(rb))
			return nil, NewServiceError(502, "Unable to create payment order")
		}
		rzpOrderID, _ = rzp["id"].(string)
		isLive = true
	}

	now := time.Now().UTC()
	po := map[string]interface{}{
		"user_id": uid, "plan_id": repository.NilIfZero(planID), "content_id": repository.NilIfZero(contentID),
		"order_id": rzpOrderID, "provider_order_id": rzpOrderID, "provider": "RAZORPAY",
		"status": "CREATED", "currency": currency, "amount": finalAmount, "original_amount": baseAmount,
		"discount_amount": discountAmount, "final_amount": finalAmount, "coupon_code": repository.NilIfEmpty(couponCode),
		"order_type": orderType, "receipt_number": receipt, "created_at": now, "updated_at": now,
	}
	if rentalHours > 0 {
		po["validity_hours"] = rentalHours
	}
	if episodeID > 0 {
		po["episode_id"] = episodeID
	}
	if rzpSubID != nil {
		po["subscription_id"] = rzpSubID
	}
	if isFree {
		po["provider"] = "COUPON_100_PERCENT"
	}
	dbOrderID, err := s.repo.CreatePaymentOrder(ctx, po)
	if err != nil {
		return nil, fmt.Errorf("save payment order: %w", err)
	}

	amountPaise := int64(math.Round(finalAmount * 100))
	result := map[string]interface{}{
		"id": dbOrderID, "dbOrderId": dbOrderID, "orderId": rzpOrderID, "order_id": rzpOrderID,
		"providerOrderId": rzpOrderID, "razorpayOrderId": rzpOrderID, "razorpay_order_id": rzpOrderID,
		"gatewayOrderId": rzpOrderID, "gateway_order_id": rzpOrderID,
		"subscriptionId": rzpSubID, "subscription_id": rzpSubID, "razorpay_subscription_id": rzpSubID,
		"isAutopay": isAutopay, "autopayEnabled": isAutopay,
		"billingPeriod": billingPeriod, "billing_period": billingPeriod,
		"receiptNumber": receipt, "receipt": receipt, "orderType": orderType, "itemTitle": itemTitle,
		"originalAmount": baseAmount, "discountAmount": discountAmount, "finalAmount": finalAmount,
		"amount": amountPaise, "amountInRupees": finalAmount, "currency": currency,
		"provider": po["provider"], "keyId": keyID, "key_id": keyID, "key": keyID,
		"status": "CREATED", "isFree": isFree, "isLiveOrder": isLive,
	}
	if rentalHours > 0 {
		result["validityHours"] = rentalHours
	}
	if isFree {
		if _, err := s.repo.FulfillPaymentOrder(ctx, dbOrderID, uid, "free_pay_"+receipt, "free_signature", body); err != nil {
			return nil, err
		}
		result["status"] = "SUCCESS"
		result["verified"] = true
		result["success"] = true
		result["subscription_active"] = true
		result["is_subscribed"] = true
	}
	return map[string]interface{}{"result": []interface{}{result}, "data": result, "success": true, "status": 200, "message": "Order created"}, nil
}

// VerifyPayment verifies Razorpay signatures and fulfills the payment order.
func (s *CommerceDomainService) VerifyPayment(ctx context.Context, uid int64, body map[string]interface{}) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("Authentication required to verify payment")
	}
	if s.repo.IsProducerOnlyUser(ctx, uid) {
		return nil, ForbiddenErr("Producer-only accounts cannot purchase subscriptions. Please sign in or register with a regular viewer (USER) account.")
	}
	ids := []string{}
	for _, k := range []string{"razorpay_subscription_id", "subscriptionId", "subscription_id", "razorpay_order_id", "razorpayOrderId", "providerOrderId", "orderId", "order_id", "gatewayOrderId", "gateway_order_id", "dbOrderId"} {
		if v, ok := body[k]; ok {
			sv := strings.TrimSpace(fmt.Sprintf("%v", v))
			if sv != "" && sv != "<nil>" {
				ids = append(ids, sv)
			}
		}
	}
	payID := strings.TrimSpace(fmt.Sprintf("%v", repository.FirstNonNil(body["razorpay_payment_id"], body["razorpayPaymentId"], body["providerPaymentId"], body["paymentId"], body["gateway_payment_id"], body["transaction_id"])))
	if payID == "<nil>" || payID == "" {
		payID = fmt.Sprintf("pay_%d", time.Now().UnixNano())
	}
	sig := strings.TrimSpace(fmt.Sprintf("%v", repository.FirstNonNil(body["razorpay_signature"], body["razorpaySignature"], body["signature"], body["gateway_signature"])))
	if sig == "<nil>" {
		sig = ""
	}

	n, err := s.repo.FindPaymentOrderByIdentifiers(ctx, ids)
	if err != nil || n == nil {
		return nil, NotFoundErr("Payment order not found")
	}
	ordUserID := repository.ToInt64(n["userId"])
	if ordUserID != uid {
		return nil, ForbiddenErr("Order does not belong to the authenticated user")
	}
	if strings.ToUpper(fmt.Sprintf("%v", n["status"])) == "PAID" {
		return map[string]interface{}{"verified": true, "idempotent": true, "status": 200, "paymentStatus": "SUCCESS", "success": true, "orderId": n["id"]}, nil
	}

	finalAmount := repository.ToFloat64Any(n["finalAmount"])
	if finalAmount == 0 {
		finalAmount = repository.ToFloat64Any(n["amount"])
	}
	provider := strings.ToUpper(fmt.Sprintf("%v", n["provider"]))
	isFree := finalAmount == 0 && provider == "COUPON_100_PERCENT"
	if !isFree {
		if provider != "RAZORPAY" {
			return nil, BadRequestErr("Unsupported payment provider")
		}
		secret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
		if secret == "" && s.cfg != nil {
			secret = s.cfg.RazorpayKeySecret
		}
		subID, _ := n["subscriptionId"].(string)
		oid := fmt.Sprintf("%v", n["providerOrderId"])
		if oid == "<nil>" || oid == "" {
			oid = fmt.Sprintf("%v", n["orderId"])
		}
		if !VerifyRazorpaySignature(oid, payID, subID, sig, secret) {
			return nil, BadRequestErr("Invalid payment signature")
		}
		currency, _ := n["currency"].(string)
		if err := s.checkCapturedPayment(ctx, payID, oid, subID, finalAmount, currency, secret); err != nil {
			return nil, err
		}
	}
	return s.repo.FulfillPaymentOrder(ctx, repository.ToInt64(n["id"]), uid, payID, sig, body)
}

func (s *CommerceDomainService) checkCapturedPayment(ctx context.Context, paymentID, orderID, subscriptionID string, amount float64, currency, secret string) error {
	keyID := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
	if keyID == "" && s.cfg != nil {
		keyID = s.cfg.RazorpayKeyID
	}
	if keyID == "" {
		return NewServiceError(503, "Payment verification is unavailable")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.razorpay.com/v1/payments/"+url.PathEscape(paymentID), nil)
	if err != nil {
		return BadRequestErr("Invalid payment ID")
	}
	req.SetBasicAuth(keyID, secret)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return NewServiceErrorWithCause(502, "Unable to check payment status", err)
	}
	defer resp.Body.Close()
	var payment struct {
		ID             string `json:"id"`
		OrderID        string `json:"order_id"`
		Status         string `json:"status"`
		Amount         int64  `json:"amount"`
		AmountRefunded int64  `json:"amount_refunded"`
		Currency       string `json:"currency"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payment) != nil {
		return NewServiceError(502, "Unable to check payment status")
	}
	if payment.Status != "captured" {
		return ConflictErr("Payment capture has not been confirmed yet")
	}
	if payment.ID != paymentID || payment.AmountRefunded != 0 ||
		payment.Amount != max(100, int64(math.Round(amount*100))) || !strings.EqualFold(payment.Currency, currency) ||
		(subscriptionID == "" && payment.OrderID != orderID) {
		return BadRequestErr("Payment does not match the checkout order")
	}
	return nil
}

func (s *CommerceDomainService) dispatchPaymentConfirmedAsync(ctx context.Context, userID, planID int64, amount float64, currency, providerPaymentID string, now time.Time) {
	email, fullName, planName := s.repo.GetUserAndPlanForEmail(ctx, userID, planID)
	if email != "" && s.email != nil {
		subj, body := notification.PaymentConfirmedEmail(fullName, planName, fmt.Sprintf("₹%.2f %s", amount, currency), providerPaymentID, now.Format("02 Jan 2006 15:04 MST"))
		s.async.Go("email.payment.confirmed", func(bg context.Context) {
			if err := s.email.Send(bg, email, subj, body); err == nil {
				s.repo.RecordNotificationHistory(bg, "EMAIL", email, subj, "Payment confirmed", "sent", "ok")
			}
		})
	}
}

// ProcessRazorpayWebhook verifies webhook HMAC signature, checks idempotency, and processes the event.
func (s *CommerceDomainService) ProcessRazorpayWebhook(ctx context.Context, rawBody []byte, sig string) (map[string]interface{}, error) {
	secret := strings.TrimSpace(os.Getenv("RAZORPAY_WEBHOOK_SECRET"))
	if secret == "" && s.cfg != nil {
		secret = strings.TrimSpace(s.cfg.RazorpayWebhookSecret)
	}
	if secret == "" {
		return nil, NewServiceError(http.StatusServiceUnavailable, "Payment webhook is unavailable")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	provided, err := hex.DecodeString(strings.TrimSpace(sig))
	if err != nil || !hmac.Equal(provided, mac.Sum(nil)) {
		return nil, BadRequestErr("invalid signature")
	}
	var evt map[string]interface{}
	if err := json.Unmarshal(rawBody, &evt); err != nil {
		return nil, BadRequestErr("invalid json")
	}
	eventType, _ := evt["event"].(string)
	digest := sha256.Sum256(rawBody)
	eventID := hex.EncodeToString(digest[:])
	claimed, err := s.repo.ClaimWebhookEvent(ctx, "razorpay", eventID, eventType)
	if err != nil {
		return nil, fmt.Errorf("claim Razorpay webhook: %w", err)
	}
	if !claimed {
		return map[string]interface{}{"status": "ok", "duplicate": true}, nil
	}

	if err := s.handleRazorpayEvent(ctx, eventType, evt); err != nil {
		log.Printf("[razorpay-webhook] event=%s id=%s err=%v", eventType, eventID, err)
		s.repo.UpdateWebhookStatus("razorpay", eventID, "failed", err.Error())
		return nil, fmt.Errorf("process Razorpay webhook: %w", err)
	}
	s.repo.UpdateWebhookStatus("razorpay", eventID, "processed", "")
	return map[string]interface{}{"status": "ok", "processed": true}, nil
}

func (s *CommerceDomainService) handleRazorpayEvent(ctx context.Context, eventType string, evt map[string]interface{}) error {
	payload, _ := evt["payload"].(map[string]interface{})
	entity := func(key string) map[string]interface{} {
		if payload == nil {
			return nil
		}
		obj, _ := payload[key].(map[string]interface{})
		ent, _ := obj["entity"].(map[string]interface{})
		return ent
	}
	payment := entity("payment")
	subEnt := entity("subscription")
	invoice := entity("invoice")
	now := time.Now().UTC()

	handlePay := func(status string) error {
		order := entity("order")
		isNew, uid, pid, amt, cur, ppid, err := s.repo.UpsertRazorpayPayment(ctx, payment, order, status, now)
		if err == nil && isNew {
			s.dispatchPaymentConfirmedAsync(ctx, uid, pid, amt, cur, ppid, now)
		}
		return err
	}

	switch eventType {
	case "payment.captured", "order.paid":
		return handlePay("CAPTURED")
	case "payment.failed":
		return handlePay("FAILED")
	case "subscription.activated", "subscription.charged":
		return s.applySubscriptionWebhook(ctx, subEnt, payment, false)
	case "subscription.pending", "subscription.halted":
		return s.applySubscriptionWebhook(ctx, subEnt, payment, true)
	case "invoice.paid":
		if subID := repository.StrVal(invoice, "subscription_id"); subID != "" {
			_, _, _, err := s.reconcileRazorpaySubscriptions(ctx, 0, subID)
			return err
		}
	case "subscription.cancelled", "subscription.completed":
		if subEnt != nil {
			status := "CANCELLED"
			if eventType == "subscription.completed" {
				status = "EXPIRED"
			}
			return s.repo.UpsertRazorpaySubscription(ctx, subEnt, status, now)
		}
	case "invoice.payment_failed":
		if payment != nil {
			return handlePay("FAILED")
		}
	}
	return nil
}

func (s *CommerceDomainService) AdminListPlans(ctx context.Context) ([]map[string]interface{}, error) {
	rows, err := s.repo.AdminListPlans(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if desc, ok := row["description"].(string); ok && isStaleAdminPlanDesc(desc) {
			row["description"] = ""
		}
	}
	return rows, nil
}

func (s *CommerceDomainService) AdminCreatePlan(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	norm := repository.NormalizePlanBody(body)
	if desc, ok := norm["description"].(string); ok && isStaleAdminPlanDesc(desc) {
		norm["description"] = nil
	}
	return s.repo.AdminCreatePlan(ctx, norm)
}

func (s *CommerceDomainService) AdminTogglePlanStatus(ctx context.Context, id int64) (bool, error) {
	return s.repo.AdminTogglePlanStatus(ctx, id)
}

func (s *CommerceDomainService) AdminUpdatePlan(ctx context.Context, id int64, body map[string]interface{}) error {
	norm := repository.NormalizePlanBody(body)
	if desc, ok := norm["description"].(string); ok && isStaleAdminPlanDesc(desc) {
		norm["description"] = nil
	}
	return s.repo.AdminUpdatePlan(ctx, id, norm)
}

func (s *CommerceDomainService) AdminDeletePlan(ctx context.Context, id int64) error {
	return s.repo.AdminDeletePlan(ctx, id)
}

func (s *CommerceDomainService) AdminGetPaymentAnalytics(ctx context.Context) map[string]interface{} {
	totalRevenue, activeSubs, txCount := s.repo.AdminGetPaymentAnalytics(ctx)
	arpu := 0.0
	if activeSubs > 0 {
		arpu = totalRevenue / float64(activeSubs)
	}
	return map[string]interface{}{
		"totalRevenue":           totalRevenue,
		"activeSubscribersCount": activeSubs,
		"totalTransactions":      txCount,
		"arpu":                   arpu,
	}
}

func (s *CommerceDomainService) AdminListPayments(ctx context.Context, search, billingType string) ([]map[string]interface{}, error) {
	return s.repo.AdminListPayments(ctx, search, billingType)
}

func (s *CommerceDomainService) AdminListTVODPurchases(ctx context.Context, filter repositories.TVODPurchaseFilter, page int) (map[string]interface{}, error) {
	const pageSize = 25
	rows, total, err := s.repo.AdminListTVODPurchases(ctx, filter, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"items": rows, "total": total, "pageSize": pageSize}, nil
}

func (s *CommerceDomainService) VisitAdminTVODPurchases(ctx context.Context, filter repositories.TVODPurchaseFilter, visit func(repositories.TVODPurchaseExportRow) error) error {
	return s.repo.VisitAdminTVODPurchases(ctx, filter, visit)
}

func (s *CommerceDomainService) SetRefundOTPStore(store loginOTPStore) {
	s.refundOTPs = store
}

func (s *CommerceDomainService) RequestRefundOTP(ctx context.Context, userID, paymentID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("Authentication required")
	}
	recipient := strings.TrimSpace(os.Getenv("REFUND_OTP_EMAIL"))
	if recipient == "" || s.email == nil || s.refundOTPs == nil {
		return nil, NewServiceError(503, "Refund verification delivery is unavailable")
	}
	if _, err := s.repo.AdminGetPaymentByID(ctx, paymentID); err != nil {
		return nil, NotFoundErr("payment not found")
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return nil, NewServiceError(503, "Refund verification is unavailable")
	}
	code := fmt.Sprintf("%06d", number.Int64())
	key := fmt.Sprintf("refund:%d:%d", userID, paymentID)
	if err := s.refundOTPs.StoreLoginOTP(ctx, key, code, 5*time.Minute); err != nil {
		return nil, NewServiceError(503, "Refund verification is unavailable")
	}
	body := fmt.Sprintf("Refund verification code for payment %d: %s. This code expires in five minutes.", paymentID, code)
	if err := s.email.Send(ctx, recipient, "MaxxPixels refund verification", body); err != nil {
		return nil, NewServiceError(503, "Could not deliver the refund verification code")
	}
	return map[string]interface{}{"status": "otp_sent", "message": "Verification code sent to the configured finance mailbox"}, nil
}

func (s *CommerceDomainService) ConfirmRefund(ctx context.Context, userID, id int64, otp, reason string) error {
	if userID <= 0 {
		return UnauthorizedErr("Authentication required")
	}
	if s.refundOTPs == nil {
		return NewServiceError(503, "Refund verification is unavailable")
	}
	if reason == "" {
		reason = "Admin verified refund"
	}
	key := fmt.Sprintf("refund:%d:%d", userID, id)
	result, err := s.refundOTPs.ConsumeLoginOTP(ctx, key, strings.TrimSpace(otp))
	if err != nil {
		return NewServiceError(503, "Refund verification is unavailable")
	}
	if result != "verified" {
		return BadRequestErr("invalid or expired otp")
	}

	pn, err := s.repo.AdminGetPaymentByID(ctx, id)
	if err != nil {
		return NotFoundErr("payment not found")
	}
	if strings.ToUpper(fmt.Sprintf("%v", pn["status"])) == "REFUNDED" {
		return BadRequestErr("Payment has already been refunded.")
	}
	amt := repository.ToFloat64Any(pn["amount"])
	amtPaise := int64(math.Round(amt * 100))
	provider := strings.ToUpper(fmt.Sprintf("%v", pn["provider"]))
	ppid := fmt.Sprintf("%v", pn["providerPaymentId"])
	if ppid == "<nil>" {
		ppid = ""
	}
	if provider == "RAZORPAY" && strings.HasPrefix(ppid, "pay_") && amtPaise >= 100 {
		keyID := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
		keySecret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
		if keyID == "" || keySecret == "" {
			return NewServiceError(500, "Razorpay not configured for refund")
		}
		rb, _ := json.Marshal(map[string]interface{}{"amount": amtPaise, "notes": map[string]interface{}{"reason": reason}})
		req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.razorpay.com/v1/payments/"+ppid+"/refund", strings.NewReader(string(rb)))
		req.SetBasicAuth(keyID, keySecret)
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.httpClient.Do(req)
		if err != nil {
			return NewServiceErrorWithCause(502, "Unable to process refund", err)
		}
		defer resp.Body.Close()
		rbody, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			log.Printf("[REFUND] rzp status=%d body=%s", resp.StatusCode, string(rbody))
			return NewServiceErrorWithCause(502, "Unable to process refund", fmt.Errorf("payment provider returned HTTP %d", resp.StatusCode))
		}
	}
	return s.repo.AdminMarkPaymentRefunded(ctx, id, repository.ToInt64(pn["paymentOrderId"]), reason, time.Now().UTC())
}

var couponColsAllowed = map[string]bool{
	"code": true, "description": true, "discount_type": true, "discount_value": true,
	"is_active": true, "maximum_discount": true, "max_discount_amount": true,
	"minimum_amount": true, "min_order_amount": true, "usage_limit": true,
	"usage_per_user": true, "used_count": true, "applicable_plan_id": true,
	"valid_from": true, "valid_until": true, "created_at": true,
}

func normalizeAdminCouponBody(body map[string]interface{}) map[string]interface{} {
	out := repository.NormalizeSnakeBody(body, couponColsAllowed)
	if v, ok := body["maxUses"]; ok {
		out["usage_limit"] = v
	}
	if v, ok := body["usageLimit"]; ok {
		out["usage_limit"] = v
	}
	if v, ok := body["isActive"]; ok {
		out["is_active"] = v
	}
	if v, ok := out["max_discount_amount"]; ok {
		out["maximum_discount"] = v
	}
	if v, ok := out["maximum_discount"]; ok {
		if _, ok2 := out["max_discount_amount"]; !ok2 {
			out["max_discount_amount"] = v
		}
	}
	if v, ok := out["min_order_amount"]; ok {
		out["minimum_amount"] = v
	}
	if v, ok := out["minimum_amount"]; ok {
		if _, ok2 := out["min_order_amount"]; !ok2 {
			out["min_order_amount"] = v
		}
	}
	return out
}

func (s *CommerceDomainService) AdminListCoupons(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.AdminListCoupons(ctx)
}

func (s *CommerceDomainService) AdminCreateCoupon(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	return s.repo.AdminCreateCoupon(ctx, normalizeAdminCouponBody(body))
}

func (s *CommerceDomainService) AdminUpdateCoupon(ctx context.Context, id int64, body map[string]interface{}) error {
	return s.repo.AdminUpdateCoupon(ctx, id, normalizeAdminCouponBody(body))
}

func (s *CommerceDomainService) AdminDeleteCoupon(ctx context.Context, id int64) error {
	return s.repo.AdminDeleteCoupon(ctx, id)
}
