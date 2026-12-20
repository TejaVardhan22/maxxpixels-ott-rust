package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var publicCaptchaClient = &http.Client{Timeout: 10 * time.Second}

// VerifyPublicFormCaptcha validates a fresh Google challenge before any anonymous form side effects.
func VerifyPublicFormCaptcha(ctx context.Context, token string) error {
	return verifyRecaptcha(ctx, publicCaptchaClient, token, true, "CAPTCHA_REQUIRED")
}

func verifyRecaptcha(ctx context.Context, client *http.Client, token string, required bool, errorCode string) error {
	token = strings.TrimSpace(token)
	if token == "" && !required {
		return nil
	}
	invalid := NewServiceJSONError(http.StatusBadRequest, map[string]interface{}{
		"code": errorCode, "message": "Complete the verification challenge and try again.",
	})
	if token == "" || token == "unconfigured" || token == "recaptcha-fallback" || len(token) > 8192 {
		return invalid
	}
	secret := strings.TrimSpace(os.Getenv("RECAPTCHA_SECRET_KEY"))
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("RECAPTCHA_SECRET"))
	}
	if secret == "" {
		return NewServiceError(http.StatusServiceUnavailable, "Verification is temporarily unavailable")
	}
	unavailable := NewServiceError(http.StatusServiceUnavailable, "Verification is temporarily unavailable")
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	form := url.Values{"secret": {secret}, "response": {token}}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, "https://www.google.com/recaptcha/api/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return unavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return unavailable
	}
	defer resp.Body.Close()
	var verification struct {
		Success  bool     `json:"success"`
		Hostname string   `json:"hostname"`
		Errors   []string `json:"error-codes"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 32<<10)).Decode(&verification) != nil {
		return unavailable
	}
	if !verification.Success || verification.Hostname == "" || len(verification.Errors) > 0 {
		return invalid
	}
	hosts := strings.TrimSpace(os.Getenv("RECAPTCHA_ALLOWED_HOSTS"))
	if hosts == "" {
		hosts = "maxxpixels.com,www.maxxpixels.com"
	}
	for _, host := range strings.Split(hosts, ",") {
		if strings.EqualFold(strings.TrimSpace(host), verification.Hostname) {
			return nil
		}
	}
	return invalid
}
