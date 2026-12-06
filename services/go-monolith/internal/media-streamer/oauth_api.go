// Package mediastreamer implements Google Drive to Bunny.net Stream zero-disk streaming.
package mediastreamer

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/pkg/config"
)

var googleTokenClient = &http.Client{Timeout: 15 * time.Second}
var driveTokenMu sync.Mutex

var (
	errDriveCodeRejected = errors.New("Google rejected or expired the authorization code")
	errDriveOfflineGrant = errors.New("Google did not issue an offline refresh token")
	errDriveTokenStorage = errors.New("Google Drive token storage is unavailable")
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
	if cfg.Web.ClientID != "" && cfg.Web.ClientSecret != "" {
		cfg.Web.web = true
		return cfg.Web, nil
	}
	if cfg.Installed.ClientID != "" && cfg.Installed.ClientSecret != "" {
		return cfg.Installed, nil
	}
	return oauthDesktopClient{}, fmt.Errorf("Google Drive OAuth credentials are incomplete")
}

func validateDriveRedirect(client oauthDesktopClient, redirect *url.URL) error {
	if redirect == nil {
		return fmt.Errorf("Google Drive OAuth callback URL is invalid")
	}
	if redirect.Hostname() == "localhost" || redirect.Hostname() == "127.0.0.1" {
		return nil
	}
	if !client.web {
		return fmt.Errorf("Google Drive sign-in requires a Google OAuth Web application client")
	}
	if !slices.Contains(client.RedirectURIs, redirect.String()) {
		return fmt.Errorf("Add the Admin callback to the Google OAuth client's authorized redirect URIs, then download its updated JSON")
	}
	return nil
}

// RegisterGDriveOAuthRoutes registers Google Drive OAuth routes on the mux.
func RegisterGDriveOAuthRoutes(mux *http.ServeMux, c *config.AppConfig) {
	SetConfig(c)
	rawRedirect := strings.TrimSpace(os.Getenv("GDRIVE_REDIRECT_URI"))
	if rawRedirect == "" {
		rawRedirect = strings.TrimRight(c.PublicBaseURL, "/") + "/api/gdrive/callback"
	}
	redirectURI, _ := url.Parse(rawRedirect)
	if redirectURI == nil || redirectURI.Hostname() == "" || redirectURI.User != nil ||
		redirectURI.Path != "/api/gdrive/callback" || redirectURI.RawQuery != "" || redirectURI.Fragment != "" ||
		(redirectURI.Scheme != "https" && (redirectURI.Scheme != "http" ||
			(redirectURI.Hostname() != "localhost" && redirectURI.Hostname() != "127.0.0.1"))) {
		redirectURI = nil
	}
	stateKey := sha256.Sum256([]byte("maxxpixels gdrive oauth state:" + c.JWTSecret))

	configuredClient := func() (oauthDesktopClient, error) {
		client, err := loadOAuthClientConfig()
		if err != nil {
			return client, err
		}
		if strings.TrimSpace(c.JWTSecret) == "" {
			return client, fmt.Errorf("Google Drive OAuth requires a server signing key")
		}
		return client, validateDriveRedirect(client, redirectURI)
	}

	mux.HandleFunc("GET /api/gdrive/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if _, err := configuredClient(); err != nil {
			json.NewEncoder(w).Encode(map[string]any{"configured": false, "connected": false, "message": err.Error()})
			return
		}
		_, err := getValidGDriveAccessToken()
		json.NewEncoder(w).Encode(map[string]any{"configured": true, "connected": err == nil})
	})

	// Generate Google OAuth consent URL for Admin browser login.
	mux.HandleFunc("/api/gdrive/auth-url", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cfg, err := configuredClient()
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
			return
		}
		if err := checkDriveTokenStorage(); err != nil {
			slog.Warn("Google Drive OAuth cannot write tokens", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]any{"error": "Google Drive token storage is not writable. Ask the VPS administrator to check API permissions."})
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
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cookie, err := r.Cookie("gdrive_oauth_state")
		if err != nil || redirectURI == nil || strings.TrimSpace(c.JWTSecret) == "" {
			http.Error(w, "Google Drive sign-in session is missing or expired. Start Connect Google Drive again from Admin in the same browser.", http.StatusForbidden)
			return
		}
		claims := &jwt.RegisteredClaims{}
		state, err := jwt.ParseWithClaims(cookie.Value, claims, func(*jwt.Token) (interface{}, error) {
			return stateKey[:], nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
		nonce := r.URL.Query().Get("state")
		if err != nil || !state.Valid || nonce == "" || subtle.ConstantTimeCompare([]byte(nonce), []byte(claims.ID)) != 1 {
			http.Error(w, "Google Drive sign-in session is invalid or expired. Start Connect Google Drive again from Admin in the same browser.", http.StatusForbidden)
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
		cfg, err := configuredClient()
		if err != nil {
			http.Error(w, "Google Drive OAuth is not configured", http.StatusServiceUnavailable)
			return
		}
		if err := exchangeAndSaveGDriveCode(cfg, code, redirectURI.String()); err != nil {
			slog.Warn("Google Drive token exchange failed", "error", err)
			status, message := driveExchangeFailure(err)
			http.Error(w, message, status)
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
		cfg, err := configuredClient()
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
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
			slog.Warn("Google Drive token exchange failed", "error", err)
			status, message := driveExchangeFailure(err)
			http.Error(w, message, status)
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
	resp, err := googleTokenClient.PostForm("https://oauth2.googleapis.com/token", url.Values{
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
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("read Google token response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		var rejection struct {
			Code string `json:"error"`
		}
		if json.Unmarshal(respBytes, &rejection) == nil && rejection.Code == "invalid_grant" {
			return errDriveCodeRejected
		}
		return fmt.Errorf("Google token endpoint returned HTTP %d", resp.StatusCode)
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
		return errDriveOfflineGrant
	}
	driveTokenMu.Lock()
	defer driveTokenMu.Unlock()
	if err := writeDriveToken(saved); err != nil {
		return fmt.Errorf("%w: %w", errDriveTokenStorage, err)
	}
	return nil
}

func driveExchangeFailure(err error) (int, string) {
	switch {
	case errors.Is(err, errDriveCodeRejected):
		return http.StatusBadRequest, "Google rejected the sign-in code. Start Connect Google Drive again from Admin."
	case errors.Is(err, errDriveOfflineGrant):
		return http.StatusBadGateway, "Google did not grant offline access. Reconnect Google Drive and complete the consent screen."
	case errors.Is(err, errDriveTokenStorage):
		return http.StatusServiceUnavailable, "Google authorized Drive, but the API could not save the connection. Ask the VPS administrator to check token storage permissions."
	default:
		return http.StatusBadGateway, "Could not complete Google Drive sign-in. Check the API logs for the token exchange error."
	}
}

func checkDriveTokenStorage() error {
	dir := filepath.Dir(tokenFilePath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".gdrive-check-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	return file.Close()
}

func writeDriveToken(token cachedOAuthToken) error {
	path := tokenFilePath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".gdrive-token-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(token)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
