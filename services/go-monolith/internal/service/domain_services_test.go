package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"gorm.io/gorm"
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
	subscriptionErr    error
	err                error
}

func (s *stubCommerceRepo) EnsureWebhookEventsTable() {}

func (s *stubCommerceRepo) HasActiveSubscription(_ context.Context, _ int64) (bool, map[string]interface{}) {
	return false, nil
}

func (s *stubCommerceRepo) LookupActiveSubscription(context.Context, int64) (map[string]interface{}, error) {
	return nil, s.subscriptionErr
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
	svc := NewCommerceDomainService(repo, nil, nil, nil)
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

func (s *stubAuthRepo) EnsureDevicesSchema() {}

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
	svc := NewProducerDomainService(&stubProducerRepo{conflict: true}, nil, nil, "", nil)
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
	svc := NewProducerDomainService(&stubProducerRepo{}, nil, nil, "", nil)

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
	roles     []string
	userErr   error
	deviceErr error
}

func (s *stubRefreshAuthRepo) EnsureDevicesSchema() {}

func (s *stubRefreshAuthRepo) GetUserSummaryByID(_ context.Context, userID int64) (map[string]interface{}, error) {
	if s.userErr != nil {
		return nil, s.userErr
	}
	return map[string]interface{}{"id": userID, "email": "u@maxxpixels.com", "phone": "+919876543210"}, nil
}

func (s *stubRefreshAuthRepo) GetUserRoleNames(_ context.Context, _ int64) ([]string, error) {
	if s.roles != nil {
		return s.roles, nil
	}
	return []string{"ROLE_USER"}, nil
}

func (s *stubRefreshAuthRepo) DeviceAllowsCredential(context.Context, int64, string, time.Time) (bool, error) {
	return s.deviceErr == nil, s.deviceErr
}

type testRefreshSessions map[string]string

func (s testRefreshSessions) CreateRefreshSession(_ context.Context, _ int64, sid, hash string, _ time.Time) error {
	s[sid] = hash
	return nil
}

func (s testRefreshSessions) RotateRefreshSession(_ context.Context, _ int64, sid, previous, next string) (bool, error) {
	if s[sid] != previous {
		delete(s, sid)
		return false, nil
	}
	s[sid] = next
	return true, nil
}

func (s testRefreshSessions) RevokeRefreshSession(_ context.Context, _ int64, sid string) error {
	delete(s, sid)
	return nil
}

func TestRefreshDoesNotRevokeSessionOnLookupFailure(t *testing.T) {
	ctx := context.Background()
	tm := auth.NewTokenManager("test-secret-xyz", time.Hour, 24*time.Hour)
	tm.SetRefreshSessions(testRefreshSessions{})
	token, err := tm.IssueDeviceRefreshToken(ctx, 42, "test-device", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	repo := &stubRefreshAuthRepo{userErr: errors.New("user lookup unavailable")}
	svc := NewAuthDomainService(repo, tm, nil, nil, nil)
	if _, err := svc.RefreshToken(ctx, token); !errors.Is(err, repo.userErr) {
		t.Fatalf("expected temporary account lookup error, got %v", err)
	}
	repo.userErr = nil
	repo.deviceErr = errors.New("device lookup unavailable")
	if _, err := svc.RefreshToken(ctx, token); !errors.Is(err, repo.deviceErr) {
		t.Fatalf("expected temporary device lookup error, got %v", err)
	}
	repo.deviceErr = nil
	if _, err := svc.RefreshToken(ctx, token); err != nil {
		t.Fatalf("token was unusable after temporary failures: %v", err)
	}
}

func TestAuthDomainService_RefreshToken(t *testing.T) {
	tm := auth.NewTokenManager("test-secret-xyz", time.Hour, 24*time.Hour)
	tm.SetRefreshSessions(testRefreshSessions{})
	refreshTok, err := tm.IssueRefreshToken(context.Background(), 42, 0)
	if err != nil {
		t.Fatalf("IssueRefreshToken failed: %v", err)
	}
	svc := NewAuthDomainService(&stubRefreshAuthRepo{}, tm, nil, nil, nil)
	res, err := svc.RefreshToken(context.Background(), refreshTok)
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}
	if res["accessToken"] == "" || res["refreshToken"] == "" || res["success"] != true {
		t.Fatalf("unexpected RefreshToken response: %#v", res)
	}
	data, _ := res["data"].(map[string]interface{})
	user, _ := data["user"].(map[string]interface{})
	if user["id"] != int64(42) || data["accessToken"] != res["accessToken"] || data["refreshToken"] != res["refreshToken"] {
		t.Fatal("unwrapped refresh response must include the account and both tokens")
	}
	if _, err := svc.RefreshToken(context.Background(), refreshTok); err == nil {
		t.Fatal("expected a rotated refresh token to be rejected")
	}
	if _, err := svc.RefreshToken(context.Background(), res["refreshToken"].(string)); err == nil {
		t.Fatal("expected token reuse to revoke the session")
	}
	logoutToken, err := tm.IssueRefreshToken(context.Background(), 42, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), logoutToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RefreshToken(context.Background(), logoutToken); err == nil {
		t.Fatal("expected logout to revoke the session")
	}
	// Access token must NOT be accepted as a refresh token
	accessTok, _ := tm.SignAccessToken(42, "u@maxxpixels.com", "+919876543210", []string{"ROLE_USER"})
	if _, err := svc.RefreshToken(context.Background(), accessTok); err == nil {
		t.Fatalf("expected access token to be rejected by RefreshToken")
	}
}

