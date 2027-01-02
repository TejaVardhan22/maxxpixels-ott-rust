package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

// AuthController handles HTTP endpoints for OTP login, profiles, avatars, user devices, and referrals.
type AuthController struct {
	svc       *service.AuthDomainService
	jwtSecret string
}

// NewAuthController creates an AuthController.
func NewAuthController(svc *service.AuthDomainService, jwtSecret string) *AuthController {
	return &AuthController{svc: svc, jwtSecret: jwtSecret}
}

func (c *AuthController) SendOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, _ := DecodeJSONMap(r, true)
	browser, _ := body["browserSession"].(bool)
	browser = browser || r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != ""
	resp, err := c.svc.SendOTP(r.Context(), body, browser)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func attachRequestDeviceMeta(r *http.Request, body map[string]interface{}) map[string]interface{} {
	if body == nil {
		body = map[string]interface{}{}
	}
	if _, ok := body["ipAddress"]; !ok {
		if _, ok2 := body["ip_address"]; !ok2 {
			body["ipAddress"] = ClientIPFromRequest(r)
		}
	}
	if _, ok := body["userAgent"]; !ok {
		if _, ok2 := body["user_agent"]; !ok2 {
			body["userAgent"] = r.Header.Get("User-Agent")
		}
	}
	return body
}

func (c *AuthController) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	body, _ := DecodeJSONMap(r, true)
	browser, _ := body["browserSession"].(bool)
	if browser && !httpx.PortalOrigin(r) {
		WriteErrorJSON(w, http.StatusForbidden, "Cross-origin browser login")
		return
	}
	body = attachRequestDeviceMeta(r, body)
	resp, err := c.svc.VerifyOTP(r.Context(), body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	if browser {
		access, _ := resp["accessToken"].(string)
		refresh, _ := resp["refreshToken"].(string)
		httpx.PortalCookies(w, r, access, refresh, 0, 0)
		resp["accessToken"] = httpx.BrowserSessionMarker
		delete(resp, "refreshToken")
	}

	WriteJSON(w, resp)
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.GetMe(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) Profile(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	isWrite := r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodPost
	if !isWrite && r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if uid <= 0 {
		WriteErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body map[string]interface{}
	if isWrite {
		r.Body = http.MaxBytesReader(w, r.Body, 28<<20)
		var err error
		body, err = DecodeJSONMap(r, false)
		if err != nil {
			WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
			return
		}
	}
	resp, err := c.svc.GetOrUpdateProfile(r.Context(), uid, isWrite, body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) ProfileEmailChange(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	if uid <= 0 {
		WriteErrorJSON(w, http.StatusUnauthorized, "Sign in to update your email address")
		return
	}
	deviceID := ""
	if claims, ok := auth.FromContext(r.Context()); ok {
		deviceID = claims.DeviceID
	}
	var in service.ProfileEmailChangeRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	resp, err := c.svc.ChangeProfileEmail(r.Context(), uid, deviceID, in)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		uid := ExtractUserID(r, c.jwtSecret)
		resp, svcErr := c.svc.DeleteAvatar(r.Context(), uid)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, resp)
		return
	}
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	if uid <= 0 {
		WriteErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 21<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		for _, k := range []string{"avatar", "image", "photo"} {
			file, header, err = r.FormFile(k)
			if err == nil {
				break
			}
		}
		if err != nil {
			WriteErrorJSON(w, http.StatusBadRequest, "file is required")
			return
		}
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "failed to read file")
		return
	}
	resp, svcErr := c.svc.UploadAvatar(r.Context(), uid, header.Filename, header.Header.Get("Content-Type"), data)
	if svcErr != nil {
		WriteServiceError(w, svcErr)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, _ := DecodeJSONMap(r, true)
	resp, err := c.svc.RefreshToken(r.Context(), readRefreshToken(body))
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func readRefreshToken(body map[string]interface{}) string {
	for _, key := range []string{"refreshToken", "refresh_token", "token"} {
		if value, ok := body[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, err := DecodeJSONMap(r, true)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := errors.Join(c.svc.Logout(r.Context(), readRefreshToken(body)), c.svc.LogoutAccess(r, false)); err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"success": true})
}

func (c *AuthController) PortalLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !httpx.PortalOrigin(r) {
		WriteErrorJSON(w, http.StatusForbidden, "Cross-origin portal logout")
		return
	}
	refreshName := httpx.PortalRefreshCookie
	if r.URL.Path == "/api/v1/auth/portal/logout" {
		refreshName = httpx.AdminRefreshCookie
		httpx.AdminPortalCookies(w, r, "", "", 0, 0)
	} else {
		httpx.PortalCookies(w, r, "", "", 0, 0)
	}
	var refreshToken string
	if cookie, err := r.Cookie(refreshName); err == nil {
		refreshToken = cookie.Value
	}
	if err := errors.Join(c.svc.Logout(r.Context(), refreshToken), c.svc.LogoutAccess(r, true)); err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"success": true})
}

