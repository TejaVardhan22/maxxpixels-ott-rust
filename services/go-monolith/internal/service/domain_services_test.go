package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/auth"
)

func computeTestHMAC(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyRazorpaySignature(t *testing.T) {
	secret := "rzp_test_secret_123"
	orderSig := computeTestHMAC("order_123|pay_456", secret)
	if !VerifyRazorpaySignature("order_123", "pay_456", "", orderSig, secret) {
		t.Fatalf("expected valid order signature to verify")
	}

	subSig := computeTestHMAC("pay_456|sub_789", secret)
	if !VerifyRazorpaySignature("", "pay_456", "sub_789", subSig, secret) {
		t.Fatalf("expected valid subscription signature to verify")
	}

	if VerifyRazorpaySignature("order_123", "pay_456", "", "deadbeef", secret) {
		t.Fatalf("expected tampered signature to fail")
	}
	if VerifyRazorpaySignature("order_123", "pay_456", "", orderSig, "") {
		t.Fatalf("expected empty secret to fail")
	}
}

func TestNormalizeIndianPhone(t *testing.T) {
	for _, raw := range []string{"+91 98765-43210", "919876543210", "9876543210"} {
		plus91, last10, ok := NormalizeIndianPhone(raw)
		if !ok || plus91 != "+919876543210" || last10 != "9876543210" {
			t.Fatalf("NormalizeIndianPhone(%q) = (%q, %q, %v)", raw, plus91, last10, ok)
		}
	}
	if _, _, ok := NormalizeIndianPhone("12345"); ok {
		t.Fatalf("expected short number to fail normalization")
	}
}

type stubCommerceRepo struct {
	repositories.CommerceAdminRepository
	coupon             map[string]interface{}
	plan               map[string]interface{}
	activePlans        []map[string]interface{}
	usedSingleUsePlans map[string]bool
	createdOrder       map[string]interface{}
	producerOnly       bool
	err                error
}

func (s *stubCommerceRepo) EnsureWebhookEventsTable() {}

func (s *stubCommerceRepo) HasActiveSubscription(_ context.Context, _ int64) (bool, map[string]interface{}) {
	return false, nil
}

func (s *stubCommerceRepo) ListActivePlans(_ context.Context) ([]map[string]interface{}, error) {
	out := make([]map[string]interface{}, 0, len(s.activePlans))
	for _, p := range s.activePlans {
		cp := make(map[string]interface{}, len(p))
		for k, v := range p {
			cp[k] = v
		}
		out = append(out, cp)
	}
	return out, nil
}

func (s *stubCommerceRepo) GetActiveCouponByCode(_ context.Context, _ string) (map[string]interface{}, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.coupon, nil
}

func (s *stubCommerceRepo) GetPlanByID(_ context.Context, _ int64) (map[string]interface{}, error) {
	if s.plan == nil {
		return nil, errors.New("plan not found")
	}
	return s.plan, nil
}

func (s *stubCommerceRepo) HasUserUsedSingleUsePlan(_ context.Context, userID, planID int64) bool {
	if s.usedSingleUsePlans == nil {
		return false
	}
	return s.usedSingleUsePlans[fmtKey(userID, planID)]
}

func fmtKey(userID, planID int64) string {
	return fmt.Sprintf("%d:%d", userID, planID)
}

func (s *stubCommerceRepo) CountUserCouponRedemptions(_ context.Context, _ int64, _ string) int64 {
	return 0
}

func (s *stubCommerceRepo) CreatePaymentOrder(_ context.Context, row map[string]interface{}) (int64, error) {
	s.createdOrder = row
	return 77, nil
}

func (s *stubCommerceRepo) FulfillPaymentOrder(_ context.Context, dbOrderID, _ int64, _, _ string, _ map[string]interface{}) (map[string]interface{}, error) {
	return map[string]interface{}{"verified": true, "status": 200, "orderId": dbOrderID}, nil
}

func (s *stubCommerceRepo) UserExists(_ context.Context, _ int64) bool {
	return true
}

func (s *stubCommerceRepo) IsProducerOnlyUser(_ context.Context, _ int64) bool {
	return s.producerOnly
}

func TestCommerceDomainService_ValidateCoupon(t *testing.T) {
	ctx := context.Background()

	// 1. Percentage with maxDiscountAmount cap
	repo := &stubCommerceRepo{
		coupon: map[string]interface{}{
			"isActive":          true,
			"discountType":      "PERCENTAGE",
			"discountValue":     float64(50),
			"maxDiscountAmount": float64(200),
		},
	}
	svc := NewCommerceDomainService(repo, nil, nil, nil, nil)
	res, err := svc.ValidateCoupon(ctx, "SAVE50", 1000)
	if err != nil {
		t.Fatalf("unexpected error for percentage coupon: %v", err)
	}
	data := res["data"].(map[string]interface{})
	if data["discountAmount"] != float64(200) {
		t.Fatalf("expected capped discountAmount 200, got %v", data["discountAmount"])
	}

	// 2. Flat discount
	repo.coupon = map[string]interface{}{
		"isActive":      true,
		"discountType":  "FLAT",
		"discountValue": float64(150),
	}
	res, err = svc.ValidateCoupon(ctx, "FLAT150", 500)
	if err != nil {
		t.Fatalf("unexpected error for flat coupon: %v", err)
	}
	if res["data"].(map[string]interface{})["discountAmount"] != float64(150) {
		t.Fatalf("expected flat discount 150, got %v", res["data"])
	}

	// 3. Minimum order amount not met
	repo.coupon = map[string]interface{}{
		"isActive":       true,
		"discountType":   "FLAT",
		"discountValue":  float64(50),
		"minOrderAmount": float64(500),
	}
	_, err = svc.ValidateCoupon(ctx, "MIN500", 299)
	if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected 400 for minOrderAmount violation, got %d (%v)", status, err)
	}

	// 4. Expired coupon
	repo.coupon = map[string]interface{}{
		"isActive":      true,
		"discountType":  "FLAT",
		"discountValue": float64(50),
		"validUntil":    time.Now().UTC().Add(-1 * time.Hour),
	}
	_, err = svc.ValidateCoupon(ctx, "OLD50", 500)
	if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected 400 for expired coupon, got %d (%v)", status, err)
	}

	// 5. Usage limit reached
	repo.coupon = map[string]interface{}{
		"isActive":      true,
		"discountType":  "FLAT",
		"discountValue": float64(50),
		"usageLimit":    int64(10),
		"usedCount":     int64(10),
	}
	_, err = svc.ValidateCoupon(ctx, "MAXED", 500)
	if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected 400 for exhausted coupon, got %d (%v)", status, err)
	}
}