func TestProducerRefreshRemainsScopedAfterAdminRoleGrant(t *testing.T) {
	ctx := context.Background()
	tm := auth.NewTokenManager("test-only-producer-session-secret", time.Hour, 24*time.Hour)
	tm.SetRefreshSessions(testRefreshSessions{})
	repo := &stubRefreshAuthRepo{roles: []string{"ROLE_PRODUCER", "ROLE_ADMIN"}}
	svc := NewAuthDomainService(repo, tm, nil, nil, nil)
	refresh, err := tm.IssueDeviceRefreshToken(ctx, 42, "producer-device", time.Hour, auth.PortalProducerTOTP)
	if err != nil {
		t.Fatal(err)
	}
	result, err := svc.RefreshPortalToken(ctx, refresh)
	if err != nil {
		t.Fatal(err)
	}
	access, err := tm.Parse(result["accessToken"].(string))
	if err != nil || access.LoginMethod != auth.PortalProducerTOTP || len(access.Roles) != 1 || access.Roles[0] != "ROLE_PRODUCER" {
		t.Fatalf("refresh failed to preserve Producer scope: %v", err)
	}
	if _, err := svc.RefreshToken(ctx, result["refreshToken"].(string)); err == nil {
		t.Fatal("the viewer refresh endpoint accepted a Producer session")
	}
	legacy, err := tm.IssueDeviceRefreshToken(ctx, 42, "producer-device", time.Hour, auth.PortalTOTP)
	if err != nil {
		t.Fatal(err)
	}
	result, err = svc.RefreshPortalToken(ctx, legacy)
	if err != nil {
		t.Fatal(err)
	}
	access, err = tm.Parse(result["accessToken"].(string))
	if err != nil || access.IsAdmin() {
		t.Fatalf("legacy portal refresh acquired Admin access: %v", err)
	}
}

func TestProducerPasswordRefreshFollowsMFAPolicy(t *testing.T) {
	ctx := context.Background()
	tm := auth.NewTokenManager("test-only-producer-session-secret", time.Hour, 24*time.Hour)
	tm.SetRefreshSessions(testRefreshSessions{})
	repo := &stubRefreshAuthRepo{roles: []string{"ROLE_PRODUCER", "ROLE_USER"}}
	svc := NewAuthDomainService(repo, tm, nil, nil, nil)
	policy := SecurityPolicy{EnforceMFAProducer: true}
	override := false
	svc.SetPortalPolicy(func(_ context.Context, userID int64) SecurityPolicy {
		if userID == 42 {
			policy.producerMFAOverride = &override
		}
		return policy
	})
	refresh, err := tm.IssueDeviceRefreshToken(ctx, 42, "producer-device", time.Hour, auth.PortalProducerPassword)
	if err != nil {
		t.Fatal(err)
	}
	result, err := svc.RefreshPortalToken(ctx, refresh)
	if err != nil {
		t.Fatal(err)
	}
	access, err := tm.Parse(result["accessToken"].(string))
	if err != nil || access.LoginMethod != auth.PortalProducerPassword || len(access.Roles) != 1 || access.Roles[0] != "ROLE_PRODUCER" {
		t.Fatalf("password refresh failed to preserve Producer scope: %v", err)
	}
	if policy.AllowsProducerPassword([]string{"ROLE_PRODUCER", "ROLE_CONTENT_MANAGER"}) {
		t.Fatal("the Producer toggle would exempt a staff account from MFA")
	}
	rotated := result["refreshToken"].(string)
	override = true
	if _, err := svc.RefreshPortalToken(ctx, rotated); err == nil {
		t.Fatal("reenabling MFA allowed a password-only session to refresh")
	}
	override = false
	if _, err := svc.RefreshPortalToken(ctx, rotated); err == nil {
		t.Fatal("a revoked password-only refresh token was accepted again")
	}
}