func (c *AuthController) PortalRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !httpx.PortalOrigin(r) {
		WriteErrorJSON(w, http.StatusForbidden, "Cross-origin portal refresh")
		return
	}
	cookie, err := r.Cookie(httpx.AdminRefreshCookie)
	if err != nil {
		WriteErrorJSON(w, http.StatusUnauthorized, "Sign in again to continue")
		return
	}
	session, err := c.svc.RefreshPortalToken(r.Context(), cookie.Value)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	expiresIn, _ := session["refreshExpiresIn"].(time.Duration)
	httpx.AdminPortalCookies(w, r, session["accessToken"].(string), session["refreshToken"].(string), min(auth.PortalAccessTTL, expiresIn), expiresIn)
	WriteJSON(w, map[string]interface{}{"success": true})
}

func (c *AuthController) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, err := DecodeJSONMap(r, false)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	body = attachRequestDeviceMeta(r, body)
	resp, svcErr := c.svc.RegisterDevice(r.Context(), uid, DetectClientPlatform(r, body), body)
	if svcErr != nil {
		WriteServiceError(w, svcErr)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) ListDevices(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.ListDevices(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) SaveDeviceToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	body = attachRequestDeviceMeta(r, body)
	resp, err := c.svc.SaveDeviceToken(r.Context(), uid, DetectClientPlatform(r, body), body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) DeviceSummary(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.GetDeviceSummary(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) LogoutOtherDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	current, _ := body["currentDeviceId"].(string)
	if err := c.svc.LogoutOtherDevices(r.Context(), uid, current); err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"status": "ok"})
}

func (c *AuthController) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	deviceID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/devices/"), "/")
	if err := c.svc.RevokeDevice(r.Context(), uid, deviceID); err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"status": "ok"})
}

func (c *AuthController) ReferralsMe(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.GetReferrals(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) ReferralsApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	code := fmt.Sprintf("%v", body["referralCode"])
	if code == "<nil>" {
		code = ""
	}
	resp, err := c.svc.ApplyReferral(r.Context(), uid, code)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) TVCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body map[string]interface{}
	if r.Method == http.MethodPost {
		body, _ = DecodeJSONMap(r, true)
	}
	WriteJSON(w, c.svc.GenerateTVCode(r.Context(), body))
}

func (c *AuthController) TVActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	resp, err := c.svc.ActivateTVCode(r.Context(), uid, body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) TVCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		_, parts := StripPrefixes(r.URL.Path, "api/v1/auth/tv/poll", "api/auth/tv/poll", "auth/tv/poll")
		if len(parts) > 0 && !strings.Contains(r.URL.Path, "tv-check") {
			code = parts[0]
		}
	}
	if code == "" && r.Method == http.MethodPost {
		body, _ := DecodeJSONMap(r, true)
		for _, k := range []string{"code", "tv_code", "unique_code"} {
			if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
				code = strings.TrimSpace(v)
				break
			}
		}
	}
	resp, err := c.svc.CheckTVCode(r.Context(), code, r.Header.Get("X-TV-Poll-Secret"))
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AuthController) VerifyPIN(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	resp, err := c.svc.VerifyParentalPIN(r.Context(), uid, body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}