type stubAuthRepo struct {
	repositories.AuthAccountRepository
	referredCount int64
	gotReferrer   int64
	gotReferred   int64
}

func (s *stubAuthRepo) CountUserReferralsAsReferred(_ context.Context, _ int64) (int64, error) {
	return s.referredCount, nil
}

func (s *stubAuthRepo) CreateReferral(_ context.Context, referrerID, referredID int64, _ string, _ time.Time) error {
	s.gotReferrer = referrerID
	s.gotReferred = referredID
	return nil
}

func TestAuthDomainService_ApplyReferral(t *testing.T) {
	ctx := context.Background()

	// Valid MXP42 for user 100
	repo := &stubAuthRepo{}
	svc := NewAuthDomainService(repo, nil, nil, nil, nil)
	if _, err := svc.ApplyReferral(ctx, 100, "mxp42"); err != nil {
		t.Fatalf("expected valid referral to succeed, got %v", err)
	}
	if repo.gotReferrer != 42 || repo.gotReferred != 100 {
		t.Fatalf("expected (42, 100), got (%d, %d)", repo.gotReferrer, repo.gotReferred)
	}

	// Self referral
	if _, err := svc.ApplyReferral(ctx, 100, "MXP100"); err == nil {
		t.Fatalf("expected self-referral to error")
	} else if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected 400 for self-referral, got %d", status)
	}

	// Invalid code
	if _, err := svc.ApplyReferral(ctx, 100, "BADCODE"); err == nil {
		t.Fatalf("expected invalid code to error")
	} else if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected 400 for invalid code, got %d", status)
	}

	// Duplicate referral -> 409
	repo.referredCount = 1
	if _, err := svc.ApplyReferral(ctx, 100, "MXP42"); err == nil {
		t.Fatalf("expected duplicate referral to error")
	} else if status, _, _ := ExtractServiceError(err); status != 409 {
		t.Fatalf("expected 409 for duplicate referral, got %d", status)
	}
}

type stubProducerRepo struct {
	repositories.ProducerAdminRepository
	conflict bool
	err      error
}

func (s *stubProducerRepo) CheckProducerUpdateTarget(_ context.Context, _ int64, _ string) (bool, int64, bool, error) {
	return true, 7, s.conflict, s.err
}

func (s *stubProducerRepo) GetProducerByRequestUser(_ context.Context, uid int64) (map[string]interface{}, int64, error) {
	return map[string]interface{}{"id": int64(5), "userId": uid}, 5, nil
}