func TestProducerMFAOverridePrecedence(t *testing.T) {
	require, disable := true, false
	for _, tc := range []struct {
		name          string
		global        bool
		override      *bool
		roles         []string
		allowPassword bool
	}{
		{"inherit on", true, nil, []string{"ROLE_PRODUCER"}, false},
		{"inherit off", false, nil, []string{"ROLE_PRODUCER"}, true},
		{"require when default off", false, &require, []string{"ROLE_PRODUCER"}, false},
		{"disable when default on", true, &disable, []string{"ROLE_PRODUCER"}, true},
		{"staff cannot bypass", false, &disable, []string{"ROLE_PRODUCER", "ROLE_ADMIN"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := SecurityPolicy{EnforceMFAProducer: tc.global, producerMFAOverride: tc.override}
			if got := policy.AllowsProducerPassword(tc.roles); got != tc.allowPassword {
				t.Fatalf("allows Producer password-only login = %t, want %t", got, tc.allowPassword)
			}
		})
	}
}

func TestCommerceDomainService_AuthRequiredOnLists(t *testing.T) {
	svc := NewCommerceDomainService(&stubCommerceRepo{}, nil, nil, nil)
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
	svc := NewCommerceDomainService(repo, nil, nil, nil)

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
	svc := NewCommerceDomainService(repo, nil, nil, nil)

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
	svc := NewCommerceDomainService(repo, nil, nil, nil)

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

type stubDeviceAuthRepo struct {
	repositories.AuthAccountRepository
	gotUserID     int64
	gotInput      repositories.DeviceUpsertInput
	existingDevs  map[string]bool
	activeCount   int64
	maxDevices    int
	isAdminOrProd bool
	userDevices   []map[string]interface{}
}

func (s *stubDeviceAuthRepo) EnsureDevicesSchema() {}

func (s *stubDeviceAuthRepo) WithUserDeviceLock(_ context.Context, _ int64, run func(repositories.AuthAccountRepository) error) error {
	return run(s)
}

func (s *stubDeviceAuthRepo) GetUserDeviceByDeviceID(_ context.Context, _ int64, deviceID string) (bool, bool, error) {
	if s.existingDevs == nil {
		return false, false, nil
	}
	active, exists := s.existingDevs[deviceID]
	return exists, active, nil
}

func (s *stubDeviceAuthRepo) CountActiveUserDevices(_ context.Context, _ int64) (int64, error) {
	return s.activeCount, nil
}

func (s *stubDeviceAuthRepo) IsAdminOrProducerUser(_ context.Context, _ int64) bool {
	return s.isAdminOrProd
}

func (s *stubDeviceAuthRepo) GetUserActivePlanLimits(_ context.Context, _ int64) repositories.DevicePlanLimits {
	maxDev := s.maxDevices
	if maxDev <= 0 {
		maxDev = 2
	}
	return repositories.DevicePlanLimits{Name: "VIP", MaxDevices: maxDev, MaxConcurrentStreams: 1, MaxProfiles: 2}
}

func (s *stubDeviceAuthRepo) ListUserDevices(_ context.Context, _ int64) ([]map[string]interface{}, error) {
	return s.userDevices, nil
}

func (s *stubDeviceAuthRepo) UpsertUserDevice(_ context.Context, userID int64, input repositories.DeviceUpsertInput, _ time.Time) error {
	s.gotUserID = userID
	s.gotInput = input
	return nil
}

func TestAuthDeviceRegistrationMetadata(t *testing.T) {
	ctx := context.Background()
	repo := &stubDeviceAuthRepo{maxDevices: 5}
	svc := NewAuthDomainService(repo, nil, nil, nil, nil)

	res, err := svc.RegisterDevice(ctx, 77, "ANDROID", map[string]interface{}{
		"deviceId":    "mob-android-123",
		"deviceName":  "Samsung SM-S918B",
		"deviceBrand": "Samsung",
		"deviceModel": "SM-S918B",
		"deviceType":  "android",
		"platform":    "android",
		"osName":      "Android",
		"osVersion":   "14",
		"appVersion":  "1.2.1",
		"appBuild":    "59",
		"appSource":   "mobile_android",
		"userAgent":   "Dalvik/2.1.0",
		"ipAddress":   "1.2.3.4",
		"isTablet":    false,
		"isEmulator":  true,
		"fcmToken":    "fcm-tok-abc",
	})
	if err != nil {
		t.Fatalf("RegisterDevice failed: %v", err)
	}
	if repo.gotUserID != 77 || repo.gotInput.DeviceID != "mob-android-123" ||
		repo.gotInput.DeviceBrand != "Samsung" || repo.gotInput.DeviceModel != "SM-S918B" ||
		repo.gotInput.DeviceType != "ANDROID" || repo.gotInput.Platform != "ANDROID" ||
		repo.gotInput.OSName != "Android" || repo.gotInput.OSVersion != "14" ||
		repo.gotInput.AppVersion != "1.2.1" || repo.gotInput.AppBuild != "59" ||
		repo.gotInput.AppSource != "MOBILE_ANDROID" || repo.gotInput.UserAgent != "Dalvik/2.1.0" ||
		repo.gotInput.IPAddress != "1.2.3.4" || repo.gotInput.FCMToken != "fcm-tok-abc" ||
		repo.gotInput.IsTablet == nil || *repo.gotInput.IsTablet != false ||
		repo.gotInput.IsEmulator == nil || *repo.gotInput.IsEmulator != true {
		t.Fatalf("RegisterDevice did not preserve metadata: %+v", repo.gotInput)
	}
	if res["success"] != true {
		t.Fatalf("expected success=true, got %+v", res)
	}

	_, err = svc.SaveDeviceToken(ctx, 88, "WEB", map[string]interface{}{
		"device_id":       "web-uuid-456",
		"device_name":     "Chrome on macOS",
		"device_model":    "Chrome (macOS)",
		"device_type":     float64(3),
		"platform":        "web",
		"browser_name":    "Chrome",
		"browser_version": "131.0",
		"os_name":         "macOS",
		"os_version":      "15.1",
		"app_version":     "web-0.1.0",
		"app_source":      "web",
		"device_token":    "web-push-tok",
	})
	if err != nil {
		t.Fatalf("SaveDeviceToken failed: %v", err)
	}
	if repo.gotUserID != 88 || repo.gotInput.DeviceID != "web-uuid-456" ||
		repo.gotInput.DeviceType != "WEB" || repo.gotInput.Platform != "WEB" ||
		repo.gotInput.BrowserName != "Chrome" || repo.gotInput.BrowserVersion != "131.0" ||
		repo.gotInput.OSName != "macOS" || repo.gotInput.OSVersion != "15.1" ||
		repo.gotInput.AppVersion != "web-0.1.0" || repo.gotInput.AppSource != "WEB" ||
		repo.gotInput.FCMToken != "web-push-tok" {
		t.Fatalf("SaveDeviceToken did not map metadata/numeric device_type: %+v", repo.gotInput)
	}
}

func TestAuthDeviceLimitEnforcement(t *testing.T) {
	ctx := context.Background()
	repo := &stubDeviceAuthRepo{
		existingDevs: map[string]bool{"dev-1": true, "dev-2": true},
		activeCount:  2,
		maxDevices:   2,
		userDevices: []map[string]interface{}{
			{"id": int64(1), "deviceId": "dev-1", "deviceName": "Chrome on macOS", "isActive": true},
			{"id": int64(2), "deviceId": "dev-2", "deviceName": "Samsung S24", "isActive": true},
		},
	}
	svc := NewAuthDomainService(repo, nil, nil, nil, nil)

	// Re-registering existing active device succeeds
	if _, err := svc.RegisterDevice(ctx, 50, "WEB", map[string]interface{}{"deviceId": "dev-1"}); err != nil {
		t.Fatalf("expected existing active device to succeed, got %v", err)
	}

	// Registering 3rd new device fails with 403 DEVICE_LIMIT_REACHED
	_, err := svc.RegisterDevice(ctx, 50, "ANDROID", map[string]interface{}{"deviceId": "dev-3"})
	if status, _, payload := ExtractServiceError(err); status != 403 || payload["code"] != "DEVICE_LIMIT_REACHED" {
		t.Fatalf("expected 403 DEVICE_LIMIT_REACHED, got status=%d payload=%#v err=%v", status, payload, err)
	}

	// Admin/Producer bypasses limit
	repo.isAdminOrProd = true
	if _, err := svc.RegisterDevice(ctx, 50, "WEB", map[string]interface{}{"deviceId": "dev-3"}); err != nil {
		t.Fatalf("expected admin/producer bypass, got %v", err)
	}
}

type stubPlaybackRepo struct {
	repositories.PlaybackAdminRepository
	contentErr      error
	subscriptionErr error
	noSubscription  bool
	revoked         bool
	otherActive     int64
	maxStreams      int
	deactivated     string
}

func (s *stubPlaybackRepo) GetContentForPlayback(_ context.Context, contentID int64) (map[string]interface{}, error) {
	if s.contentErr != nil {
		return nil, s.contentErr
	}
	return map[string]interface{}{
		"id":           contentID,
		"status":       "PUBLISHED",
		"monetization": "SVOD",
		"hls_url":      "https://cdn.example.com/movie.m3u8",
	}, nil
}

func TestPlayVideoDistinguishesMissingContentFromLookupFailure(t *testing.T) {
	lookupFailure := errors.New("database query failed")
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"missing title", gorm.ErrRecordNotFound, http.StatusNotFound},
		{"database failure", lookupFailure, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewPlaybackDomainService(&stubPlaybackRepo{contentErr: tc.err}, nil, nil)
			_, err := svc.PlayVideo(context.Background(), 42, 128, 0, "ANDROID", "", nil)
			status, _, _ := ExtractServiceError(err)
			if status != tc.status {
				t.Fatalf("status = %d, want %d (error %v)", status, tc.status, err)
			}
			if tc.err == lookupFailure && !errors.Is(err, lookupFailure) {
				t.Fatalf("lookup failure was lost: %v", err)
			}
		})
	}
}

