package service

import (
	"bytes"
	"context"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/auth"
)

type memoryPortalAuthenticator struct {
	secret  []byte
	counter int64
}

func (m *memoryPortalAuthenticator) GetPortalAuthenticator(context.Context, int64) ([]byte, error) {
	return m.secret, nil
}

func (m *memoryPortalAuthenticator) EnrollPortalAuthenticator(_ context.Context, _ int64, sealed []byte, counter int64) (bool, error) {
	if m.secret != nil {
		return false, nil
	}
	m.secret, m.counter = bytes.Clone(sealed), counter
	return true, nil
}

func (m *memoryPortalAuthenticator) ConsumePortalAuthenticatorCounter(_ context.Context, _, counter int64) (bool, error) {
	if counter <= m.counter {
		return false, nil
	}
	m.counter = counter
	return true, nil
}

type allowPortalAuthenticatorAttempts bool

func (a allowPortalAuthenticatorAttempts) AllowRate(context.Context, string, int64, time.Duration) (bool, int64, error) {
	return bool(a), 1, nil
}

func TestAuthenticatorCounterRFCVector(t *testing.T) {
	secret := []byte("12345678901234567890")
	if counter, ok := authenticatorCounter(secret, "287082", time.Unix(59, 0)); !ok || counter != 1 {
		t.Fatalf("RFC 6238 test code did not match the expected counter: %d, %v", counter, ok)
	}
	if _, ok := authenticatorCounter(secret, "287082", time.Unix(90, 0)); ok {
		t.Fatal("accepted code outside the verification window")
	}
}

func TestPortalAuthenticatorEnrollmentBindingAndReplay(t *testing.T) {
	const userID, email, phone, device, hash = 7, "studio@example.com", "", "device-one", "password-hash"
	ctx := context.Background()
	store := &memoryPortalAuthenticator{}
	challenge := PortalAuthenticatorRequest{MFAChallenge: "ABCDEFGHIJKLMNOPQRSTUVWXYZ", MFACode: "123456"}
	otps := testLoginOTPs{portalChallengeKey(userID, email, device, challenge.MFAChallenge): challenge.MFACode}
	svc := &AuthDomainService{otpStore: otps}
	svc.ConfigurePortalAuthenticator(store, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	svc.portalAuthenticator.limit = allowPortalAuthenticatorAttempts(true)
	step, err := svc.VerifyPortalAuthenticator(ctx, userID, email, phone, device, hash, auth.PortalProducerTOTP, challenge)
	if err != nil || step == nil || step.Stage != "enroll" || step.EnrollmentToken == "" {
		t.Fatalf("expected authenticator enrollment: %v", err)
	}
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(step.ManualKey)
	if err != nil {
		t.Fatal(err)
	}
	confirm := PortalAuthenticatorRequest{EnrollmentToken: step.EnrollmentToken, AuthenticatorCode: authenticatorCode(secret, time.Now().Unix()/30)}
	if _, err = svc.VerifyPortalAuthenticator(ctx, userID, email, phone, "other-device", hash, auth.PortalProducerTOTP, confirm); err == nil || store.secret != nil {
		t.Fatal("enrollment ticket worked on the wrong device")
	}
	if step, err = svc.VerifyPortalAuthenticator(ctx, userID, email, phone, device, hash, auth.PortalProducerTOTP, confirm); err != nil || step != nil {
		t.Fatalf("enrollment failed: %v", err)
	}
	if bytes.Contains(store.secret, secret) {
		t.Fatal("authenticator secret was stored in plaintext")
	}
	step, err = svc.VerifyPortalAuthenticator(ctx, userID, email, phone, device, hash, auth.PortalProducerTOTP, challenge)
	if err != nil || step == nil || step.Stage != "authenticator" || step.ManualKey != "" {
		t.Fatalf("enrolled account did not require its authenticator: %v", err)
	}
	if _, err = svc.VerifyPortalAuthenticator(ctx, userID, email, phone, device, hash, auth.PortalProducerTOTP, confirm); err == nil {
		t.Fatal("reused authenticator code was accepted")
	}
	svc.portalAuthenticator.limit = allowPortalAuthenticatorAttempts(false)
	if _, err = svc.VerifyPortalAuthenticator(ctx, userID, email, phone, device, hash, auth.PortalProducerTOTP, confirm); err == nil {
		t.Fatal("authenticator attempt was allowed after rate limit")
	}
}

func TestPortalAuthenticatorQRBeforeContactVerification(t *testing.T) {
	const userID, email, device, hash = 19, "admin@example.com", "device-one", "password-hash"
	const challenge, contactCode = "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "437210"
	ctx := context.Background()
	store := &memoryPortalAuthenticator{}
	contactKey := portalChallengeKey(userID, email, device, challenge)
	otps := testLoginOTPs{contactKey: contactCode}
	svc := &AuthDomainService{otpStore: otps}
	svc.ConfigurePortalAuthenticator(store, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{8}, 32)))
	svc.portalAuthenticator.limit = allowPortalAuthenticatorAttempts(true)

	now := time.Now()
	aad := fmt.Appendf(nil, "portal-totp:enroll:%d:%q:%q:%q:%q", userID, email, "", device, hash)
	step, err := svc.portalAuthenticator.newEnrollment(email, challenge, aad, now)
	if err != nil {
		t.Fatal(err)
	}
	if step.Stage != "contact" || step.Challenge != challenge || !strings.HasPrefix(step.AuthenticatorURI, "otpauth://totp/") {
		t.Fatal("first-time setup did not return the QR data with the contact challenge")
	}
	if store.secret != nil || otps[contactKey] != contactCode {
		t.Fatal("issuing the QR completed or consumed a pending verification")
	}
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(step.ManualKey)
	if err != nil {
		t.Fatal(err)
	}
	code := authenticatorCode(secret, now.Unix()/30)
	confirm := PortalAuthenticatorRequest{EnrollmentToken: step.EnrollmentToken, AuthenticatorCode: code}
	if _, err := svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalProducerTOTP, confirm); err == nil || store.secret != nil {
		t.Fatal("authenticator code alone enrolled the account")
	}

	confirm.MFAChallenge, confirm.MFACode = "ABCDEFGHIJKLMNOPQRSTUVWXY2", contactCode
	if _, err := svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalProducerTOTP, confirm); err == nil || store.secret != nil {
		t.Fatal("another contact challenge was accepted")
	}
	confirm.MFAChallenge = challenge
	confirm.AuthenticatorCode = "00000x"
	if _, err := svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalProducerTOTP, confirm); err == nil || otps[contactKey] != contactCode {
		t.Fatal("an incorrect authenticator code consumed the contact verification")
	}

	confirm.AuthenticatorCode = code
	if step, err := svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalProducerTOTP, confirm); err != nil || step != nil || len(store.secret) == 0 {
		t.Fatalf("enrollment with both codes failed: %v", err)
	}
	if _, ok := otps[contactKey]; ok {
		t.Fatal("the contact code was still usable after enrollment")
	}
}