func (s *stubProducerRepo) IsContentOwnedByProducer(_ context.Context, producerID, contentID int64) bool {
	return producerID == 5 && contentID == 10
}

func (s *stubProducerRepo) ResetProducerPassword(_ context.Context, _ int64, _ string) (string, error) {
	return "p@studio.maxxpixels.com", nil
}

func TestProducerDomainService_UpdateProducerDetails_EmailConflict(t *testing.T) {
	svc := NewProducerDomainService(&stubProducerRepo{conflict: true}, nil, nil, nil)
	_, err := svc.UpdateProducerDetails(context.Background(), 5, map[string]interface{}{
		"email": "taken@studio.maxxpixels.com",
	})
	var se *ServiceError
	if !errors.As(err, &se) || se.Status != 409 {
		t.Fatalf("expected 409 ServiceError on email conflict, got %v", err)
	}
}

type stubAdsRepo struct {
	repositories.AdsAdminRepository
	campaigns []map[string]interface{}
}

func (s *stubAdsRepo) ListActiveCampaigns(_ context.Context) ([]map[string]interface{}, error) {
	return s.campaigns, nil
}

func TestAdsDomainService_BuildAdQueue(t *testing.T) {
	t.Setenv("BUNNY_STREAM_CDN_HOSTNAME", "vz-test.b-cdn.net")
	repo := &stubAdsRepo{
		campaigns: []map[string]interface{}{
			{
				"id":                    int64(1),
				"campaign_name":         "Mobile Pre-Roll",
				"ad_break_type":         "PRE_ROLL",
				"target_devices":        "MOBILE",
				"bunny_video_guid":      "guid-123",
				"impressions_target":    int64(1000),
				"impressions_delivered": int64(250),
			},
			{
				"id":                    int64(2),
				"campaign_name":         "TV Only Mid-Roll",
				"ad_break_type":         "MID_ROLL",
				"target_devices":        "TV",
				"video_url":             "https://cdn.example.com/tv-ad.m3u8",
				"impressions_target":    int64(1000),
				"impressions_delivered": int64(10),
			},
			{
				"id":                    int64(3),
				"campaign_name":         "Capped Post-Roll",
				"ad_break_type":         "POST_ROLL",
				"target_devices":        "ALL",
				"video_url":             "https://cdn.example.com/capped.m3u8",
				"impressions_target":    int64(500),
				"impressions_delivered": int64(500),
			},
			{
				"id":                    int64(4),
				"campaign_name":         "Valid VAST Post-Roll",
				"ad_break_type":         "POST_ROLL",
				"target_devices":        "ALL",
				"vast_tag_url":          "https://vast.example.com/tag.xml",
				"impressions_target":    int64(0),
				"impressions_delivered": int64(0),
			},
		},
	}
	svc := NewAdsDomainService(repo)
	queue, firstVast, hasAds := svc.BuildAdQueue(context.Background(), 99, "ANDROID", "kn", "MOVIE")

	if !hasAds {
		t.Fatalf("expected hasAds = true")
	}
	preRoll := queue["pre_roll"].([]map[string]interface{})
	midRoll := queue["mid_roll"].([]map[string]interface{})
	postRoll := queue["post_roll"].([]map[string]interface{})

	if len(preRoll) != 1 {
		t.Fatalf("expected 1 pre_roll ad, got %d", len(preRoll))
	}
	if preRoll[0]["video_url"] != "https://vz-test.b-cdn.net/guid-123/playlist.m3u8" {
		t.Fatalf("unexpected Bunny HLS fallback url: %v", preRoll[0]["video_url"])
	}
	if len(midRoll) != 0 {
		t.Fatalf("expected TV mid_roll filtered out for ANDROID, got %d", len(midRoll))
	}
	if len(postRoll) != 1 || postRoll[0]["id"] != int64(4) {
		t.Fatalf("expected only campaign 4 in post_roll, got %#v", postRoll)
	}
	if firstVast != "https://vast.example.com/tag.xml" {
		t.Fatalf("expected firstVast = https://vast.example.com/tag.xml, got %v", firstVast)
	}
}

func TestProducerDomainService_IDORAndNilAsyncSafety(t *testing.T) {
	svc := NewProducerDomainService(&stubProducerRepo{}, nil, nil, nil)

	// Content ID 99 does not belong to producer 5 -> 403 Forbidden
	_, err := svc.GetProducerPortalContent(context.Background(), 100, 99)
	if status, _, _ := ExtractServiceError(err); status != 403 {
		t.Fatalf("expected 403 Forbidden on cross-producer content lookup, got %d (%v)", status, err)
	}

	// ResetProducerPassword with nil async dispatcher and nil email must not panic
	res, err := svc.ResetProducerPassword(context.Background(), 5, "")
	if err != nil || res["email"] != "p@studio.maxxpixels.com" {
		t.Fatalf("unexpected ResetProducerPassword result: res=%v err=%v", res, err)
	}
}

