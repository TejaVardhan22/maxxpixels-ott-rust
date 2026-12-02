package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/auth"
)

// UserHandler is a thin HTTP handler for User operations.
// It delegates all business logic to UserService (SOLID: Single Responsibility).
type UserHandler struct {
	userService  *service.UserService
	tokenManager *auth.TokenManager
}

// NewUserHandler creates a UserHandler.
func NewUserHandler(userService *service.UserService, tokenManager *auth.TokenManager) *UserHandler {
	return &UserHandler{userService: userService, tokenManager: tokenManager}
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
		Email        string `json:"email"`
		Password     string `json:"password"`
		FullName     string `json:"full_name"`
		FullNameCC   string `json:"fullName"`
		Phone        string `json:"phone"`
		PhoneCC      string `json:"phoneNumber"`
		MobileNumber string `json:"mobileNumber"`
		MobileSnake  string `json:"mobile_number"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "invalid JSON payload", "message": "invalid JSON payload"})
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
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error(), "message": err.Error()})
		return
	}

	roles, _ := h.userService.GetRoles(r.Context(), result.UserID)
	if len(roles) == 0 {
		roles = []string{"ROLE_USER"}
	}
	var accessToken, refreshToken string
	if h.tokenManager != nil {
		accessToken, _ = h.tokenManager.SignAccessToken(result.UserID, result.Email, req.Phone, roles)
		refreshToken, _, _ = h.tokenManager.SignRefreshToken(result.UserID)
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
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "method not allowed", "message": "method not allowed"})
		return
	}

	var req struct {
		Email      string `json:"email"`
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "invalid JSON payload", "message": "invalid JSON payload"})
		return
	}
	if strings.TrimSpace(req.Email) == "" {
		req.Email = req.Identifier
	}

	policy := h.userService.GetSecurityPolicy(r.Context())

	u, err := h.userService.Authenticate(r.Context(), req.Email, req.Password)
	if err != nil {
		// record failure if user exists
		if existing, e2 := h.userService.GetByEmail(r.Context(), req.Email); e2 == nil && existing != nil {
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

	roles, _ := h.userService.GetRoles(r.Context(), u.ID)

	// enforce admin IP CIDR
	isAdmin := false
	for _, role := range roles {
		ru := strings.ToUpper(role)
		if ru == "ADMIN" || ru == "ROLE_ADMIN" || ru == "SUPER_ADMIN" || ru == "ROLE_SUPER_ADMIN" { isAdmin = true; break }
	}
	if isAdmin && strings.TrimSpace(policy.AllowedIPCIDRBlocks) != "" {
		ip := r.Header.Get("X-Forwarded-For")
		if ip == "" { ip = r.Header.Get("X-Real-IP") }
		if ip == "" { ip = r.RemoteAddr }
		if idx := strings.Index(ip, ","); idx >= 0 { ip = strings.TrimSpace(ip[:idx]) }
		if !service.IsIPAllowedByCIDR(ip, policy.AllowedIPCIDRBlocks) {
			http.Error(w, "admin login not allowed from this IP", 403)
			return
		}
	}

	h.userService.ClearLoginFailures(r.Context(), u.ID)

	var accessToken, refreshToken string
	if h.tokenManager != nil {
		accessTTL := time.Duration(policy.JWTExpirationHours) * time.Hour
		refreshTTL := time.Duration(policy.RefreshTokenExpirationDays) * 24 * time.Hour
		accessToken, _ = h.tokenManager.SignAccessTokenWithTTL(u.ID, u.Email, "", roles, accessTTL)
		refreshToken, _, _ = h.tokenManager.SignRefreshTokenWithTTL(u.ID, refreshTTL)
	}

	isBuy := h.userService.HasActiveSubscription(r.Context(), u.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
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
	if idStr := strings.TrimSpace(r.URL.Query().Get("user_id")); idStr != "" {
		if id, err := parseID(idStr); err == nil && id > 0 { return id }
	}
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") && h.tokenManager != nil {
		if claims, err := h.tokenManager.Parse(strings.TrimSpace(authz[7:])); err == nil {
			if id, err := claims.ParsedUserID(); err == nil && id > 0 { return id }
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
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "updated"})
}

func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func boolToInt(b bool) int { if b { return 1 }; return 0 }