type playbackSlugFallbackRepo struct {
	stubPlaybackRepo
	activeRental     bool
	checkedID        int64
	sessionContentID int64
}

func (s *playbackSlugFallbackRepo) GetContentBySlug(_ context.Context, slug string) (map[string]interface{}, error) {
	if slug != "flash-back-party" {
		return nil, gorm.ErrRecordNotFound
	}
	return map[string]interface{}{
		"id": int64(128), "status": "PUBLISHED", "monetization": "TVOD",
		"hls_url": "https://cdn.example.com/movie.m3u8",
	}, nil
}

func (s *playbackSlugFallbackRepo) HasActiveTVODPurchase(_ context.Context, _, contentID int64) (bool, error) {
	s.checkedID = contentID
	return s.activeRental, nil
}

func (s *playbackSlugFallbackRepo) ReservePlaybackSession(ctx context.Context, uid int64, deviceID string, maxStreams int, row map[string]interface{}, now time.Time) (int64, string, error) {
	s.sessionContentID = row["content_id"].(int64)
	return s.stubPlaybackRepo.ReservePlaybackSession(ctx, uid, deviceID, maxStreams, row, now)
}

func TestPlayVideoResolvesStaleAndroidIDBeforeCheckingRental(t *testing.T) {
	repo := &playbackSlugFallbackRepo{stubPlaybackRepo: stubPlaybackRepo{contentErr: gorm.ErrRecordNotFound}}
	svc := NewPlaybackDomainService(repo, nil, nil)
	ctx := context.Background()
	body := map[string]interface{}{"slug": "flash-back-party"}
	_, err := svc.PlayVideo(ctx, 42, 398, 0, "ANDROID", "", body)
	if status, _, payload := ExtractServiceError(err); status != http.StatusForbidden || payload["code"] != "TVOD_RENTAL_REQUIRED" || repo.checkedID != 128 || repo.sessionContentID != 0 {
		t.Fatalf("request without an active rental returned %v, checked %d, started %d", err, repo.checkedID, repo.sessionContentID)
	}
	repo.activeRental = true
	if _, err := svc.PlayVideo(ctx, 42, 398, 0, "ANDROID", "", body); err != nil || repo.sessionContentID != 128 {
		t.Fatalf("active rental returned %v, session title %d", err, repo.sessionContentID)
	}
}

