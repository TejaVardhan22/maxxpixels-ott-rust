package httpx

import (
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type adminAccess uint8

const (
	publicAccess adminAccess = iota
	staffAccess
	adminAccessOnly
	superAdminAccess
	financeAccess
	investorAccess
	producerAccess
	contentAccess
)

func routeAccess(requestPath string) adminAccess {
	p := strings.ToLower(strings.TrimRight(requestPath, "/"))
	if strings.HasPrefix(p, "/api/v1/") {
		p = strings.TrimPrefix(p, "/api/v1/")
	} else {
		p = strings.TrimPrefix(p, "/api/")
	}
	p = strings.TrimPrefix(p, "/")

	switch {
	case p == "admin" || strings.HasPrefix(p, "admin/"):
		resource := strings.TrimPrefix(p, "admin/")
		switch {
		case underRoute(resource, "platform/admins"), underRoute(resource, "security"), underRoute(resource, "backup"),
			underRoute(resource, "users") && strings.HasSuffix(resource, "/reset-password"):
			return superAdminAccess
		case underRoute(resource, "payments") && strings.Contains(resource, "/refund"):
			return financeAccess
		case underRoute(resource, "settings"), underRoute(resource, "platform/maintenance"):
			return adminAccessOnly
		case underRoute(resource, "producers"):
			return adminAccessOnly
		default:
			return staffAccess
		}
	case underRoute(p, "system-settings"):
		return superAdminAccess
	case p == "investor/dashboard":
		return investorAccess
	case p == "gdrive/callback":
		return publicAccess // Verified by the OAuth callback's signed browser state.
	case underRoute(p, "producer/v2"):
		return adminAccessOnly
	case underRoute(p, "producer/content"), p == "producer/analytics/dashboard":
		return producerAccess
	case underRoute(p, "gdrive"), underRoute(p, "jobs"):
		return staffAccess
	}

	switch p {
	case "intro-video/create", "intro-video/activate", "portal-banners/create", "portal-banners/toggle", "live/channels/create", "content":
		return contentAccess
	case "marketing/v2/agents",
		"analytics/overview", "analytics/revenue", "analytics/content", "analytics/users",
		"analytics/record-view", "analytics/aggregate", "stream-gdrive",
		"storage/upload", "storage/upload-video", "storage/upload-async", "storage/direct-upload-token":
		return staffAccess
	default:
		return publicAccess
	}
}

func underRoute(p, prefix string) bool {
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}

func (access adminAccess) allowsRole(raw string) bool {
	role := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(raw)), "ROLE_")
	if role == "SUPER_ADMIN" {
		return true
	}
	if role == "ADMIN" {
		return access != superAdminAccess
	}
	switch access {
	case staffAccess:
		switch role {
		case "CONTENT_MANAGER", "FINANCE", "MODERATOR", "SUPPORT", "OPS", "STAFF":
			return true
		}
	case financeAccess:
		return role == "FINANCE"
	case investorAccess:
		return role == "INVESTOR" || role == "FINANCE"
	case producerAccess:
		return role == "PRODUCER"
	case contentAccess:
		return role == "CONTENT_MANAGER"
	}
	return false
}

func (access adminAccess) allowsClaims(claims jwt.MapClaims, current []string) bool {
	allowed := func(role string) bool {
		return access.allowsRole(role) && (current == nil || slices.ContainsFunc(current, func(dbRole string) bool {
			return normalizedRole(dbRole) == normalizedRole(role)
		}))
	}
	switch roles := claims["roles"].(type) {
	case []interface{}:
		for _, value := range roles {
			if role, ok := value.(string); ok && allowed(role) {
				return true
			}
		}
	case string:
		for _, role := range strings.Split(roles, ",") {
			if allowed(role) {
				return true
			}
		}
	}
	return false
}

func normalizedRole(role string) string {
	return strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(role)), "ROLE_")
}

// PortalRole identifies roles granted only through the privileged login flow.
func PortalRole(role string) bool {
	return staffAccess.allowsRole(role) || normalizedRole(role) == "PRODUCER" || normalizedRole(role) == "INVESTOR"
}

// AdminPortalRole includes staff accounts with restricted admin permissions.
func AdminPortalRole(role string) bool {
	return staffAccess.allowsRole(role)
}

func ProducerPortalRole(role string) bool {
	return normalizedRole(role) == "PRODUCER"
}

// ProducerSessionRoles scopes both producer accounts and admin previews to the Producer Portal.
func ProducerSessionRoles(roles []string) []string {
	if slices.ContainsFunc(roles, producerAccess.allowsRole) {
		return []string{"ROLE_PRODUCER"}
	}
	return nil
}

// IsProducerOnlyPortalAccount classifies legacy logins without a portal specified.
func IsProducerOnlyPortalAccount(roles []string) bool {
	hasProducer := false
	for _, role := range roles {
		if AdminPortalRole(role) || normalizedRole(role) == "INVESTOR" {
			return false
		}
		hasProducer = hasProducer || ProducerPortalRole(role)
	}
	return hasProducer
}

// LegacyPortalRoles limits old, unscoped sessions to non-admin portal permissions.
func LegacyPortalRoles(roles []string) []string {
	var allowed []string
	for _, role := range roles {
		switch normalizedRole(role) {
		case "PRODUCER", "INVESTOR":
			allowed = append(allowed, role)
		}
	}
	return allowed
}

type PortalAccessCheck func(*http.Request, jwt.MapClaims) ([]string, bool)

// AdminAuthMiddleware enforces role-based access on administrative routes and legacy aliases.
func AdminAuthMiddleware(jwtSecret string, checks ...PortalAccessCheck) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			canonical := path.Clean(r.URL.Path)
			access := routeAccess(canonical)
			if canonical != strings.TrimRight(r.URL.Path, "/") &&
				(access != publicAccess || routeAccess(r.URL.Path) != publicAccess) {
				writeAdminAuthError(w, http.StatusBadRequest, "invalid_path", "Invalid administrative path")
				return
			}
			if access == publicAccess {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			authz := strings.TrimSpace(r.Header.Get("Authorization"))
			if len(authz) <= 7 || !strings.EqualFold(authz[:7], "Bearer ") {
				writeAdminAuthError(w, http.StatusUnauthorized, "unauthorized", "Admin authentication required")
				return
			}

			claims, err := ParseAccessClaims(strings.TrimSpace(authz[7:]), jwtSecret)
			if err != nil {
				writeAdminAuthError(w, http.StatusUnauthorized, "unauthorized", "Invalid or expired admin token")
				return
			}
			var current []string
			if len(checks) > 0 {
				var ok bool
				current, ok = checks[0](r, claims)
				if !ok || len(current) == 0 {
					writeAdminAuthError(w, http.StatusUnauthorized, "unauthorized", "Portal access has changed. Sign in again.")
					return
				}
			}
			if !access.allowsClaims(claims, current) {
				writeAdminAuthError(w, http.StatusForbidden, "forbidden", "Required role is missing")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ParseAccessClaims verifies the signature, expiry and purpose of an API access token.
func ParseAccessClaims(raw, secret string) (jwt.MapClaims, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("JWT signing secret missing")
	}
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims["tokenType"] != "access" {
		return nil, errors.New("invalid access token")
	}
	return claims, nil
}

func writeAdminAuthError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, map[string]interface{}{"error": code, "message": message, "status": status})
}
