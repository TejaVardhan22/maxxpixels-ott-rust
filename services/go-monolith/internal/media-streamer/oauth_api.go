// Package mediastreamer implements Google Drive to Bunny.net Stream zero-disk streaming.
package mediastreamer

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/pkg/config"
)

// oauthInstalledConfig holds the installed app config from credentials.json.
type oauthInstalledConfig struct {
	Installed oauthDesktopClient `json:"installed"`
	Web       oauthDesktopClient `json:"web"`
}

// tokenFilePath returns the path to the cached OAuth token file.
func tokenFilePath() string {
	if p := strings.TrimSpace(os.Getenv("GDRIVE_TOKEN_PATH")); p != "" {
		return p
	}
	if _, err := os.Stat("/app/data"); err == nil {
		return "/app/data/token.json"
	}
	return "token.json"
}

// credsFilePath returns the path to the credentials file.
func credsFilePath() string {
	if p := strings.TrimSpace(os.Getenv("GDRIVE_CREDENTIALS_PATH")); p != "" {
		return p
	}
	return "credentials.json"
}

// loadOAuthClientConfig loads OAuth client config from credentials.json.
func loadOAuthClientConfig() (oauthDesktopClient, error) {
	b, err := os.ReadFile(credsFilePath())
	if err != nil {
		return oauthDesktopClient{}, fmt.Errorf("credentials.json not found")
	}
	var cfg oauthInstalledConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return oauthDesktopClient{}, err
	}
	if cfg.Installed.ClientID != "" {
		return cfg.Installed, nil
	}
	if cfg.Web.ClientID != "" {
		return cfg.Web, nil
	}
	return oauthDesktopClient{}, fmt.Errorf("no client_id in credentials.json")
}

