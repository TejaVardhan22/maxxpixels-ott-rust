package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAdminRouteAccess(t *testing.T) {
	const secret = "test-only-admin-secret"
	handler := AdminAuthMiddleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		path, role, tokenType string
		status                int
	}{
		{"/api/v1/auth/login", "", "", http.StatusOK},
		{"/api/v1/cms/sections", "", "", http.StatusOK},
		{"/api/v1/intro-video/active", "", "", http.StatusOK},
		{"/api/v1/intro-video/create", "", "", http.StatusUnauthorized},
		{"/api/intro-video/activate", "ROLE_SUPPORT", "access", http.StatusForbidden},
		{"/portal-banners", "", "", http.StatusOK},
		{"/portal-banners/create", "", "", http.StatusUnauthorized},
		{"/api/v1/portal-banners/toggle", "ROLE_CONTENT_MANAGER", "access", http.StatusOK},
		{"/api/v1/admin/cms/sections", "ROLE_CONTENT_MANAGER", "access", http.StatusOK},
		{"/api/v1/admin/session", "ROLE_CONTENT_MANAGER", "access", http.StatusOK},
		{"/api/v1/admin/session", "ROLE_PRODUCER", "access", http.StatusForbidden},
		{"/api/v1/admin/producers/mfa-policy", "ROLE_ADMIN", "access", http.StatusOK},
		{"/api/v1/admin/producers/mfa-policy", "ROLE_PRODUCER", "access", http.StatusForbidden},
		{"/api/v1/admin/producers/mfa-policy", "ROLE_SUPPORT", "access", http.StatusForbidden},
		{"/api/v1/admin/producers/accounts/42/mfa-policy", "ROLE_ADMIN", "access", http.StatusOK},
		{"/api/v1/admin/producers/accounts/42/mfa-policy", "ROLE_PRODUCER", "access", http.StatusForbidden},
		{"/api/admin/cms/sections", "ROLE_PRODUCER", "access", http.StatusForbidden},
		{"/admin/users", "ROLE_PRODUCER", "access", http.StatusForbidden},
		{"/api/v1/producer/analytics/dashboard", "ROLE_PRODUCER", "access", http.StatusOK},
		{"/api/v1/admin/outbox/retry", "ROLE_OPS", "access", http.StatusOK},
		{"/api/v1/producer/v2/kyc", "ROLE_SUPPORT", "access", http.StatusForbidden},
		{"/api/producer/v2/toggle", "ROLE_MODERATOR", "access", http.StatusForbidden},
		{"/producer/v2/create", "ROLE_ADMIN", "access", http.StatusOK},
		{"/api/v1/admin/producers/documents/producer-kyc/pan/doc.pdf", "", "", http.StatusUnauthorized},
		{"/api/v1/admin/producers/documents/producer-kyc/pan/doc.pdf", "ROLE_CONTENT_MANAGER", "access", http.StatusForbidden},
		{"/api/v1/admin/producers/documents/producer-kyc/pan/doc.pdf", "ROLE_ADMIN", "access", http.StatusOK},
		{"/api/admin/platform/admins", "ROLE_SUPPORT", "access", http.StatusForbidden},
		{"/admin/backup", "ROLE_ADMIN", "access", http.StatusForbidden},
		{"/admin/security/settings", "ROLE_SUPER_ADMIN", "access", http.StatusOK},
		{"/api/v1/admin/payments/4/refund/confirm", "ROLE_FINANCE", "access", http.StatusOK},
		{"/api/v1/admin/payments/4/refund/confirm", "ROLE_STAFF", "access", http.StatusForbidden},
		{"/api/v1/system-settings", "", "", http.StatusUnauthorized},
		{"/api/v1/analytics/overview", "", "", http.StatusUnauthorized},
		{"/api/v1/storage/upload", "", "", http.StatusUnauthorized},
		{"/api/v1/storage/direct-upload-token", "", "", http.StatusUnauthorized},
		{"/api/v1/storage/direct-upload-token", "ROLE_CONTENT_MANAGER", "access", http.StatusOK},
		{"/api/gdrive/files", "ROLE_CONTENT_MANAGER", "access", http.StatusOK},
		{"/api/jobs", "ROLE_SUPER_ADMIN", "refresh", http.StatusUnauthorized},
		{"/api/v1/investor/dashboard", "ROLE_INVESTOR", "access", http.StatusOK},
	} {
		t.Run(tc.path+"/"+tc.role+"/"+tc.tokenType, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.role != "" {
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"roles": []string{tc.role}, "tokenType": tc.tokenType, "exp": time.Now().Add(time.Hour).Unix(),
				}).SignedString([]byte(secret))
				if err != nil {
					t.Fatal(err)
				}
				r.Header.Set("Authorization", "Bearer "+token)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
		})
	}
}

func TestAdminAccessChecksLiveRole(t *testing.T) {
	const secret = "test-admin-secret"
	r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/platform/admins", nil)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "42", "roles": []string{"ROLE_SUPER_ADMIN"}, "tokenType": "access", "exp": time.Now().Add(time.Minute).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+token)
	guard := AdminAuthMiddleware(secret, func(*http.Request, jwt.MapClaims) ([]string, bool) {
		return []string{"ROLE_SUPPORT"}, true
	})
	w := httptest.NewRecorder()
	guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("previous role remained authorized") })).ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
}

func TestAuditBodyMasksProducerKYC(t *testing.T) {
	body := []byte(`{"studioName":"Example","aadharNumber":"sample-aadhaar","panNumber":"sample-pan","bankAccountNumber":"sample-bank","mfaCode":"sample-code","aadhaarDocUrl":"sample-doc"}`)
	want := `{"aadhaarDocUrl":"[REDACTED]","aadharNumber":"[REDACTED]","bankAccountNumber":"[REDACTED]","mfaCode":"[REDACTED]","panNumber":"[REDACTED]","studioName":"Example"}`
	if got := sanitizeBody(body); got != want {
		t.Fatalf("sanitized = %s, want %s", got, want)
	}
}