type stubRefreshAuthRepo struct {
	repositories.AuthAccountRepository
}

func (s *stubRefreshAuthRepo) GetUserSummaryByID(_ context.Context, userID int64) (map[string]interface{}, error) {
	return map[string]interface{}{"id": userID, "email": "u@maxxpixels.com", "phone": "+919876543210"}, nil
}

func (s *stubRefreshAuthRepo) GetUserRoleNames(_ context.Context, _ int64) ([]string, error) {
	return []string{"ROLE_USER"}, nil
}

func TestAuthDomainService_RefreshToken(t *testing.T) {
	tm := auth.NewTokenManager("test-secret-xyz", time.Hour, 24*time.Hour)
	refreshTok, _, err := tm.SignRefreshToken(42)
	if err != nil {
		t.Fatalf("SignRefreshToken failed: %v", err)
	}
	svc := NewAuthDomainService(&stubRefreshAuthRepo{}, tm, nil, nil, nil)
	res, err := svc.RefreshToken(context.Background(), refreshTok)
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}
	if res["accessToken"] == "" || res["refreshToken"] == "" || res["success"] != true {
		t.Fatalf("unexpected RefreshToken response: %#v", res)
	}
	// Access token must NOT be accepted as a refresh token
	accessTok, _ := tm.SignAccessToken(42, "u@maxxpixels.com", "+919876543210", []string{"ROLE_USER"})
	if _, err := svc.RefreshToken(context.Background(), accessTok); err == nil {
		t.Fatalf("expected access token to be rejected by RefreshToken")
	}
}

func TestCommerceDomainService_AuthRequiredOnLists(t *testing.T) {
	svc := NewCommerceDomainService(&stubCommerceRepo{}, nil, nil, nil, nil)
	if _, err := svc.ListPublicPayments(context.Background(), 0); err == nil {
		t.Fatalf("expected 401 when listing payments unauthenticated")
	} else if status, _, _ := ExtractServiceError(err); status != 401 {
		t.Fatalf("expected 401 for unauth ListPublicPayments, got %d", status)
	}
	if _, err := svc.ListPublicSubscriptions(context.Background(), 0); err == nil {
		t.Fatalf("expected 401 when listing subscriptions unauthenticated")
	} else if status, _, _ := ExtractServiceError(err); status != 401 {
		t.Fatalf("expected 401 for unauth ListPublicSubscriptions, got %d", status)
	}
}

func TestCommerceDomainService_CreatePaymentOrder_AuthoritativePricing(t *testing.T) {
	ctx := context.Background()
	repo := &stubCommerceRepo{
		plan: map[string]interface{}{
			"id":       int64(4),
			"name":     "Trail Plan",
			"price":    float64(1),
			"currency": "INR",
		},
		coupon: map[string]interface{}{
			"isActive":      true,
			"discountType":  "PERCENTAGE",
			"discountValue": float64(100),
		},
	}
	svc := NewCommerceDomainService(repo, nil, nil, nil, nil)

	// 0. Unauthenticated request spoofing user_id in body must return 401
	if _, err := svc.CreatePaymentOrder(ctx, 0, map[string]interface{}{"user_id": 12, "planId": 4}); err == nil {
		t.Fatalf("expected 401 when uid == 0 even if body has user_id")
	} else if status, _, _ := ExtractServiceError(err); status != 401 {
		t.Fatalf("expected 401 for unauthenticated payment order, got %d (%v)", status, err)
	}

	// 1. Arbitrary amount without planId or contentId must be rejected (400)
	if _, err := svc.CreatePaymentOrder(ctx, 12, map[string]interface{}{"amount": 1}); err == nil {
		t.Fatalf("expected 400 when neither planId nor contentId is supplied")
	} else if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected 400 for arbitrary amount order, got %d (%v)", status, err)
	}

	// 2. Plan ₹1 ignores tampered client amount and uses authoritative DB price
	res, err := svc.CreatePaymentOrder(ctx, 12, map[string]interface{}{
		"planId":     4,
		"amount":     9999,
		"couponCode": "FREE100",
	})
	if err != nil {
		t.Fatalf("unexpected error for planId order: %v", err)
	}
	data, _ := res["data"].(map[string]interface{})
	if data["originalAmount"] != float64(1) {
		t.Fatalf("expected authoritative originalAmount=1 from DB plan, got %v", data["originalAmount"])
	}
	if data["discountAmount"] != float64(1) || data["finalAmount"] != float64(0) {
		t.Fatalf("expected 100%% coupon applied on DB price 1, got discount=%v final=%v", data["discountAmount"], data["finalAmount"])
	}
}

