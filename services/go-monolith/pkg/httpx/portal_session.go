package httpx

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const portalAccessCookie = "maxx_portal_access"
const BrowserSessionMarker = "cookie-session"
const PortalRefreshCookie = "maxx_portal_refresh"
const AdminRefreshCookie = "maxx_admin_refresh"
const adminRefreshPath = "/api/v1/auth/portal"

func BrowserAccessCredential(r *http.Request) string {
	if cookie, err := r.Cookie(portalAccessCookie); err == nil {
		return cookie.Value
	}
	return ""
}

// IsCredentialRoute identifies routes that verify or revoke credentials independently.
func IsCredentialRoute(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	p := strings.TrimPrefix(r.URL.Path, "/")
	if strings.HasPrefix(p, "api/v1/") {
		p = strings.TrimPrefix(p, "api/v1/")
	} else {
		p = strings.TrimPrefix(p, "api/")
	}
	switch p {
	case "auth/login", "auth/register", "auth/signup", "auth/verify-otp", "auth/otp/verify", "auth/firebase-verify",
		"auth/send-otp", "auth/otp/send", "auth/resend-otp", "auth/refresh",
		"auth/refresh-token", "auth/logout", "auth/portal-login", "auth/portal-logout", "auth/portal/refresh", "auth/portal/logout":
		return true
	}
	return false
}

// PortalOrigin accepts same-origin HTTPS and the loopback development origin.
func PortalOrigin(r *http.Request) bool {
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin.User != nil {
		return false
	}
	if origin.Scheme == "https" {
		return strings.EqualFold(origin.Host, r.Host)
	}
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	return origin.Scheme == "http" && isLoopbackHost(origin.Hostname()) && isLoopbackHost(host)
}

func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func PortalCookies(w http.ResponseWriter, r *http.Request, access, refresh string, accessTTL, refreshTTL time.Duration) {
	setPortalCookies(w, r, PortalRefreshCookie, "/", access, refresh, accessTTL, refreshTTL)
}

func AdminPortalCookies(w http.ResponseWriter, r *http.Request, access, refresh string, accessTTL, refreshTTL time.Duration) {
	setPortalCookies(w, r, AdminRefreshCookie, adminRefreshPath, access, refresh, accessTTL, refreshTTL)
}

func setPortalCookies(w http.ResponseWriter, r *http.Request, refreshName, refreshPath, access, refresh string, accessTTL, refreshTTL time.Duration) {
	origin, _ := url.Parse(r.Header.Get("Origin"))
	secure := origin == nil || origin.Scheme != "http" || !isLoopbackHost(origin.Hostname())
	for _, cookie := range []struct {
		name, path, token string
		ttl               time.Duration
	}{
		{portalAccessCookie, "/", access, accessTTL}, {refreshName, refreshPath, refresh, refreshTTL},
	} {
		maxAge := int(cookie.ttl.Seconds())
		if cookie.token == "" {
			maxAge = -1
		}
		http.SetCookie(w, &http.Cookie{Name: cookie.name, Value: cookie.token, Path: cookie.path,
			HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, MaxAge: maxAge})
	}
	w.Header().Set("Cache-Control", "no-store")
}

// PortalSession authenticates same-origin cookie requests through the normal bearer-token checks.
func PortalSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.EqualFold(r.Header.Get("Authorization"), "Bearer "+BrowserSessionMarker) {
			r.Header.Del("Authorization")
		}
		if userToken := r.Header.Get("User-Token"); userToken == BrowserSessionMarker || strings.EqualFold(userToken, "Bearer "+BrowserSessionMarker) {
			r.Header.Del("User-Token")
		}
		if IsCredentialRoute(r) {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(portalAccessCookie)
		if err == nil && cookie.Value != "" && r.Header.Get("Authorization") == "" && r.Header.Get("User-Token") == "" {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
					Error(w, http.StatusForbidden, "Cross-origin portal request", "ORIGIN_DENIED")
					return
				}
			default:
				if !PortalOrigin(r) {
					Error(w, http.StatusForbidden, "Cross-origin portal request", "ORIGIN_DENIED")
					return
				}
			}
			r.Header.Set("Authorization", "Bearer "+cookie.Value)
		}
		next.ServeHTTP(w, r)
	})
}