// RegisterGDriveOAuthRoutes registers Google Drive OAuth routes on the mux.
func RegisterGDriveOAuthRoutes(mux *http.ServeMux, c *config.AppConfig) {
	SetConfig(c)
	redirectURI, _ := url.Parse(strings.TrimSpace(os.Getenv("GDRIVE_REDIRECT_URI")))
	if redirectURI == nil || redirectURI.Host == "" {
		redirectURI, _ = url.Parse(strings.TrimRight(c.PublicBaseURL, "/") + "/api/gdrive/callback")
	}
	if redirectURI == nil || redirectURI.Hostname() == "" || redirectURI.User != nil ||
		redirectURI.Path != "/api/gdrive/callback" || redirectURI.RawQuery != "" || redirectURI.Fragment != "" ||
		(redirectURI.Scheme != "https" && (redirectURI.Scheme != "http" ||
			(redirectURI.Hostname() != "localhost" && redirectURI.Hostname() != "127.0.0.1"))) {
		redirectURI = nil
	}
	stateKey := sha256.Sum256([]byte("maxxpixels gdrive oauth state:" + c.JWTSecret))

	// Check whether credentials.json & a valid refreshable token exist.
	mux.HandleFunc("/api/gdrive/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		cfg, err := loadOAuthClientConfig()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{
				"configured": false,
				"connected":  false,
				"message":    "credentials.json not mounted",
			})
			return
		}
		connected := false
		if tokBytes, err := os.ReadFile(tokenFilePath()); err == nil {
			var cached cachedOAuthToken
			if json.Unmarshal(tokBytes, &cached) == nil {
				if cached.AccessToken != "" && time.Now().Add(1*time.Minute).Before(cached.Expiry) {
					connected = true
				} else if cached.RefreshToken != "" {
					if _, rerr := refreshDesktopToken(cfg, cached.RefreshToken); rerr == nil {
						connected = true
					}
				}
			}
		}
		json.NewEncoder(w).Encode(map[string]any{
			"configured": true,
			"connected":  connected,
		})
	})

	// Generate Google OAuth consent URL for Admin browser login.
	mux.HandleFunc("/api/gdrive/auth-url", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		cfg, err := loadOAuthClientConfig()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if redirectURI == nil || strings.TrimSpace(c.JWTSecret) == "" {
			http.Error(w, "Google Drive OAuth is not configured", http.StatusServiceUnavailable)
			return
		}
		var nonceBytes [32]byte
		if _, err := rand.Read(nonceBytes[:]); err != nil {
			http.Error(w, "Unable to start Google Drive sign-in", http.StatusServiceUnavailable)
			return
		}
		nonce := hex.EncodeToString(nonceBytes[:])
		state, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			ID: nonce, ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
		}).SignedString(stateKey[:])
		if err != nil {
			http.Error(w, "Unable to start Google Drive sign-in", http.StatusServiceUnavailable)
			return
		}
		http.SetCookie(w, driveOAuthCookie(state, 600, redirectURI.Scheme == "https"))
		w.Header().Set("Cache-Control", "no-store")
		params := url.Values{
			"client_id":     {cfg.ClientID},
			"redirect_uri":  {redirectURI.String()},
			"state":         {nonce},
			"response_type": {"code"},
			"scope":         {"https://www.googleapis.com/auth/drive.readonly"},
			"access_type":   {"offline"},
			"prompt":        {"consent"},
		}
		authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
		json.NewEncoder(w).Encode(map[string]any{
			"authUrl":     authURL,
			"redirectUri": redirectURI.String(),
		})
	})

	// Direct OAuth callback handler.
	mux.HandleFunc("/api/gdrive/callback", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cookie, err := r.Cookie("gdrive_oauth_state")
		if err != nil || redirectURI == nil || strings.TrimSpace(c.JWTSecret) == "" {
			http.Error(w, "Google Drive sign-in session is missing or expired", http.StatusForbidden)
			return
		}
		claims := &jwt.RegisteredClaims{}
		state, err := jwt.ParseWithClaims(cookie.Value, claims, func(*jwt.Token) (interface{}, error) {
			return stateKey[:], nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
		nonce := r.URL.Query().Get("state")
		if err != nil || !state.Valid || nonce == "" || subtle.ConstantTimeCompare([]byte(nonce), []byte(claims.ID)) != 1 {
			http.Error(w, "Google Drive sign-in session is invalid or expired", http.StatusForbidden)
			return
		}
		http.SetCookie(w, driveOAuthCookie("", -1, redirectURI.Scheme == "https"))
		if r.URL.Query().Get("error") != "" {
			http.Error(w, "Google Drive sign-in was cancelled", http.StatusBadRequest)
			return
		}
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			http.Error(w, "Missing OAuth authorization code", http.StatusBadRequest)
			return
		}
		cfg, err := loadOAuthClientConfig()
		if err != nil {
			http.Error(w, "Google Drive OAuth is not configured", http.StatusServiceUnavailable)
			return
		}
		if err := exchangeAndSaveGDriveCode(cfg, code, redirectURI.String()); err != nil {
			http.Error(w, "Failed connecting Google Drive", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body style="font-family:system-ui;background:#0f172a;color:#f8fafc;display:flex;align-items:center;justify-content:center;height:100vh;margin:0"><div style="text-align:center;padding:32px;border-radius:16px;background:#1e293b;border:1px solid #334155"><h2 style="color:#4ade80;margin-top:0">Google Drive Connected!</h2><p style="color:#cbd5e1">You can now browse Shared with me & My Drive in MaxxPixels Admin.</p><p style="font-size:13px;color:#94a3b8">This window will close automatically...</p></div><script>try{if(window.opener){window.opener.postMessage({type:'GDRIVE_CONNECTED',connected:true},window.location.origin);}}catch(e){}setTimeout(function(){window.close();},1200);</script></body></html>`)
	})

	// Exchange authorization code for refresh_token & save token.json.
	mux.HandleFunc("/api/gdrive/exchange", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]any{"error": "Method not allowed"})
			return
		}
		cfg, err := loadOAuthClientConfig()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
			return
		}
		var body struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"error": "Invalid JSON body"})
			return
		}
		code := strings.TrimSpace(body.Code)
		if strings.Contains(code, "code=") {
			if parsed, perr := url.Parse(code); perr == nil {
				if qCode := parsed.Query().Get("code"); qCode != "" {
					code = qCode
				}
			}
		}
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"error": "Authorization code is required"})
			return
		}
		if redirectURI == nil {
			http.Error(w, "Google Drive OAuth is not configured", http.StatusServiceUnavailable)
			return
		}
		if err := exchangeAndSaveGDriveCode(cfg, code, redirectURI.String()); err != nil {
			http.Error(w, "Failed connecting Google Drive", http.StatusBadGateway)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"connected": true,
			"message":   "Google Drive connected! Private files shared with your Gmail can now be streamed.",
		})
	})

	RegisterGDriveBrowseRoutes(mux)
}

func driveOAuthCookie(value string, maxAge int, secure bool) *http.Cookie {
	return &http.Cookie{
		Name: "gdrive_oauth_state", Value: value, Path: "/api/gdrive/callback",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	}
}

// exchangeAndSaveGDriveCode exchanges an authorization code for tokens and saves them.
func exchangeAndSaveGDriveCode(cfg oauthDesktopClient, code, redirectURI string) error {
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", url.Values{
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
	})
	if err != nil {
		return fmt.Errorf("Google token request failed: %v", err)
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Google rejected code (HTTP %d): %s", resp.StatusCode, string(respBytes))
	}

	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(respBytes, &tok); err != nil || tok.AccessToken == "" {
		return fmt.Errorf("Failed to parse Google token response")
	}

	saved := cachedOAuthToken{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		Expiry:       time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second),
	}
	if saved.RefreshToken == "" {
		if oldBytes, err := os.ReadFile(tokenFilePath()); err == nil {
			var old cachedOAuthToken
			if json.Unmarshal(oldBytes, &old) == nil && old.RefreshToken != "" {
				saved.RefreshToken = old.RefreshToken
			}
		}
	}

	tPath := tokenFilePath()
	_ = os.MkdirAll(filepath.Dir(tPath), 0755)
	outBytes, _ := json.MarshalIndent(saved, "", "  ")
	if err := os.WriteFile(tPath, outBytes, 0600); err != nil {
		return fmt.Errorf("Failed to persist token: %v", err)
	}
	if tPath != "token.json" {
		_ = os.WriteFile("token.json", outBytes, 0600)
	}
	return nil
}
