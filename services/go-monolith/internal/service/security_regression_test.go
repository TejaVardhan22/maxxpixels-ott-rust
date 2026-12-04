package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"golang.org/x/crypto/bcrypt"
)

type testHTTPTransport func(*http.Request) (*http.Response, error)

func (f testHTTPTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPortalCodeIsBoundToAccountAndDevice(t *testing.T) {
	const (
		challenge = "ABCDEFGHIJKLMNOPQRSTUVWXY2"
		email     = "admin@example.test"
		device    = "test-device"
		code      = "438720"
	)
	svc := NewAuthDomainService(nil, nil, nil, nil, nil)
	svc.otpStore = testLoginOTPs{portalChallengeKey(42, email, device, challenge): code}
	ctx := context.Background()
	if _, err := svc.PortalChallenge(ctx, 42, email, "", "another-device", challenge, code); err == nil {
		t.Fatal("challenge authorized a different device")
	}
	if _, err := svc.PortalChallenge(ctx, 42, email, "", device, challenge, code); err != nil {
		t.Fatalf("matching challenge rejected: %v", err)
	}
	if _, err := svc.PortalChallenge(ctx, 42, email, "", device, challenge, code); err == nil {
		t.Fatal("challenge was usable more than once")
	}
}

func TestPortalChallengeSendsOTPToRegisteredMobile(t *testing.T) {
	const userID, email, device = 42, "producer@example.test", "test-device"
	t.Setenv("MSG91_AUTH_KEY", "test-key")
	t.Setenv("MSG91_TEMPLATE_ID", "test-template")
	ctx := context.Background()
	svc := NewAuthDomainService(nil, nil, nil, nil, nil)
	otps := testLoginOTPs{}
	svc.otpStore = otps
	svc.portalAuthenticator = &portalAuthenticator{limit: allowPortalAuthenticatorAttempts(true)}
	var sentCode string
	svc.httpClient.Transport = testHTTPTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Host != "control.msg91.com" || r.URL.Path != "/api/v5/flow/" {
			t.Fatal("portal OTP did not go to the SMS provider")
		}
		var payload struct {
			Mobiles string `json:"mobiles"`
			OTP     string `json:"otp"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Mobiles != "919876543210" || len(payload.OTP) != 6 {
			t.Fatal("portal OTP was not addressed to the registered mobile")
		}
		sentCode = payload.OTP
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"type":"success"}`))}, nil
	})
	for _, invalidPhone := range []string{"", "+44 7700 900123"} {
		if challenge, err := svc.PortalChallenge(ctx, userID, email, invalidPhone, device, "", ""); err == nil || challenge != "" {
			t.Fatal("portal accepted an unavailable or unsupported mobile number")
		}
	}
	if sentCode != "" || len(otps) != 0 {
		t.Fatal("portal dispatched a code or stored a challenge without a valid mobile")
	}
	challenge, err := svc.PortalChallenge(ctx, userID, email, "+91 98765-43210", device, "", "")
	if err != nil || challenge == "" || sentCode == "" || otps[portalChallengeKey(userID, email, device, challenge)] != sentCode {
		t.Fatalf("expected the stored portal code to be sent by SMS: %v", err)
	}
}

func TestOTPCaptchaRequiresVerifiedAllowedHost(t *testing.T) {
	t.Setenv("RECAPTCHA_SECRET_KEY", "test-secret")
	t.Setenv("RECAPTCHA_ALLOWED_HOSTS", "maxxpixels.com, www.maxxpixels.com")
	t.Setenv("REQUIRE_VIEWER_OTP_CAPTCHA", "true")
	ctx := context.Background()
	svc := NewAuthDomainService(nil, nil, nil, nil, nil)
	if _, err := svc.SendOTP(ctx, map[string]interface{}{"phone": "+919876543210"}, false); err == nil {
		t.Fatal("strict mode accepted an OTP send without a challenge")
	} else if status, _, _ := ExtractServiceError(err); status != http.StatusBadRequest {
		t.Fatalf("missing challenge status = %d", status)
	}
	for _, tc := range []struct {
		name, response string
		providerStatus int
		wantStatus     int
	}{
		{"verified", `{"success":true,"hostname":"www.maxxpixels.com"}`, http.StatusOK, 0},
		{"expired", `{"success":false,"error-codes":["timeout-or-duplicate"]}`, http.StatusOK, http.StatusBadRequest},
		{"different host", `{"success":true,"hostname":"other.example"}`, http.StatusOK, http.StatusBadRequest},
		{"provider error", `{"success":true,"error-codes":["Over free quota."]}`, http.StatusOK, http.StatusBadRequest},
		{"outage", ``, http.StatusBadGateway, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc.httpClient.Transport = testHTTPTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodPost || r.URL.Host != "www.google.com" {
					t.Fatalf("unexpected verification endpoint: %s %s", r.Method, r.URL)
				}
				return &http.Response{StatusCode: tc.providerStatus, Body: io.NopCloser(strings.NewReader(tc.response))}, nil
			})
			err := svc.verifyOTPCaptcha(ctx, "test-token", true)
			if err == nil {
				if tc.wantStatus != 0 {
					t.Fatal("verification should have failed")
				}
			} else if status, _, _ := ExtractServiceError(err); status != tc.wantStatus {
				t.Fatalf("verification status = %d, want %d", status, tc.wantStatus)
			}
		})
	}
}