func (s *stubPlaybackRepo) IsAdminUser(_ context.Context, _ int64) bool { return false }
func (s *stubPlaybackRepo) LookupActiveSubscription(_ context.Context, _ int64) (map[string]interface{}, error) {
	if s.subscriptionErr != nil || s.noSubscription {
		return nil, s.subscriptionErr
	}
	return map[string]interface{}{"id": 1}, nil
}

func TestSubscriptionLookupFailureDoesNotRequirePurchase(t *testing.T) {
	ctx := context.Background()
	lookupErr := errors.New("subscription database unavailable")
	playback := NewPlaybackDomainService(&stubPlaybackRepo{subscriptionErr: lookupErr}, nil, nil)
	if _, err := playback.PlayVideo(ctx, 42, 128, 0, "ANDROID", "", nil); !errors.Is(err, lookupErr) {
		t.Fatalf("expected playback lookup failure, got %v", err)
	}

	playback = NewPlaybackDomainService(&stubPlaybackRepo{noSubscription: true}, nil, nil)
	_, err := playback.PlayVideo(ctx, 42, 128, 0, "ANDROID", "", nil)
	if err == nil {
		t.Fatal("expected subscription requirement")
	}
	status, _, payload := ExtractServiceError(err)
	if status != http.StatusForbidden || payload["code"] != "SUBSCRIPTION_REQUIRED" {
		t.Fatalf("expected subscription requirement, got status %d, payload %v", status, payload)
	}

	commerce := NewCommerceDomainService(&stubCommerceRepo{subscriptionErr: lookupErr}, nil, nil, nil)
	if _, err = commerce.GetPublicSubscriptionStatus(ctx, 42); !errors.Is(err, lookupErr) {
		t.Fatalf("expected subscription status lookup failure, got %v", err)
	}
}
func (s *stubPlaybackRepo) IsUserDeviceRevoked(_ context.Context, _ int64, _ string) bool {
	return s.revoked
}
func (s *stubPlaybackRepo) GetUserActivePlanLimits(_ context.Context, _ int64) repositories.DevicePlanLimits {
	ms := s.maxStreams
	if ms <= 0 {
		ms = 1
	}
	return repositories.DevicePlanLimits{Name: "Basic", MaxDevices: 2, MaxConcurrentStreams: ms}
}
func (s *stubPlaybackRepo) ReservePlaybackSession(_ context.Context, _ int64, deviceID string, maxStreams int, row map[string]interface{}, _ time.Time) (int64, string, error) {
	if maxStreams > 0 && s.otherActive >= int64(maxStreams) {
		return s.otherActive, "", nil
	}
	s.deactivated = deviceID
	return s.otherActive, row["session_id"].(string), nil
}
func (s *stubPlaybackRepo) ResolveDefaultProfileID(_ context.Context, _ int64) int64  { return 1 }
func (s *stubPlaybackRepo) DirectIncrementViewCount(_ context.Context, _ int64) error { return nil }
func (s *stubPlaybackRepo) CreatePlaybackSession(_ context.Context, _ map[string]interface{}) error {
	return nil
}
func (s *stubPlaybackRepo) GetWatchHistoryResumePosition(_ context.Context, _, _, _ int64) int64 {
	return 0
}
func (s *stubPlaybackRepo) UpsertWatchHistory(_ context.Context, _, _, _, _, _, _ int64, _ float64, _ bool, _ time.Time) error {
	return nil
}

