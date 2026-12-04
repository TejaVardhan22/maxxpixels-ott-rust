package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDeviceAccessUsesOriginalAuthenticationTime(t *testing.T) {
	tm := NewTokenManager("device-test-only", time.Hour, time.Hour)
	authenticatedAt := time.Now().Add(-time.Minute)
	raw, err := tm.SignDeviceAccessTokenAt(42, "", "", nil, "registered-device", time.Hour, authenticatedAt)
	if err != nil {
		t.Fatal(err)
	}
	check := func(_ context.Context, id int64, device string, issued time.Time) error {
		if id != 42 || device != "registered-device" || !issued.Equal(authenticatedAt) {
			t.Fatalf("unexpected credential binding: %d %s %s", id, device, issued)
		}
		return errors.New("device revoked")
	}
	handler := tm.CheckDeviceAccess(check)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/playback/authorize/3", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("revoked device returned %d", res.Code)
	}
}

type testAccessRevocations map[string]time.Duration

func (r testAccessRevocations) RevokeAccessCredential(_ context.Context, id string, ttl time.Duration) error {
	r[id] = ttl
	return nil
}

func (r testAccessRevocations) AccessCredentialRevoked(_ context.Context, id string) (bool, error) {
	return r[id] > 0, nil
}

func TestRevokedAccessTokenIsRejected(t *testing.T) {
	tm := NewTokenManager("test-only-revocation-key", time.Hour, time.Hour)
	store := testAccessRevocations{}
	tm.SetAccessRevocations(store)
	raw, err := tm.SignDeviceAccessToken(42, "", "", nil, "test-device", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	r.Header.Set("Authorization", "Bearer "+raw)
	claims, err := tm.RequestAccessClaims(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := tm.RevokeAccessToken(r.Context(), claims); err != nil || store[claims.ID] <= 0 || store[claims.ID] > time.Hour {
		t.Fatalf("revocation expiry was not saved: %v", err)
	}
	checkDevice := func(context.Context, int64, string, time.Time) error { return nil }
	guard := tm.CheckDeviceAccess(checkDevice)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("revoked access token reached the handler")
	}))
	w := httptest.NewRecorder()
	guard.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token returned %d", w.Code)
	}
}
