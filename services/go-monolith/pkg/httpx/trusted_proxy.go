package httpx

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// TrustedProxy normalizes forwarded client addresses before downstream logging and security checks.
func TrustedProxy(cidrs string) func(http.Handler) http.Handler {
	var trusted []netip.Prefix
	for _, raw := range strings.Split(cidrs, ",") {
		if prefix, err := netip.ParsePrefix(strings.TrimSpace(raw)); err == nil {
			trusted = append(trusted, prefix)
		}
	}
	isTrusted := func(address netip.Addr) bool {
		for _, network := range trusted {
			if network.Contains(address) {
				return true
			}
		}
		return false
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			addr, _ := netip.ParseAddr(host)
			hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
			for i := len(hops) - 1; i >= 0 && isTrusted(addr.Unmap()); i-- {
				candidate, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
				if err != nil {
					break
				}
				addr = candidate
			}
			r.Header.Del("X-Forwarded-For")
			r.Header.Del("X-Real-IP")
			if addr.IsValid() {
				r.Header.Set("X-Forwarded-For", addr.Unmap().String())
			}
			next.ServeHTTP(w, r)
		})
	}
}