func TestPlaybackConcurrentStreamAndRevokedDeviceEnforcement(t *testing.T) {
	ctx := context.Background()

	// Revoked device -> 403 DEVICE_REVOKED
	repo := &stubPlaybackRepo{revoked: true, maxStreams: 1}
	svc := NewPlaybackDomainService(repo, nil, nil)
	_, err := svc.PlayVideo(ctx, 10, 5, 0, "ANDROID", "1.2.3.4", map[string]interface{}{"deviceId": "dev-revoked"})
	if status, _, payload := ExtractServiceError(err); status != 403 || payload["code"] != "DEVICE_REVOKED" {
		t.Fatalf("expected 403 DEVICE_REVOKED, got status=%d payload=%#v err=%v", status, payload, err)
	}

	// Concurrent stream limit reached on another device -> 409 CONCURRENT_STREAM_LIMIT_REACHED
	repo = &stubPlaybackRepo{revoked: false, otherActive: 1, maxStreams: 1}
	svc = NewPlaybackDomainService(repo, nil, nil)
	_, err = svc.PlayVideo(ctx, 10, 5, 0, "WEB", "1.2.3.4", map[string]interface{}{"deviceId": "dev-B"})
	if status, _, payload := ExtractServiceError(err); status != 409 || payload["code"] != "CONCURRENT_STREAM_LIMIT_REACHED" {
		t.Fatalf("expected 409 CONCURRENT_STREAM_LIMIT_REACHED, got status=%d payload=%#v err=%v", status, payload, err)
	}

	// Same device / within limit succeeds and deactivates old session on same device
	repo = &stubPlaybackRepo{revoked: false, otherActive: 0, maxStreams: 1}
	svc = NewPlaybackDomainService(repo, nil, nil)
	res, err := svc.PlayVideo(ctx, 10, 5, 0, "ANDROID", "1.2.3.4", map[string]interface{}{"deviceId": "dev-A"})
	if err != nil {
		t.Fatalf("expected PlayVideo to succeed within limit, got %v", err)
	}
	if repo.deactivated != "dev-A" || res["status"] != "ok" {
		t.Fatalf("expected dev-A previous session deactivated and ok response, deactivated=%q res=%#v", repo.deactivated, res)
	}
}

