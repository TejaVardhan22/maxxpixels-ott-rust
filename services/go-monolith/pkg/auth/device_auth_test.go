package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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
		return ErrDeviceRevoked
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

func TestTemporaryCredentialCheckFailureReturnsUnavailable(t *testing.T) {
	tm := NewTokenManager("device-test-only", time.Hour, time.Hour)
	raw, err := tm.SignDeviceAccessToken(42, "", "", nil, "registered-device", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	for _, accountFails := range []bool{true, false} {
		handler := tm.CheckDeviceAccess(
			func(context.Context, int64, string, time.Time) error { return errors.New("database unavailable") },
			func(context.Context, int64, time.Time) error {
				if accountFails {
					return errors.New("database unavailable")
				}
				return nil
			},
		)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("failed credential check reached protected handler")
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/profile", nil)
		req.Header.Set("Authorization", "Bearer "+raw)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Fatalf("accountFails=%t: status = %d, want 503", accountFails, res.Code)
		}
	}
}

func TestAccountLogoutRevokesLegacyAndDeviceAccess(t *testing.T) {
	const secret = "account-logout-test-only"
	tm := NewTokenManager(secret, time.Hour, time.Hour)
	logoutAt := time.Now().Add(-time.Minute)
	oldSignIn := logoutAt.Add(-time.Minute)
	legacyToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "42", IssuedAt: jwt.NewNumericDate(oldSignIn), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	checkDevice := func(context.Context, int64, string, time.Time) error { return nil }
	checkAccount := func(_ context.Context, id int64, authenticatedAt time.Time) error {
		if id == 42 && !authenticatedAt.After(logoutAt) {
			return ErrSessionRevoked
		}
		return nil
	}
	handler := tm.CheckDeviceAccess(checkDevice, checkAccount)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		name          string
		userID        int64
		authenticated time.Time
		deviceID      string
		legacy        bool
		want          int
	}{
		{"legacy token", 42, oldSignIn, "", true, http.StatusUnauthorized},
		{"old device token", 42, oldSignIn, "old-device", false, http.StatusUnauthorized},
		{"fresh sign-in", 42, time.Now(), "old-device", false, http.StatusNoContent},
		{"unrelated account", 15, oldSignIn, "other-device", false, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := legacyToken
			if !tc.legacy {
				var err error
				token, err = tm.SignDeviceAccessTokenAt(tc.userID, "", "", nil, tc.deviceID, time.Hour, tc.authenticated)
				if err != nil {
					t.Fatal(err)
				}
			}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", res.Code, tc.want, res.Body)
			}
		})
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
