package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/wire"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

type smokeRefreshSessions struct{ auth.RefreshSessions }

func (smokeRefreshSessions) CreateRefreshSession(context.Context, int64, string, string, time.Time) error {
	return nil
}

func TestRegisterAll_NoDuplicatePatternsAndSmoke(t *testing.T) {
	c := wire.NewContainer(nil, &config.AppConfig{JWTSecret: "test-only-router-secret"}, nil)
	defer c.StopWorkers()
	c.TokenManager.SetRefreshSessions(smokeRefreshSessions{})

	// Panics automatically if any http.ServeMux pattern collides across domains.
	mux := RegisterAll(c)
	adminGuarded := httpx.AdminAuthMiddleware(c.Cfg.JWTSecret)(mux)

	doReq := func(h http.Handler, method, path, authHdr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if authHdr != "" {
			req.Header.Set("Authorization", authHdr)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Health & ping checks
	for _, path := range []string{"/health", "/api/v1/health", "/ping"} {
		rec := doReq(mux, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200 (body=%s)", path, rec.Code, rec.Body.String())
		}
		var body map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s invalid JSON: %v", path, err)
		}
		if body["status"] != "UP" {
			t.Fatalf("GET %s status field = %v, want UP", path, body["status"])
		}
	}

	// Ads.txt & jobs endpoints
	for _, path := range []string{"/ads.txt", "/app-ads.txt"} {
		rec := doReq(mux, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
	}
	{
		rec := doReq(mux, http.MethodGet, "/api/jobs", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/jobs status = %d, want 200", rec.Code)
		}
		var body map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET /api/jobs invalid JSON: %v", err)
		}
		if _, ok := body["jobs"]; !ok {
			t.Fatalf("GET /api/jobs missing jobs key: %#v", body)
		}
	}

	// Authenticated routes must reject missing tokens with 401 JSON
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodGet, "/api/v1/profile"},
		{http.MethodDelete, "/api/v1/profile/avatar"},
		{http.MethodGet, "/api/v1/devices/summary"},
		{http.MethodGet, "/api/v1/referrals/me"},
		{http.MethodGet, "/api/v1/watch/continue-watching"},
		{http.MethodGet, "/api/v1/watchlist"},
		{http.MethodGet, "/api/v1/payments/my-transactions"},
		{http.MethodGet, "/api/v1/subscriptions"},
	} {
		rec := doReq(mux, tc.method, tc.path, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s unauthenticated status = %d, want 401", tc.method, tc.path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("%s %s expected JSON error Content-Type, got %q", tc.method, tc.path, ct)
		}
	}

	// Spoofed ?user_id=1 and X-User-Id: 1 must NOT bypass auth
	{
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me?user_id=1", nil)
		req.Header.Set("X-User-Id", "1")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected spoofed ?user_id & X-User-Id to return 401, got %d", rec.Code)
		}
	}

	// AdminAuthMiddleware enforcement (401 without token, 403 for ROLE_USER, 200 for ROLE_ADMIN)
	tm := auth.NewTokenManager(c.Cfg.JWTSecret, time.Hour, 24*time.Hour)
	userTok, _ := tm.SignAccessToken(10, "u@test.com", "", []string{"ROLE_USER"})
	adminTok, _ := tm.SignAccessToken(1, "admin@test.com", "", []string{"ROLE_ADMIN"})

	if rec := doReq(adminGuarded, http.MethodGet, "/api/v1/admin/users", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/v1/admin/users without token, got %d", rec.Code)
	}
	if rec := doReq(adminGuarded, http.MethodGet, "/api/v1/admin/producers", "Bearer "+userTok); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on /api/v1/admin/producers with ROLE_USER, got %d", rec.Code)
	}
	// Test AdminAuthMiddleware lets ROLE_ADMIN reach an admin ping/ok handler cleanly
	adminEcho := httpx.AdminAuthMiddleware(c.Cfg.JWTSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	if rec := doReq(adminEcho, http.MethodGet, "/api/v1/admin/drm/rules", "Bearer "+adminTok); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ROLE_ADMIN JWT on /api/v1/admin/drm/rules, got %d", rec.Code)
	}

	// Method guards must enforce 405
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/profile/avatar"},
		{http.MethodGet, "/api/stream-gdrive"},
		{http.MethodPost, "/api/jobs"},
		{http.MethodGet, "/api/v1/ads/events"},
		{http.MethodGet, "/api/v1/ads/track"},
	} {
		rec := doReq(mux, tc.method, tc.path, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s status = %d, want 405", tc.method, tc.path, rec.Code)
		}
	}

	for _, path := range []string{"/api/v1/ads/events", "/api/v1/ads/event"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"provider_code":"admob","event_type":"CLICK"}`))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("POST %s returned %d for an AdMob click, want 204", path, rec.Code)
		}
	}

	// Newly added endpoints must be routed (not 404 from ServeMux default)
	{
		rec := doReq(mux, http.MethodPost, "/api/v1/auth/resend-otp", "")
		if rec.Code == http.StatusNotFound {
			t.Fatalf("POST /api/v1/auth/resend-otp returned 404 (not registered)")
		}
		rec = doReq(mux, http.MethodPost, "/api/v1/playback/progress", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST /api/v1/playback/progress status = %d, want 401", rec.Code)
		}
		rec = doReq(mux, http.MethodPost, "/api/v1/watch/history", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST /api/v1/watch/history status = %d, want 401", rec.Code)
		}
		rec = doReq(mux, http.MethodPost, "/api/v1/record_ad_click", "")
		if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
			t.Fatalf("POST /api/v1/record_ad_click unexpected status = %d", rec.Code)
		}
		rec = doReq(mux, http.MethodPost, "/api/v1/investor/dashboard", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/investor/dashboard status = %d, want 200", rec.Code)
		}
		var invBody map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &invBody); err != nil {
			t.Fatalf("POST /api/v1/investor/dashboard invalid JSON: %v", err)
		}
		if _, ok := invBody["projects"]; !ok {
			t.Fatalf("POST /api/v1/investor/dashboard missing projects key: %#v", invBody)
		}
	}

	// Web TV pairing & PIN endpoints
	{
		doPostJSON := func(path, authHdr, payload string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			if authHdr != "" {
				req.Header.Set("Authorization", authHdr)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			return rec
		}

		rec := doPostJSON("/api/v1/auth/tv/code", "", `{"deviceName":"Living Room TV","platform":"ANDROID_TV"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/auth/tv/code status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
		var codeResp map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &codeResp); err != nil {
			t.Fatalf("POST /api/v1/auth/tv/code invalid JSON: %v", err)
		}
		tvCode, _ := codeResp["code"].(string)
		if len(tvCode) != 6 {
			t.Fatalf("expected 6-char TV code, got %q", tvCode)
		}

		if rec = doPostJSON("/api/v1/auth/tv/activate", "", `{"code":"`+tvCode+`"}`); rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST /api/v1/auth/tv/activate without token = %d, want 401", rec.Code)
		}
		if rec = doPostJSON("/api/v1/auth/tv/activate", "Bearer "+userTok, `{"code":"`+tvCode+`"}`); rec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/auth/tv/activate with JWT = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}

		rec = doPostJSON("/api/v1/auth/tv-check", "", `{"code":"`+tvCode+`"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/auth/tv-check status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
		var checkResp map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &checkResp); err != nil {
			t.Fatalf("POST /api/v1/auth/tv-check invalid JSON: %v", err)
		}
		if checkResp["state"] != "ACTIVATED" || checkResp["accessToken"] == "" {
			t.Fatalf("expected ACTIVATED TV session with accessToken, got %#v", checkResp)
		}

		rec = doPostJSON("/api/v1/auth/tv-check", "", `{"code":"`+tvCode+`"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("second TV check status = %d, want 404", rec.Code)
		}

		if rec = doPostJSON("/api/v1/auth/verify-pin", "", `{"pin":"0000"}`); rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST /api/v1/auth/verify-pin without token = %d, want 401", rec.Code)
		}
	}

	// Web Playback Authorize & Stream Manifest routes (routed, not 404/501)
	for _, path := range []string{"/api/v1/playback/authorize/1", "/api/v1/stream/1"} {
		rec := doReq(mux, http.MethodGet, path, "")
		if rec.Code == http.StatusMethodNotAllowed || rec.Code == http.StatusNotImplemented {
			t.Fatalf("GET %s unexpected status = %d", path, rec.Code)
		}
	}

	// Public producer actions must reject missing CAPTCHA before any side effects.
	for _, path := range []string{"/api/v1/producer/collect/send-otp", "/api/v1/producer/submit", "/api/v1/producer/collect/kyc/test-token"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"phone":"9876543210"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST %s status=%d, want 400 (body=%s)", path, rec.Code, rec.Body.String())
		}
		var payload map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil || payload["code"] != "CAPTCHA_REQUIRED" {
			t.Fatalf("POST %s unexpected body: %s", path, rec.Body.String())
		}
	}
}
