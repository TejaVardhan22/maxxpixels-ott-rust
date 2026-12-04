package httpx

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAdminRefreshCookieOnlyReachesPortalSessionRoutes(t *testing.T) {
	const origin = "https://admin.example.com"
	login := httptest.NewRequest(http.MethodPost, origin+"/api/v1/auth/portal-login", nil)
	login.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	AdminPortalCookies(w, login, "access", "refresh", 15*time.Minute, 12*time.Hour)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(login.URL, w.Result().Cookies())
	for path, wantRefresh := range map[string]bool{
		"/api/v1/auth/portal/refresh": true,
		"/api/v1/auth/portal/logout":  true,
		"/api/v1/admin/producers":     false,
		"/api/v1/auth/refresh":        false,
	} {
		url := httptest.NewRequest(http.MethodPost, origin+path, nil).URL
		hasRefresh := false
		for _, cookie := range jar.Cookies(url) {
			hasRefresh = hasRefresh || cookie.Name == AdminRefreshCookie
		}
		if hasRefresh != wantRefresh {
			t.Errorf("refresh cookie present on %s: %v, want %v", path, hasRefresh, wantRefresh)
		}
	}
}

func TestPortalCookiesAndRequestOrigin(t *testing.T) {
	const origin = "https://admin.example.com"
	login := httptest.NewRequest(http.MethodPost, origin+"/api/v1/auth/portal-login", nil)
	login.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	PortalCookies(w, login, "access", "refresh", time.Hour, 24*time.Hour)
	cookies := w.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("expected two cookies, got %d", len(cookies))
	}
	for _, cookie := range cookies {
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Domain != "" {
			t.Fatalf("unexpected cookie attributes on %s", cookie.Name)
		}
	}
	handler := PortalSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access" {
			t.Error("cookie was not passed to bearer verification")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		origin string
		want   int
	}{
		{origin, http.StatusNoContent},
		{"https://other.example.com", http.StatusForbidden},
		{"", http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodPost, origin+"/api/v1/admin/outbox/retry", nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("User-Token", BrowserSessionMarker)
		req.AddCookie(cookies[0])
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Errorf("origin %q got status %d, want %d", tc.origin, res.Code, tc.want)
		}
	}
}
