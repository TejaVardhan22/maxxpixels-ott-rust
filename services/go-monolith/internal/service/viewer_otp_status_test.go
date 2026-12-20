package service

import (
	"context"
	"testing"
	"time"
)

type viewerOTPStatusStore struct{ outcome string }

func (s viewerOTPStatusStore) StoreLoginOTP(context.Context, string, string, time.Duration) error {
	return nil
}
func (s viewerOTPStatusStore) ConsumeLoginOTP(context.Context, string, string) (string, error) {
	return s.outcome, nil
}

func TestViewerOTPStatus(t *testing.T) {
	for _, tc := range []struct {
		outcome, code string
		status        int
	}{
		{"expired", "OTP_EXPIRED", 400},
		{"locked", "OTP_ATTEMPTS_EXCEEDED", 400},
		{"invalid", "", 400},
		{"unexpected", "", 503},
	} {
		t.Run(tc.outcome, func(t *testing.T) {
			svc := &AuthDomainService{otpStore: viewerOTPStatusStore{outcome: tc.outcome}}
			_, err := svc.VerifyOTP(context.Background(), map[string]interface{}{"phone": "+919876543210", "otp": "123456", "browserSession": true})
			status, _, payload := ExtractServiceError(err)
			if status != tc.status || (tc.code != "" && payload["code"] != tc.code) {
				t.Fatalf("unexpected status=%d payload=%v", status, payload)
			}
		})
	}
}
