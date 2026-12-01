package api

import "strings"

func normalizeMediaURL(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return u
	}
	// Fix double-prefixed upload paths
	for strings.Contains(u, "/api/v1/uploads/api/v1/uploads/") {
		u = strings.ReplaceAll(u, "/api/v1/uploads/api/v1/uploads/", "/api/v1/uploads/")
	}
	for strings.Contains(u, "/uploads/api/v1/uploads/") {
		u = strings.ReplaceAll(u, "/uploads/api/v1/uploads/", "/uploads/")
	}

	lower := strings.ToLower(u)
	// Rewrite localhost/127.0.0.1 absolute upload URLs to relative paths for client-side resolution
	for _, host := range []string{"http://127.0.0.1:8081", "http://localhost:8081", "http://127.0.0.1:3000", "http://localhost:3000", "http://127.0.0.1", "http://localhost"} {
		if strings.HasPrefix(lower, host) {
			path := u[len(host):]
			if path == "" {
				path = "/"
			}
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			return path
		}
	}
	return u
}
