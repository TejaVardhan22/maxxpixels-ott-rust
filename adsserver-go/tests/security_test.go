package tests

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"adsserver-go/internal/auth"
	"adsserver-go/internal/middleware"
	"adsserver-go/pkg/crypto"
	"adsserver-go/pkg/response"
)

// TestJWTBypassCheck ensures API endpoints reject requests with missing or invalid tokens.
func TestJWTBypassCheck(t *testing.T) {
	secret := "test-jwt-secret"
	mw := middleware.AuthMiddleware(secret)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, "OK")
	}))

	// Case 1: Missing header
	req := httptest.NewRequest("GET", "/v1/campaigns", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 Unauthorized for missing token, got %d", w.Code)
	}

	// Case 2: Invalid signature
	req = httptest.NewRequest("GET", "/v1/campaigns", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.signature")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 Unauthorized for tampered token, got %d", w.Code)
	}
}

// TestRBACAccessControl ensures role permissions are properly enforced.
func TestRBACAccessControl(t *testing.T) {
	jwtSecret := "test-jwt-secret"
	
	// Create token for VIEWER role
	viewerToken, _ := auth.GenerateToken("user-1", "tenant-1", auth.RoleViewer, jwtSecret, 1*time.Hour)

	mwAuth := middleware.AuthMiddleware(jwtSecret)
	mwRole := middleware.RequireRoles(auth.RoleSuperAdmin) // Super Admin required

	handler := mwAuth(mwRole(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, "OK")
	})))

	req := httptest.NewRequest("POST", "/v1/tenants", nil)
	req.Header.Set("Authorization", "Bearer "+viewerToken)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected 403 Forbidden for insufficient role, got %d", w.Code)
	}
}

// TestHMACS2SVerification ensures altered payloads are rejected.
func TestHMACS2SVerification(t *testing.T) {
	secret := []byte("s2s-shared-secret")
	mw := middleware.HMACVerificationMiddleware(secret)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, "OK")
	}))

	body := `{"event_name":"PURCHASE","value":99.00}`
	
	// Calculate correct HMAC
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(body))
	correctSig := hex.EncodeToString(mac.Sum(nil))

	// Test Case 1: Untampered Body
	req := httptest.NewRequest("POST", "/v1/conversion-events", strings.NewReader(body))
	req.Header.Set("X-Signature", correctSig)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for valid HMAC, got %d", w.Code)
	}

	// Test Case 2: Tampered Body
	tamperedBody := `{"event_name":"PURCHASE","value":999.00}` // Altered amount
	req = httptest.NewRequest("POST", "/v1/conversion-events", strings.NewReader(tamperedBody))
	req.Header.Set("X-Signature", correctSig) // Using signature from untampered body
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 Unauthorized for tampered HMAC body, got %d", w.Code)
	}
}

// TestOpenRedirectPrevention confirms clicks redirect only to the validated target.
func TestOpenRedirectPrevention(t *testing.T) {
	secret := "production-secret-token-key-32bytes"
	key := crypto.DeriveKey(secret)

	orig := &crypto.TrackingToken{
		TenantID:       "tenant-1",
		CampaignID:     "cam-1",
		DestinationURL: "https://trusted-advertiser.com/landing",
		ExpiresAt:      time.Now().Add(1 * time.Hour).Unix(),
	}

	tokenStr, _ := crypto.EncryptAndSignToken(orig, key)

	// Ensure token decryption fails if key is incorrect
	_, err := crypto.DecryptAndVerifyToken(tokenStr, crypto.DeriveKey("wrong-key-secret"))
	if err == nil {
		t.Error("Cryptographic check allowed decryption with invalid secret key")
	}

	// Verify target destination matches original
	decrypted, _ := crypto.DecryptAndVerifyToken(tokenStr, key)
	if decrypted.DestinationURL != orig.DestinationURL {
		t.Errorf("Decrypted target url mismatch: %s != %s", decrypted.DestinationURL, orig.DestinationURL)
	}
}

// TestRateLimiterDegradation checks fallback capability under Redis failures.
func TestRateLimiterDegradation(t *testing.T) {
	// Passing a nil redis client should degrade gracefully and allow the request through
	mw := middleware.RateLimiterMiddleware(nil, 5, 60)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, "DEGRADED_OK")
	}))

	req := httptest.NewRequest("GET", "/v1/ad/request", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Rate limiter failed to degrade gracefully when Redis is unavailable. Got code: %d", w.Code)
	}
}