type stubProducerUpgradeAuthRepo struct {
	repositories.AuthAccountRepository
	usersByPhone map[string]map[string]interface{}
	usersByEmail map[string]map[string]interface{}
	producerOnly map[int64]bool
	rolesByUser  map[int64][]string
	grantedCalls int
}

func (s *stubProducerUpgradeAuthRepo) EnsureDevicesSchema() {}

func (s *stubProducerUpgradeAuthRepo) FindUserByPhones(_ context.Context, phones []string) (map[string]interface{}, error) {
	for _, p := range phones {
		if u, ok := s.usersByPhone[p]; ok {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (s *stubProducerUpgradeAuthRepo) FindUserByEmail(_ context.Context, email string) (map[string]interface{}, error) {
	if u, ok := s.usersByEmail[email]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (s *stubProducerUpgradeAuthRepo) IsProducerOnlyUser(_ context.Context, userID int64) bool {
	return s.producerOnly[userID]
}

func (s *stubProducerUpgradeAuthRepo) GrantUserRoleAndProfile(_ context.Context, userID int64, _, _, _ string, _ time.Time) error {
	s.grantedCalls++
	s.producerOnly[userID] = false
	s.rolesByUser[userID] = []string{"ROLE_PRODUCER", "ROLE_USER"}
	return nil
}

func (s *stubProducerUpgradeAuthRepo) GetUserRoleNames(_ context.Context, userID int64) ([]string, error) {
	if r, ok := s.rolesByUser[userID]; ok {
		return r, nil
	}
	return []string{"ROLE_USER"}, nil
}

func (s *stubProducerUpgradeAuthRepo) GetUserSummaryByID(_ context.Context, userID int64) (map[string]interface{}, error) {
	for _, u := range s.usersByPhone {
		if id, _ := u["id"].(int64); id == userID {
			return u, nil
		}
	}
	return nil, errors.New("user not found")
}

func (s *stubProducerUpgradeAuthRepo) HasActiveSubscription(_ context.Context, _ int64) (bool, map[string]interface{}) {
	return false, nil
}

type testLoginOTPs map[string]string

func (otps testLoginOTPs) StoreLoginOTP(_ context.Context, key, code string, _ time.Duration) error {
	otps[key] = code
	return nil
}

func (otps testLoginOTPs) ConsumeLoginOTP(_ context.Context, key, code string) (string, error) {
	if otps[key] == "" {
		return "expired", nil
	}
	if otps[key] != code {
		return "invalid", nil
	}
	delete(otps, key)
	return "verified", nil
}

type testSMSDelivery struct{}

func (testSMSDelivery) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"type":"success"}`))}, nil
}

func TestAuthDomainService_ProducerMustRegisterAsUserForOTP(t *testing.T) {
	ctx := context.Background()
	producerUser := map[string]interface{}{
		"id":        int64(301),
		"uuid":      "prod-301",
		"email":     "studio@maxxpixels.com",
		"phone":     "+919876543210",
		"full_name": "Demo Producer",
		"status":    "ACTIVE",
	}
	repo := &stubProducerUpgradeAuthRepo{
		usersByPhone: map[string]map[string]interface{}{"+919876543210": producerUser},
		usersByEmail: map[string]map[string]interface{}{"studio@maxxpixels.com": producerUser},
		producerOnly: map[int64]bool{301: true},
		rolesByUser:  map[int64][]string{301: {"ROLE_PRODUCER"}},
	}
	tm := auth.NewTokenManager("test-secret-0123456789abcdef0123456789abcdef", time.Hour, 24*time.Hour)
	tm.SetRefreshSessions(testRefreshSessions{})
	svc := NewAuthDomainService(repo, tm, nil, nil, nil)
	t.Setenv("MSG91_AUTH_KEY", "test")
	t.Setenv("MSG91_TEMPLATE_ID", "test")
	svc.httpClient = &http.Client{Transport: testSMSDelivery{}}
	otps := testLoginOTPs{}
	svc.otpStore = otps

	// 1. Viewer OTP login for producer-only account is blocked (403).
	_, err := svc.SendOTP(ctx, map[string]interface{}{"phone": "+919876543210", "mode": "login"}, false)
	if status, msg, _ := ExtractServiceError(err); status != 403 {
		t.Fatalf("expected 403 for producer-only SendOTP login, got %d (%v)", status, err)
	} else if sanitized := httpx.SanitizePublicError(status, msg); sanitized != msg {
		t.Fatalf("expected error message preserved by sanitizer, got %q (orig %q)", sanitized, msg)
	}

	_, err = svc.VerifyOTP(ctx, map[string]interface{}{"phone": "+919876543210", "otp": "654321", "mode": "login"})
	if status, _, _ := ExtractServiceError(err); status != 400 {
		t.Fatalf("expected missing OTP challenge to return 400, got %d (%v)", status, err)
	}
	otps["otp:+919876543210"] = "654321"
	_, err = svc.VerifyOTP(ctx, map[string]interface{}{"phone": "+919876543210", "otp": "654321", "mode": "login"})
	if status, _, _ := ExtractServiceError(err); status != 403 {
		t.Fatalf("expected 403 for producer-only VerifyOTP login, got %d (%v)", status, err)
	}

	// 2. Viewer OTP registration for producer-only account is allowed.
	sendRes, err := svc.SendOTP(ctx, map[string]interface{}{"phone": "+919876543210", "mode": "register", "isRegister": true}, false)
	if err != nil || sendRes["otpSent"] != true {
		t.Fatalf("expected SendOTP register to succeed for producer-only account, got res=%+v err=%v", sendRes, err)
	}

	// 3. Brand-new phone signup cannot claim an existing producer's email (anti-account-takeover).
	otps["otp:+919999999999"] = "654321"
	_, err = svc.VerifyOTP(ctx, map[string]interface{}{
		"phone":      "+919999999999",
		"otp":        otps["otp:+919999999999"],
		"mode":       "register",
		"isRegister": true,
		"email":      "studio@maxxpixels.com",
		"fullName":   "Imposter",
	})
	if status, msg, _ := ExtractServiceError(err); status != 409 {
		t.Fatalf("expected 409 when new phone tries existing producer email, got %d (%v)", status, err)
	} else if sanitized := httpx.SanitizePublicError(status, msg); sanitized != msg {
		t.Fatalf("expected conflict message preserved by sanitizer, got %q", sanitized)
	}

	// 4. VerifyOTP in register mode upgrades producer-only account to dual PRODUCER + USER.
	verifyRes, err := svc.VerifyOTP(ctx, map[string]interface{}{
		"phone":      "+919876543210",
		"otp":        otps["otp:+919876543210"],
		"mode":       "register",
		"isRegister": true,
		"fullName":   "Demo Producer",
	})
	if err != nil {
		t.Fatalf("expected VerifyOTP register to upgrade producer-only account, got %v", err)
	}
	if repo.grantedCalls != 1 || verifyRes["userRoleActivated"] != true {
		t.Fatalf("expected GrantUserRoleAndProfile called once and userRoleActivated=true, calls=%d res=%+v", repo.grantedCalls, verifyRes)
	}
	userObj, _ := verifyRes["user"].(map[string]interface{})
	roles, _ := userObj["roles"].([]string)
	if len(roles) != 2 || roles[0] != "ROLE_PRODUCER" || roles[1] != "ROLE_USER" {
		t.Fatalf("expected dual ROLE_PRODUCER + ROLE_USER roles, got %+v", roles)
	}
	claims, err := tm.ParseAccess(verifyRes["accessToken"].(string))
	if err != nil || len(claims.Roles) != 1 || claims.Roles[0] != "ROLE_USER" || claims.LoginMethod != "" {
		t.Fatalf("viewer OTP token has unexpected permissions: %+v, %v", claims, err)
	}

	// 5. Once upgraded (has ROLE_USER), SendOTP register rejects duplicate registration with 409.
	_, err = svc.SendOTP(ctx, map[string]interface{}{"phone": "+919876543210", "mode": "register", "isRegister": true}, false)
	if status, _, _ := ExtractServiceError(err); status != 409 {
		t.Fatalf("expected 409 once producer already has ROLE_USER, got %d (%v)", status, err)
	}

	// 6. Verify error sanitizer preserves email registration conflict message too.
	emailErr := "This email belongs to a Producer account. Enter your existing Producer password or register with mobile OTP to activate Viewer (User) access."
	if got := httpx.SanitizePublicError(400, emailErr); got != emailErr {
		t.Fatalf("expected sanitizer to preserve producer email registration message, got %q", got)
	}
}
