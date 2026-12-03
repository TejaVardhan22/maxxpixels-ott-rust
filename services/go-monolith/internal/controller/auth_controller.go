package controller

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/service"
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
	resp, err := c.svc.SendOTP(r.Context(), body)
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
	body, _ := DecodeJSONMap(r, true)
	body = attachRequestDeviceMeta(r, body)
	resp, err := c.svc.VerifyOTP(r.Context(), body)
	if err != nil {
		WriteServiceError(w, err)
		return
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
	var body map[string]interface{}
	if isWrite {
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
	if err := r.ParseMultipartForm(20 << 20); err != nil {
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
	tok := ""
	for _, k := range []string{"refreshToken", "refresh_token", "token"} {
		if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
			tok = strings.TrimSpace(v)
			break
		}
	}
	resp, err := c.svc.RefreshToken(r.Context(), tok)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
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
	resp, err := c.svc.CheckTVCode(r.Context(), code)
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