func TestAdminPortalEnrollmentUsesAuthenticatorWithoutContactDelivery(t *testing.T) {
	const userID, email, device, hash = 21, "admin@example.com", "device-one", "password-hash"
	ctx := context.Background()
	store := &memoryPortalAuthenticator{}
	svc := &AuthDomainService{}
	svc.ConfigurePortalAuthenticator(store, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))
	svc.portalAuthenticator.limit = allowPortalAuthenticatorAttempts(true)

	step, err := svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalAdminTOTP, PortalAuthenticatorRequest{})
	if err != nil || step == nil || step.Stage != "enroll" || step.Challenge != "" || step.AuthenticatorURI == "" || step.EnrollmentToken == "" {
		t.Fatalf("expected Admin QR enrollment without a contact challenge: %v", err)
	}
	confirm := PortalAuthenticatorRequest{EnrollmentToken: step.EnrollmentToken}
	if _, err = svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalAdminTOTP, confirm); err == nil || store.secret != nil {
		t.Fatal("Admin enrollment accepted a missing authenticator code")
	}
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(step.ManualKey)
	if err != nil {
		t.Fatal(err)
	}
	confirm.AuthenticatorCode = authenticatorCode(secret, time.Now().Unix()/30)
	if _, err = svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalProducerTOTP, confirm); err == nil || store.secret != nil {
		t.Fatal("Producer portal accepted an Admin enrollment token")
	}
	if step, err = svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalAdminTOTP, confirm); err != nil || step != nil || len(store.secret) == 0 {
		t.Fatalf("Admin enrollment failed with the authenticator code: %v", err)
	}
	step, err = svc.VerifyPortalAuthenticator(ctx, userID, email, "", device, hash, auth.PortalAdminTOTP, PortalAuthenticatorRequest{})
	if err != nil || step == nil || step.Stage != "authenticator" || step.AuthenticatorURI != "" {
		t.Fatalf("returning Admin did not receive the authenticator prompt: %v", err)
	}
}
