package mediastreamer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/maxxpixels/go-monolith/pkg/config"
)

func TestHostedDriveAuthRequiresMatchingWebClient(t *testing.T) {
	const callback = "https://admin.maxxpixels.com/api/gdrive/callback"
	path := filepath.Join(t.TempDir(), "credentials.json")
	t.Setenv("GDRIVE_CREDENTIALS_PATH", path)
	t.Setenv("GDRIVE_TOKEN_PATH", filepath.Join(filepath.Dir(path), "token.json"))
	t.Setenv("GDRIVE_REDIRECT_URI", callback)
	mux := http.NewServeMux()
	RegisterGDriveOAuthRoutes(mux, &config.AppConfig{JWTSecret: "test-signing-key"})

	for _, test := range []struct {
		name, credentials string
		status            int
	}{
		{"desktop credentials", `{"installed":{"client_id":"desktop","client_secret":"secret"}}`, http.StatusServiceUnavailable},
		{"wrong web redirect", `{"web":{"client_id":"web","client_secret":"secret","redirect_uris":["https://admin.example/api/gdrive/callback"]}}`, http.StatusServiceUnavailable},
		{"valid web redirect", `{"installed":{"client_id":"desktop","client_secret":"secret"},"web":{"client_id":"web","client_secret":"secret","redirect_uris":["` + callback + `"]}}`, http.StatusOK},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(test.credentials), 0600); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "https://admin.maxxpixels.com/api/gdrive/auth-url", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != test.status {
				t.Fatalf("status %d, want %d", rec.Code, test.status)
			}
			cookies := rec.Result().Cookies()
			if test.status != http.StatusOK {
				if len(cookies) != 0 {
					t.Fatal("invalid config must not start a browser session")
				}
				return
			}
			var response struct{ AuthURL, RedirectURI string }
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			authURL, err := url.Parse(response.AuthURL)
			if err != nil || authURL.Host != "accounts.google.com" || authURL.Query().Get("client_id") != "web" ||
				authURL.Query().Get("redirect_uri") != callback || response.RedirectURI != callback {
				t.Fatal("expected the configured Google web client and exact Admin callback")
			}
			if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly ||
				cookies[0].Path != "/api/gdrive/callback" || cookies[0].SameSite != http.SameSiteLaxMode {
				t.Fatal("expected a secure callback-scoped state cookie")
			}
			callbackReq := httptest.NewRequest(http.MethodGet, callback+"?state=incorrect", nil)
			callbackReq.AddCookie(cookies[0])
			callbackRec := httptest.NewRecorder()
			mux.ServeHTTP(callbackRec, callbackReq)
			if callbackRec.Code != http.StatusForbidden {
				t.Fatal("callback must reject invalid browser state")
			}
		})
	}
}

func TestHostedDriveAuthChecksTokenStorageBeforeRedirect(t *testing.T) {
	const callback = "https://admin.maxxpixels.com/api/gdrive/callback"
	dir := t.TempDir()
	credentials := filepath.Join(dir, "credentials.json")
	if err := os.WriteFile(credentials, []byte(`{"web":{"client_id":"web","client_secret":"secret","redirect_uris":["`+callback+`"]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GDRIVE_CREDENTIALS_PATH", credentials)
	t.Setenv("GDRIVE_REDIRECT_URI", callback)
	t.Setenv("GDRIVE_TOKEN_PATH", filepath.Join(credentials, "token.json"))
	mux := http.NewServeMux()
	RegisterGDriveOAuthRoutes(mux, &config.AppConfig{JWTSecret: "test-signing-key"})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://admin.maxxpixels.com/api/gdrive/auth-url", nil))
	if rec.Code != http.StatusServiceUnavailable || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("unwritable token storage should stop before authorization, got %d: %s", rec.Code, rec.Body.String())
	}
}
