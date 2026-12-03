package controller

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

// WriteJSON encodes payload with HTTP 200 OK and application/json header.
func WriteJSON(w http.ResponseWriter, payload interface{}) {
	WriteStatusJSON(w, http.StatusOK, payload)
}

// WriteStatusJSON encodes payload with the specified HTTP status code.
func WriteStatusJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteErrorJSON writes a standardized, sanitized JSON error payload.
func WriteErrorJSON(w http.ResponseWriter, status int, msg string) {
	safeMsg := httpx.SanitizePublicError(status, msg)
	body := map[string]interface{}{
		"error":   safeMsg,
		"message": safeMsg,
		"status":  status,
	}
	if status >= http.StatusInternalServerError {
		ref := httpx.NewErrorRef()
		body["referenceId"] = ref
		slog.Error("http error response", "status", status, "ref", ref, "raw", msg)
	}
	WriteStatusJSON(w, status, body)
}

// WriteServiceError maps a service-layer error cleanly to HTTP response without exposing technical internals.
func WriteServiceError(w http.ResponseWriter, err error) {
	status, msg, payload := service.ExtractServiceError(err)
	ref := ""
	if status >= http.StatusInternalServerError {
		ref = httpx.NewErrorRef()
		if err != nil {
			httpx.AttachError(w, err)
		}
		slog.Error("service internal error", "status", status, "ref", ref, "err", err)
	}
	safeMsg := httpx.SanitizePublicError(status, msg)
	if payload != nil {
		cleanPayload := make(map[string]interface{}, len(payload)+2)
		for k, v := range payload {
			cleanPayload[k] = v
		}
		if rawErrStr, ok := cleanPayload["error"].(string); ok {
			cleanPayload["error"] = httpx.SanitizePublicError(status, rawErrStr)
		} else if status >= http.StatusInternalServerError {
			cleanPayload["error"] = safeMsg
		}
		if rawMsgStr, ok := cleanPayload["message"].(string); ok {
			cleanPayload["message"] = httpx.SanitizePublicError(status, rawMsgStr)
		} else if status >= http.StatusInternalServerError {
			cleanPayload["message"] = safeMsg
		}
		if ref != "" {
			cleanPayload["referenceId"] = ref
		}
		WriteStatusJSON(w, status, cleanPayload)
		return
	}
	body := map[string]interface{}{
		"error":   safeMsg,
		"message": safeMsg,
		"status":  status,
	}
	if ref != "" {
		body["referenceId"] = ref
	}
	WriteStatusJSON(w, status, body)
}

// DecodeJSONMap decodes a JSON request body into a map (returning empty map if body is empty when allowEmpty is true).
func DecodeJSONMap(r *http.Request, allowEmpty bool) (map[string]interface{}, error) {
	var body map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil && allowEmpty {
		return map[string]interface{}{}, nil
	}
	if body == nil {
		body = map[string]interface{}{}
	}
	return body, err
}

// StripPrefixes trims leading URL prefixes and slashes, returning remaining path segments.
func StripPrefixes(rawPath string, prefixes ...string) (string, []string) {
	p := strings.Trim(rawPath, "/")
	for _, pfx := range prefixes {
		pfxClean := strings.Trim(pfx, "/")
		if strings.HasPrefix(p, pfxClean) {
			p = strings.Trim(strings.TrimPrefix(p, pfxClean), "/")
			break
		}
	}
	if p == "" {
		return "", []string{}
	}
	return p, strings.Split(p, "/")
}

// ExtractUserID extracts user ID from context or a verified Authorization Bearer JWT.
func ExtractUserID(r *http.Request, configuredSecret string) int64 {
	for _, k := range []interface{}{"user_id", "userId", "userID", "uid"} {
		if v := r.Context().Value(k); v != nil {
			switch t := v.(type) {
			case int64:
				return t
			case int:
				return int64(t)
			case float64:
				return int64(t)
			case string:
				n, _ := strconv.ParseInt(t, 10, 64)
				return n
			}
		}
	}
	tokStr := ""
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		tokStr = strings.TrimSpace(authz[7:])
	} else if ut := strings.TrimSpace(r.Header.Get("User-Token")); ut != "" {
		if len(ut) > 7 && strings.EqualFold(ut[:7], "Bearer ") {
			tokStr = strings.TrimSpace(ut[7:])
		} else {
			tokStr = ut
		}
	}
	if tokStr != "" {
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = configuredSecret
		}
		if secret == "" {
			secret = "maxxpixels-dev-secret"
		}
		tok, err := jwt.Parse(tokStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(secret), nil
		})
		if err == nil && tok != nil && tok.Valid {
			if claims, ok := tok.Claims.(jwt.MapClaims); ok {
				for _, k := range []string{"user_id", "userId", "uid", "sub", "id"} {
					if v, ok := claims[k]; ok {
						switch t := v.(type) {
						case float64:
							if int64(t) > 0 {
								return int64(t)
							}
						case string:
							if n, err := strconv.ParseInt(t, 10, 64); err == nil && n > 0 {
								return n
							}
						}
					}
				}
			}
		}
	}
	return 0
}

// DetectClientPlatform infers WEB, ANDROID, IOS, or TV from body parameters or User-Agent header.
func DetectClientPlatform(r *http.Request, body map[string]interface{}) string {
	for _, k := range []string{"deviceType", "device_type", "platform", "client", "device"} {
		if v, ok := body[k].(string); ok {
			s := strings.ToUpper(strings.TrimSpace(v))
			switch {
			case s == "" || s == "<NIL>":
				continue
			case strings.Contains(s, "ANDROID_TV") || strings.Contains(s, "ANDROIDTV") || s == "TV" ||
				strings.Contains(s, "FIRETV") || strings.Contains(s, "ROKU") ||
				strings.Contains(s, "TIZEN") || strings.Contains(s, "WEBOS"):
				return "TV"
			case strings.Contains(s, "IOS") || strings.Contains(s, "IPHONE") || strings.Contains(s, "IPAD"):
				return "IOS"
			case strings.Contains(s, "ANDROID"):
				return "ANDROID"
			case strings.Contains(s, "WEB") || strings.Contains(s, "BROWSER"):
				return "WEB"
			case strings.Contains(s, "MOBILE"):
				// Fall through to User-Agent check
			}
		}
	}
	ua := strings.ToLower(r.Header.Get("User-Agent"))
	switch {
	case strings.Contains(ua, "android tv") || strings.Contains(ua, "googletv") ||
		strings.Contains(ua, "smart-tv") || strings.Contains(ua, "smarttv") ||
		strings.Contains(ua, "tizen") || strings.Contains(ua, "web0s"):
		return "TV"
	case strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad") ||
		strings.Contains(ua, "cfnetwork") || strings.Contains(ua, "darwin"):
		return "IOS"
	case strings.Contains(ua, "android") || strings.Contains(ua, "okhttp"):
		return "ANDROID"
	default:
		return "WEB"
	}
}

// ClientIPFromRequest resolves the client IP behind proxies.
func ClientIPFromRequest(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if idx := strings.Index(xff, ","); idx > 0 {
			return strings.TrimSpace(xff[:idx])
		}
		return xff
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
