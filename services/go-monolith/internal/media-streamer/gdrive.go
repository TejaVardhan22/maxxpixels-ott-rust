// Package mediastreamer implements Google Drive to Bunny.net Stream zero-disk streaming.
package mediastreamer

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/config"
)

var (
	gdriveFileIDRegex = regexp.MustCompile(`(?:/file/d/|id=)([a-zA-Z0-9_-]{20,})`)
)

// GDriveStreamInfo holds information about a Google Drive stream.
type GDriveStreamInfo struct {
	Body          io.ReadCloser
	FileName      string
	ContentLength int64
}

// oauthDesktopClient holds OAuth desktop app credentials.
type oauthDesktopClient struct {
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	RedirectURIs []string `json:"redirect_uris"`
	web          bool
}

// cachedOAuthToken holds a cached OAuth token.
type cachedOAuthToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
}

// ExtractGDriveFileID parses Google Drive URL or returns the ID if already clean.
func ExtractGDriveFileID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("empty Google Drive URL or File ID provided")
	}

	matches := gdriveFileIDRegex.FindStringSubmatch(input)
	if len(matches) > 1 {
		return matches[1], nil
	}

	rawRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]{20,60}$`)
	if rawRegex.MatchString(input) {
		return input, nil
	}

	return "", fmt.Errorf("unable to extract Google Drive File ID from: %s", input)
}

// downloadViaDriveAPI downloads via Google Drive v3 API with bearer token.
func downloadViaDriveAPI(ctx context.Context, client *http.Client, fileID, bearerToken string) (*GDriveStreamInfo, error) {
	apiUrl := fmt.Sprintf("https://www.googleapis.com/drive/v3/files/%s?alt=media&supportsAllDrives=true", fileID)
	req, err := http.NewRequestWithContext(ctx, "GET", apiUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create drive api request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+bearerToken)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google drive api request failed: %w", err)
	}

	if resp.StatusCode == http.StatusOK && !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		fileName := parseFileName(resp.Header.Get("Content-Disposition"), fileID+".mp4")
		return &GDriveStreamInfo{
			Body:          resp.Body,
			FileName:      fileName,
			ContentLength: resp.ContentLength,
		}, nil
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	return nil, fmt.Errorf("google drive api status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
}

// DownloadGDriveStream initiates download from Google Drive.
// Only returns a stream if Google Drive serves the file directly (virus scan passed).
// Does NOT bypass Google Drive's virus scan interstitial.
// If a virus scan page is returned, returns an error asking the user to share publicly or use OAuth.
func DownloadGDriveStream(ctx context.Context, fileIDOrURL string, bearerToken string) (*GDriveStreamInfo, error) {
	fileID, err := ExtractGDriveFileID(fileIDOrURL)
	if err != nil {
		return nil, err
	}

	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar:     jar,
		Timeout: 0,
	}

	// If OAuth/Bearer token is provided, use Google Drive v3 API direct media stream.
	// This bypasses the web interstitial entirely when the user has granted Drive access.
	if bearerToken != "" {
		if info, err := downloadViaDriveAPI(ctx, client, fileID, bearerToken); err == nil {
			return info, nil
		}
		// Fall through to public link attempt below if OAuth fails.
	}

	initialUrl := fmt.Sprintf("https://drive.google.com/uc?export=download&id=%s", fileID)
	req, err := http.NewRequestWithContext(ctx, "GET", initialUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create initial download request: %w", err)
	}
	setDefaultHeaders(req, "")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("initial google drive download request failed: %w", err)
	}

	contentType := resp.Header.Get("Content-Type")

	// If Google Drive serves the file directly (virus scan already passed or not required),
	// return the stream body for piping to Bunny Stream.
	if resp.StatusCode == http.StatusOK && !strings.Contains(contentType, "text/html") {
		fileName := parseFileName(resp.Header.Get("Content-Disposition"), fileID+".mp4")
		return &GDriveStreamInfo{
			Body:          resp.Body,
			FileName:      fileName,
			ContentLength: resp.ContentLength,
		}, nil
	}

	// Google Drive returned a virus scan interstitial (HTML).
	// Do NOT bypass it - return an error telling the user to make the file public
	// or supply an OAuth Bearer token.
	resp.Body.Close()
	return nil, fmt.Errorf("google drive virus scan interstitial for file %s. Make the file shared with 'Anyone with the link' or supply an OAuth Bearer token (-token)", fileID)
}

// config holds the application config for OAuth operations.
var cfg *config.AppConfig

// SetConfig sets the global config for OAuth operations.
func SetConfig(c *config.AppConfig) {
	cfg = c
}

func obtainDesktopOAuthToken(c *config.AppConfig) (string, error) {
	credsPath := "credentials.json"
	if p := strings.TrimSpace(os.Getenv("GDRIVE_CREDENTIALS_PATH")); p != "" {
		credsPath = p
	}
	credsBytes, err := os.ReadFile(credsPath)
	if err != nil {
		return "", err
	}

	var credsFile struct {
		Installed oauthDesktopClient `json:"installed"`
		Web       oauthDesktopClient `json:"web"`
	}
	if err := json.Unmarshal(credsBytes, &credsFile); err != nil || credsFile.Installed.ClientID == "" {
		return "", errors.New("invalid credentials.json")
	}

	client := credsFile.Installed
	if client.ClientID == "" {
		client = credsFile.Web
	}

	tokenPath := "token.json"
	if p := strings.TrimSpace(os.Getenv("GDRIVE_TOKEN_PATH")); p != "" {
		tokenPath = p
	}
	if _, err := os.Stat("/app/data"); err == nil {
		tokenPath = "/app/data/token.json"
	}

	if tokBytes, err := os.ReadFile(tokenPath); err == nil {
		var cached cachedOAuthToken
		if json.Unmarshal(tokBytes, &cached) == nil {
			if cached.AccessToken != "" && time.Now().Add(60*time.Second).Before(cached.Expiry) {
				return cached.AccessToken, nil
			}
			if cached.RefreshToken != "" {
				if refreshed, err := refreshDesktopToken(client, cached.RefreshToken); err == nil {
					saveDesktopToken(refreshed, tokenPath)
					return refreshed.AccessToken, nil
				}
			}
		}
	}

	tok, err := interactiveDesktopLogin(client)
	if err != nil {
		return "", err
	}
	saveDesktopToken(tok, tokenPath)
	return tok.AccessToken, nil
}

func refreshDesktopToken(client oauthDesktopClient, refreshToken string) (cachedOAuthToken, error) {
	resp, err := googleTokenClient.PostForm("https://oauth2.googleapis.com/token", url.Values{
		"client_id":     {client.ClientID},
		"client_secret": {client.ClientSecret},
		"refresh_token": {refreshToken},
		"grant_type":    {"refresh_token"},
	})
	if err != nil {
		return cachedOAuthToken{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return cachedOAuthToken{}, fmt.Errorf("refresh token HTTP %d", resp.StatusCode)
	}
	var res struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil || res.AccessToken == "" {
		return cachedOAuthToken{}, errors.New("empty refreshed access token")
	}
	return cachedOAuthToken{
		AccessToken:  res.AccessToken,
		RefreshToken: refreshToken,
		Expiry:       time.Now().Add(time.Duration(res.ExpiresIn) * time.Second),
	}, nil
}

func interactiveDesktopLogin(client oauthDesktopClient) (cachedOAuthToken, error) {
	state, err := randomURLString()
	if err != nil {
		return cachedOAuthToken{}, err
	}
	verifier, err := randomURLString()
	if err != nil {
		return cachedOAuthToken{}, err
	}
	hash := sha256.Sum256([]byte(verifier))

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return cachedOAuthToken{}, err
	}
	redirectURI := "http://" + listener.Addr().String() + "/callback"

	type callbackResult struct {
		code string
		err  error
	}
	results := make(chan callbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "State mismatch", http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			select {
			case results <- callbackResult{err: errors.New("authorization declined")}:
			default:
			}
			http.Error(w, "Authorization declined", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintln(w, "<html><body style='font-family:sans-serif;text-align:center;padding:40px;'><h2>Google Drive Authorized!</h2><p>You can close this tab and return to your terminal.</p></body></html>")
		select {
		case results <- callbackResult{code: code}:
		default:
		}
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	defer srv.Close()
	go func() { _ = srv.Serve(listener) }()

	params := url.Values{
		"client_id":             {client.ClientID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {"https://www.googleapis.com/auth/drive.readonly"},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(hash[:])},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"consent"},
	}
	authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
	fmt.Printf("\n🔐 Google Drive requires authentication for this file.\n   Opening browser to sign in (or copy & open this URL):\n   %s\n\n", authURL)
	openBrowserURL(authURL)

	var code string
	select {
	case r := <-results:
		if r.err != nil {
			return cachedOAuthToken{}, r.err
		}
		code = r.code
	case <-time.After(5 * time.Minute):
		return cachedOAuthToken{}, errors.New("oauth login timed out")
	}

	resp, err := http.PostForm("https://oauth2.googleapis.com/token", url.Values{
		"client_id":     {client.ClientID},
		"client_secret": {client.ClientSecret},
		"code":          {code},
		"code_verifier": {verifier},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
	})
	if err != nil {
		return cachedOAuthToken{}, err
	}
	defer resp.Body.Close()

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil || tokenResp.AccessToken == "" {
		return cachedOAuthToken{}, errors.New("token exchange failed")
	}

	return cachedOAuthToken{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		Expiry:       time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}, nil
}

func saveDesktopToken(tok cachedOAuthToken, tokenPath string) {
	b, err := json.MarshalIndent(tok, "", "  ")
	if err == nil {
		_ = os.WriteFile(tokenPath, b, 0600)
	}
}

func randomURLString() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func openBrowserURL(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

func setDefaultHeaders(req *http.Request, referer string) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
}

func parseFileName(contentDisposition, fallback string) string {
	if contentDisposition == "" {
		return fallback
	}
	_, params, err := mime.ParseMediaType(contentDisposition)
	if err == nil {
		if val, ok := params["filename"]; ok && val != "" {
			return val
		}
	}
	return fallback
}