type parentalPINRepo struct {
	repositories.AuthAccountRepository
	passwordHash string
	pin          string
}

func (*parentalPINRepo) EnsureDevicesSchema() {}

func (r *parentalPINRepo) GetUserAuthSecrets(context.Context, int64) (string, string, error) {
	return r.passwordHash, r.pin, nil
}

func TestParentalPINRequiresConfiguredCredential(t *testing.T) {
	ctx := context.Background()
	password, err := bcrypt.GenerateFromPassword([]byte("test-account-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &parentalPINRepo{passwordHash: string(password)}
	svc := NewAuthDomainService(repo, nil, nil, nil, nil)
	verify := func(userID int64, pin string) error {
		_, err := svc.VerifyParentalPIN(ctx, userID, map[string]interface{}{"pin": pin})
		return err
	}
	if status, _, _ := ExtractServiceError(verify(1, "0000")); status != http.StatusUnauthorized {
		t.Fatalf("default PIN status = %d, want 401", status)
	}
	if err := verify(1, "test-account-password"); err != nil {
		t.Fatalf("account password rejected: %v", err)
	}

	pinHash, err := bcrypt.GenerateFromPassword([]byte("4512"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo.pin = string(pinHash)
	if err := verify(2, "4512"); err != nil {
		t.Fatalf("configured PIN rejected: %v", err)
	}
	if status, _, _ := ExtractServiceError(verify(2, repo.pin)); status != http.StatusUnauthorized {
		t.Fatalf("PIN hash status = %d, want 401", status)
	}
	for i := 0; i < 10; i++ {
		if status, _, _ := ExtractServiceError(verify(3, "wrong")); status != http.StatusUnauthorized {
			t.Fatalf("attempt %d status = %d, want 401", i+1, status)
		}
	}
	if status, _, _ := ExtractServiceError(verify(3, "4512")); status != http.StatusTooManyRequests {
		t.Fatalf("exhausted attempt budget status = %d, want 429", status)
	}
	if err := verify(4, "4512"); err != nil {
		t.Fatalf("another account was rate limited: %v", err)
	}
}

func TestRazorpayWebhookRequiresConfiguredSignature(t *testing.T) {
	svc := NewCommerceDomainService(nil, nil, nil, nil)
	ctx := context.Background()
	payload := []byte(`{"event":"payment.captured"}`)
	t.Setenv("RAZORPAY_WEBHOOK_SECRET", "")
	if _, err := svc.ProcessRazorpayWebhook(ctx, payload, ""); err == nil {
		t.Fatal("expected webhook to require configuration")
	} else if status, _, _ := ExtractServiceError(err); status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	t.Setenv("RAZORPAY_WEBHOOK_SECRET", "test-webhook-key")
	if _, err := svc.ProcessRazorpayWebhook(ctx, payload, ""); err == nil {
		t.Fatal("expected unsigned webhook to be rejected")
	} else if status, _, _ := ExtractServiceError(err); status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
}

func TestProducerOTPDispatchLimitsEachPhone(t *testing.T) {
	svc := NewProducerDomainService(nil, nil, nil, "", nil)
	ctx := context.Background()
	for _, phone := range []string{"9876543210", "+91 98765 43210", "919876543210"} {
		if _, err := svc.CollectSendOTP(ctx, phone); err != nil {
			t.Fatalf("OTP request failed: %v", err)
		}
	}
	if _, err := svc.CollectSendOTP(ctx, "9876543210"); err == nil {
		t.Fatal("OTP request exceeded the phone's budget")
	} else if status, _, _ := ExtractServiceError(err); status != http.StatusTooManyRequests {
		t.Fatalf("exhausted OTP budget status = %d, want 429", status)
	}
	if _, err := svc.CollectSendOTP(ctx, "9876543211"); err != nil {
		t.Fatalf("another phone was rate limited: %v", err)
	}
}

func TestOrderChecksCouponScopeAndMinimum(t *testing.T) {
	for _, tc := range []struct {
		name   string
		coupon map[string]interface{}
	}{
		{"plan scope", map[string]interface{}{"applicablePlanId": 2}},
		{"minimum amount", map[string]interface{}{"minOrderAmount": 500}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubCommerceRepo{plan: map[string]interface{}{"id": 1, "price": 100}, coupon: tc.coupon}
			svc := NewCommerceDomainService(repo, nil, nil, nil)
			_, err := svc.CreatePaymentOrder(context.Background(), 42, map[string]interface{}{"planId": 1, "couponCode": "OFFER"})
			if err == nil {
				t.Fatal("expected checkout to reject the ineligible coupon")
			}
			if status, _, _ := ExtractServiceError(err); status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (%v)", status, err)
			}
			if repo.createdOrder != nil {
				t.Fatal("unexpected payment order")
			}
		})
	}
}
