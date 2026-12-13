package handler

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"github.com/maxxpixels/go-monolith/pkg/models"
)

// UserHandler is a thin HTTP handler for User operations.
// It delegates all business logic to UserService (SOLID: Single Responsibility).
type UserHandler struct {
	userService  *service.UserService
	authService  *service.AuthDomainService
	tokenManager *auth.TokenManager
}

// NewUserHandler creates a UserHandler.
func NewUserHandler(userService *service.UserService, tokenManager *auth.TokenManager, authService *service.AuthDomainService) *UserHandler {
	return &UserHandler{userService: userService, tokenManager: tokenManager, authService: authService}
}

// Register handles POST /api/v1/auth/register.
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "method not allowed", "message": "method not allowed"})
		return
	}

	var req struct {
		BrowserSession bool   `json:"browserSession"`
		DeviceID       string `json:"deviceId"`
		DeviceIDSnake  string `json:"device_id"`
		Platform       string `json:"platform"`
		Email          string `json:"email"`
		Password       string `json:"password"`
		FullName       string `json:"full_name"`
		FullNameCC     string `json:"fullName"`
		Phone          string `json:"phone"`
		PhoneCC        string `json:"phoneNumber"`
		MobileNumber   string `json:"mobileNumber"`
		MobileSnake    string `json:"mobile_number"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "invalid JSON payload", "message": "invalid JSON payload"})
		return
	}
	if req.BrowserSession && !httpx.PortalOrigin(r) {
		httpx.Error(w, http.StatusForbidden, "Cross-origin browser login", "ORIGIN_DENIED")
		return
	}

	if strings.TrimSpace(req.FullName) == "" {
		req.FullName = req.FullNameCC
	}
	if strings.TrimSpace(req.Phone) == "" {
		if strings.TrimSpace(req.PhoneCC) != "" {
			req.Phone = req.PhoneCC
		} else if strings.TrimSpace(req.MobileNumber) != "" {
			req.Phone = req.MobileNumber
		} else {
			req.Phone = req.MobileSnake
		}
	}

	result, err := h.userService.Register(r.Context(), req.Email, req.Password, req.FullName, req.Phone)
	if err != nil {
		writeHandlerError(w, http.StatusBadRequest, err)
		return
	}

	roles, _ := h.userService.GetRoles(r.Context(), result.UserID)
	if len(roles) == 0 {
		roles = []string{"ROLE_USER"}
	}
	deviceID := strings.TrimSpace(req.DeviceID)
	if deviceID == "" {
		deviceID = strings.TrimSpace(req.DeviceIDSnake)
	}
	if err := h.authService.RegisterLoginDevice(r.Context(), result.UserID, deviceID, req.Platform); err != nil {
		status, _, _ := service.ExtractServiceError(err)
		writeHandlerError(w, status, err)
		return
	}

	var accessToken, refreshToken string
	if h.tokenManager != nil {
		accessToken, _ = h.tokenManager.SignDeviceAccessToken(result.UserID, result.Email, req.Phone, service.ViewerLoginRoles(roles), deviceID, 0)
		refreshToken, err = h.tokenManager.IssueDeviceRefreshToken(r.Context(), result.UserID, deviceID, 0)
		if err != nil {
			writeHandlerError(w, http.StatusServiceUnavailable, err)
			return
		}
	}

	if req.BrowserSession {
		httpx.PortalCookies(w, r, accessToken, refreshToken, 0, 0)
		accessToken, refreshToken = httpx.BrowserSessionMarker, ""
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"id":           result.UserID,
		"email":        result.Email,
		"status":       "created",
		"accessToken":  accessToken,
		"refreshToken": refreshToken,
		"tokenType":    "Bearer",
		"user": map[string]interface{}{
			"id":            result.UserID,
			"email":         result.Email,
			"fullName":      req.FullName,
			"full_name":     req.FullName,
			"phone":         req.Phone,
			"phoneNumber":   req.Phone,
			"mobile_number": req.Phone,
			"roles":         roles,
		},
	})
}

// Login handles POST /api/v1/auth/login.
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	h.login(w, r, false)
}

func (h *UserHandler) PortalLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !httpx.PortalOrigin(r) {
		httpx.Error(w, http.StatusForbidden, "Cross-origin portal login", "ORIGIN_DENIED")
		return
	}
	h.login(w, r, true)
}

func (h *UserHandler) login(w http.ResponseWriter, r *http.Request, portal bool) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "method not allowed", "message": "method not allowed"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)

	var req struct {
		BrowserSession bool   `json:"browserSession"`
		DeviceID       string `json:"deviceId"`
		DeviceIDSnake  string `json:"device_id"`
		Platform       string `json:"platform"`
		Portal         string `json:"portal"`
		Email          string `json:"email"`
		Identifier     string `json:"identifier"`
		Password       string `json:"password"`
		service.PortalAuthenticatorRequest
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "invalid JSON payload", "message": "invalid JSON payload"})
		return
	}
	if req.BrowserSession && !httpx.PortalOrigin(r) {
		httpx.Error(w, http.StatusForbidden, "Cross-origin browser login", "ORIGIN_DENIED")
		return
	}

	if strings.TrimSpace(req.Email) == "" {
		req.Email = req.Identifier
	}

	var u *models.User
	var err error
	producerLogin := portal && req.Portal == "producer"
	if producerLogin {
		u, err = h.userService.AuthenticateProducer(r.Context(), req.Email, req.Password)
	} else {
		u, err = h.userService.Authenticate(r.Context(), req.Email, req.Password)
	}
	if err != nil {
		existing := u
		if producerLogin {
			if status, _, _ := service.ExtractServiceError(err); status != http.StatusUnauthorized {
				writeHandlerError(w, http.StatusServiceUnavailable, err)
				return
			}
		} else {
			existing, _ = h.userService.GetByEmail(r.Context(), req.Email)
		}
		if existing != nil {
			policy := h.userService.GetSecurityPolicy(r.Context())
			h.userService.RecordLoginFailure(r.Context(), existing.ID, policy.MaxFailedLoginAttempts)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "invalid credentials", "message": "Invalid email or password"})
		return
	}

	if locked, until := h.userService.IsLoginLocked(r.Context(), u.ID); locked {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusLocked)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "account locked due to failed login attempts", "lockedUntil": until})
		return
	}

	roles, roleErr := h.userService.GetRoles(r.Context(), u.ID)
	if roleErr != nil {
		writeHandlerError(w, http.StatusServiceUnavailable, roleErr)
		return
	}

	loginMethod := ""
	if portal {
		loginMethod = auth.PortalTOTP
		var allowed bool
		switch req.Portal {
		case "admin":
			allowed = slices.ContainsFunc(roles, httpx.AdminPortalRole)
			loginMethod = auth.PortalAdminTOTP
		case "producer":
			allowed = len(httpx.ProducerSessionRoles(roles)) != 0
			loginMethod = auth.PortalProducerTOTP
		case "":
			allowed = slices.ContainsFunc(roles, httpx.PortalRole)
			if slices.ContainsFunc(roles, httpx.AdminPortalRole) {
				loginMethod = auth.PortalAdminTOTP
			} else if httpx.IsProducerOnlyPortalAccount(roles) {
				loginMethod = auth.PortalProducerTOTP
			}
		default:
			httpx.Error(w, http.StatusBadRequest, "Unknown sign-in portal", "INVALID_PORTAL")
			return
		}
		if !allowed {
			httpx.Error(w, http.StatusForbidden, "Your account does not have access to this portal", "FORBIDDEN")
			return
		}
	} else {
		roles = service.ViewerLoginRoles(roles)
	}
	var policyUserID int64
	if loginMethod == auth.PortalProducerTOTP {
		policyUserID = u.ID
	}
	policy := h.userService.GetProducerSecurityPolicy(r.Context(), policyUserID)

	deviceID := strings.TrimSpace(req.DeviceID)
	if deviceID == "" {
		deviceID = strings.TrimSpace(req.DeviceIDSnake)
	}
	if portal {
		if policy.PortalIPRestricted(roles) && !service.IsIPAllowedByCIDR(httpx.ClientIP(r), policy.AllowedIPCIDRBlocks) {
			http.Error(w, "portal login not allowed from this IP", http.StatusForbidden)
			return
		}
		if loginMethod == auth.PortalProducerTOTP && policy.AllowsProducerPassword(roles) {
			if deviceID == "" || len(deviceID) > 256 {
				httpx.Error(w, http.StatusBadRequest, "A valid device ID is required", "INVALID_DEVICE")
				return
			}
			loginMethod = auth.PortalProducerPassword
		} else {
			phone := ""
			if u.Phone != nil {
				phone = *u.Phone
			}
			step, err := h.authService.VerifyPortalAuthenticator(r.Context(), u.ID, u.Email, phone, deviceID, u.PasswordHash, loginMethod, req.PortalAuthenticatorRequest)
			if err != nil {
				status, _, _ := service.ExtractServiceError(err)
				writeHandlerError(w, status, err)
				return
			}
			if step != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusAccepted)
				_ = json.NewEncoder(w).Encode(step)
				return
			}
		}
		if auth.IsProducerPortalLoginMethod(loginMethod) {
			roles = httpx.ProducerSessionRoles(roles)
		}
	}
	h.userService.ClearLoginFailures(r.Context(), u.ID)
	if err := h.authService.RegisterLoginDevice(r.Context(), u.ID, deviceID, req.Platform); err != nil {
		status, _, _ := service.ExtractServiceError(err)
		writeHandlerError(w, status, err)
		return
	}

	var accessToken, refreshToken string
	if h.tokenManager != nil {
		accessTTL := time.Duration(policy.JWTExpirationHours) * time.Hour
		refreshTTL := time.Duration(policy.RefreshTokenExpirationDays) * 24 * time.Hour
		if portal {
			accessTTL, refreshTTL = auth.PortalAccessTTL, auth.PortalRefreshTTL
		}
		accessToken, err = h.tokenManager.SignDeviceAccessTokenAt(u.ID, u.Email, "", roles, deviceID, accessTTL, time.Now(), loginMethod)
		if err == nil {
			refreshToken, err = h.tokenManager.IssueDeviceRefreshToken(r.Context(), u.ID, deviceID, refreshTTL, loginMethod)
		}
		if err != nil {
			writeHandlerError(w, http.StatusServiceUnavailable, err)
			return
		}
	}

	if portal {
		httpx.AdminPortalCookies(w, r, accessToken, refreshToken, auth.PortalAccessTTL, auth.PortalRefreshTTL)
		accessToken, refreshToken = "", ""
	}

	if req.BrowserSession && !portal {
		httpx.PortalCookies(w, r, accessToken, refreshToken, 0, 0)
		accessToken, refreshToken = httpx.BrowserSessionMarker, ""
	}

	isBuy := h.userService.HasActiveSubscription(r.Context(), u.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"portalSession": portal,
		"accessToken":   accessToken,
		"refreshToken":  refreshToken,
		"is_buy":        boolToInt(isBuy),
		"isBuy":         boolToInt(isBuy),
		"is_subscribed": isBuy,
		"isSubscribed":  isBuy,
		"user": map[string]interface{}{
			"id":            u.ID,
			"email":         u.Email,
			"fullName":      u.FullName,
			"phone":         u.Phone,
			"phoneNumber":   u.Phone,
			"mobile_number": u.Phone,
			"avatar_url":    u.AvatarURL,
			"avatarUrl":     u.AvatarURL,
			"image":         u.AvatarURL,
			"roles":         roles,
			"is_buy":        boolToInt(isBuy),
			"isBuy":         boolToInt(isBuy),
			"is_subscribed": isBuy,
			"isSubscribed":  isBuy,
		},
	})
}

// Profile handles GET/PUT /api/v1/auth/profile.
func (h *UserHandler) Profile(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getProfile(w, r)
	case http.MethodPut, http.MethodPatch, http.MethodPost:
		h.updateProfile(w, r)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (h *UserHandler) userIDFromRequest(r *http.Request) int64 {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") && h.tokenManager != nil {
		if claims, err := h.tokenManager.ParseAccess(strings.TrimSpace(authz[7:])); err == nil {
			if id, err := claims.ParsedUserID(); err == nil && id > 0 {
				return id
			}
		}
	}
	return 0
}

func (h *UserHandler) getProfile(w http.ResponseWriter, r *http.Request) {
	id := h.userIDFromRequest(r)
	if id <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}

	u, err := h.userService.GetProfile(r.Context(), id)
	if err != nil {
		http.Error(w, "user not found", 404)
		return
	}

	isBuy := h.userService.HasActiveSubscription(r.Context(), u.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":            u.ID,
		"email":         u.Email,
		"full_name":     u.FullName,
		"fullName":      u.FullName,
		"phone":         u.Phone,
		"mobile_number": u.Phone,
		"avatar_url":    u.AvatarURL,
		"avatarUrl":     u.AvatarURL,
		"image":         u.AvatarURL,
		"status":        u.Status,
		"is_buy":        boolToInt(isBuy),
		"isBuy":         boolToInt(isBuy),
		"is_subscribed": isBuy,
	})
}

func (h *UserHandler) updateProfile(w http.ResponseWriter, r *http.Request) {
	id := h.userIDFromRequest(r)
	if id <= 0 {
		http.Error(w, "unauthorized", 401)
		return
	}

	var req struct {
		FullName  *string `json:"full_name"`
		Phone     *string `json:"phone"`
		AvatarURL *string `json:"avatar_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	if err := h.userService.UpdateProfile(r.Context(), id, req.FullName, req.Phone, req.AvatarURL); err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "updated"})
}

func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
