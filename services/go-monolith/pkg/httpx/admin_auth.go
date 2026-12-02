package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var allowedAdminRoles = map[string]bool{
	"ADMIN":                true,
	"ROLE_ADMIN":           true,
	"SUPER_ADMIN":          true,
	"ROLE_SUPER_ADMIN":     true,
	"CONTENT_MANAGER":      true,
	"ROLE_CONTENT_MANAGER": true,
	"FINANCE":              true,
	"ROLE_FINANCE":         true,
	"MODERATOR":            true,
	"ROLE_MODERATOR":       true,
	"SUPPORT":              true,
	"ROLE_SUPPORT":         true,
	"OPS":                  true,
	"ROLE_OPS":             true,
	"STAFF":                true,
	"ROLE_STAFF":           true,
}

func requiresAdminAuth(path string) bool {
	p := strings.ToLower(strings.TrimSpace(path))
	if strings.HasSuffix(p, "/auth/admin/login") || strings.HasSuffix(p, "/admin/login") {
		return false
	}
	return strings.HasPrefix(p, "/admin/") || p == "/admin" ||
		strings.HasPrefix(p, "/api/admin/") || p == "/api/admin" ||
		strings.HasPrefix(p, "/api/v1/admin/") || p == "/api/v1/admin" ||
		strings.HasPrefix(p, "/producer/v2/") || strings.HasPrefix(p, "/api/producer/v2/") || strings.HasPrefix(p, "/api/v1/producer/v2/")
}

func hasAdminRoleClaim(claims jwt.MapClaims) bool {
	raw, ok := claims["roles"]
	if !ok || raw == nil {
		return false
	}
	switch v := raw.(type) {
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				up := strings.ToUpper(strings.TrimSpace(s))
				if allowedAdminRoles[up] {
					return true
				}
			}
		}
	case []string:
		for _, s := range v {
			up := strings.ToUpper(strings.TrimSpace(s))
			if allowedAdminRoles[up] {
				return true
			}
		}
	case string:
		for _, part := range strings.Split(v, ",") {
			up := strings.ToUpper(strings.TrimSpace(part))
			if allowedAdminRoles[up] {
				return true
			}
		}
	}
	return false
}

// AdminAuthMiddleware enforces verified JWT authentication and an admin/staff role on all admin routes.
func AdminAuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions || !requiresAdminAuth(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			authz := strings.TrimSpace(r.Header.Get("Authorization"))
			if len(authz) <= 7 || !strings.EqualFold(authz[:7], "Bearer ") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"error":   "unauthorized",
					"message": "Admin authentication required",
					"status":  http.StatusUnauthorized,
				})
				return
			}

			tokStr := strings.TrimSpace(authz[7:])
			secret := os.Getenv("JWT_SECRET")
			if secret == "" {
				secret = jwtSecret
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
			if err != nil || tok == nil || !tok.Valid {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"error":   "unauthorized",
					"message": "Invalid or expired admin token",
					"status":  http.StatusUnauthorized,
				})
				return
			}

			claims, ok := tok.Claims.(jwt.MapClaims)
			if !ok || !hasAdminRoleClaim(claims) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"error":   "forbidden",
					"message": "Admin privileges required",
					"status":  http.StatusForbidden,
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