func TestCommerceDomainService_BlocksProducerOnlyAccounts(t *testing.T) {
	ctx := context.Background()
	repo := &stubCommerceRepo{
		producerOnly: true,
		plan: map[string]interface{}{
			"id":       int64(4),
			"name":     "Trail Plan",
			"price":    float64(1),
			"currency": "INR",
		},
		coupon: map[string]interface{}{
			"isActive":      true,
			"discountType":  "PERCENTAGE",
			"discountValue": float64(100),
		},
	}
	svc := NewCommerceDomainService(repo, nil, nil, nil, nil)

	if _, err := svc.CreatePaymentOrder(ctx, 220, map[string]interface{}{"planId": 4}); err == nil {
		t.Fatalf("expected 403 for producer-only CreatePaymentOrder")
	} else if status, _, _ := ExtractServiceError(err); status != 403 {
		t.Fatalf("expected 403 for producer-only CreatePaymentOrder, got %d (%v)", status, err)
	}

	if _, err := svc.PurchaseTVOD(ctx, 220, map[string]interface{}{"contentId": 10}); err == nil {
		t.Fatalf("expected 403 for producer-only PurchaseTVOD")
	} else if status, _, _ := ExtractServiceError(err); status != 403 {
		t.Fatalf("expected 403 for producer-only PurchaseTVOD, got %d (%v)", status, err)
	}

	if _, err := svc.VerifyPayment(ctx, 220, map[string]interface{}{"orderId": "ord_1"}); err == nil {
		t.Fatalf("expected 403 for producer-only VerifyPayment")
	} else if status, _, _ := ExtractServiceError(err); status != 403 {
		t.Fatalf("expected 403 for producer-only VerifyPayment, got %d (%v)", status, err)
	}

	// Regular user or dual PRODUCER+USER account (producerOnly=false) can create an order
	repo.producerOnly = false
	if _, err := svc.CreatePaymentOrder(ctx, 221, map[string]interface{}{"planId": 4, "couponCode": "FREE100"}); err != nil {
		t.Fatalf("expected regular/dual user order to succeed, got %v", err)
	}
}

func TestCommerceDomainService_ListPublicPlans_HidesUsedSingleUseAndStripsJunkDesc(t *testing.T) {
	ctx := context.Background()
	repo := &stubCommerceRepo{
		activePlans: []map[string]interface{}{
			{
				"id":            int64(2),
				"name":          "Monthly",
				"price":         float64(59),
				"singleUseOnly": false,
				"description":   "Full HD 1080p • Ad-free",
			},
			{
				"id":            int64(4),
				"name":          "1-Day VIP Trial Pass",
				"price":         float64(1),
				"singleUseOnly": true,
				"description":   "Updated from admin portal: 30 days unlimited access",
			},
		},
		usedSingleUsePlans: map[string]bool{
			"99:4": true,
		},
	}
	svc := NewCommerceDomainService(repo, nil, nil, nil, nil)

	// Guest / unused user (uid=50) sees both plans, with stale description stripped to "".
	resGuest, err := svc.ListPublicSubscriptionPlans(ctx, 50)
	if err != nil {
		t.Fatalf("ListPublicSubscriptionPlans(50) failed: %v", err)
	}
	plansGuest, _ := resGuest["plans"].([]map[string]interface{})
	if len(plansGuest) != 2 {
		t.Fatalf("expected 2 plans for unused user, got %d", len(plansGuest))
	}
	if plansGuest[1]["description"] != "" {
		t.Fatalf("expected stale admin description cleared, got %q", plansGuest[1]["description"])
	}

	// User 99 who already used single-use plan 4 only sees plan 2.
	resUsed, err := svc.ListPublicSubscriptionPlans(ctx, 99)
	if err != nil {
		t.Fatalf("ListPublicSubscriptionPlans(99) failed: %v", err)
	}
	plansUsed, _ := resUsed["plans"].([]map[string]interface{})
	if len(plansUsed) != 1 || plansUsed[0]["id"] != int64(2) {
		t.Fatalf("expected single-use plan 4 hidden for user 99, got %+v", plansUsed)
	}
}
