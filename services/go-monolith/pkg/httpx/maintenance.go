package httpx

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

type maintCache struct {
	mu      sync.Mutex
	on      bool
	msg     string
	checked time.Time
}

func MaintenanceMiddleware(db *gorm.DB) func(http.Handler) http.Handler {
	var c maintCache
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := r.URL.Path
			// always allow health, admin, and auth login/refresh
			if p == "/health" || p == "/api/health" || p == "/api/v1/health" ||
				strings.Contains(p, "/admin") ||
				strings.HasSuffix(p, "/auth/login") || strings.HasSuffix(p, "/auth/refresh") ||
				strings.HasSuffix(p, "/auth/admin/login") {
				next.ServeHTTP(w, r)
				return
			}
			// allow preflight
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			c.mu.Lock()
			if time.Since(c.checked) > 15*time.Second {
				var row struct{ Value string }
				db.Raw("SELECT COALESCE(value,'false') as value FROM system_settings WHERE key='maintenanceMode' LIMIT 1").Scan(&row)
				v := strings.ToLower(strings.TrimSpace(row.Value))
				c.on = v == "true" || v == "1"
				var msgRow struct{ Value string }
				db.Raw("SELECT COALESCE(value,'') as value FROM system_settings WHERE key='maintenanceMessage' LIMIT 1").Scan(&msgRow)
				c.msg = strings.TrimSpace(msgRow.Value)
				c.checked = time.Now()
			}
			on, msg := c.on, c.msg
			c.mu.Unlock()
			if on {
				if msg == "" { msg = "We are currently performing scheduled maintenance. Please check back shortly." }
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", "300")
				w.WriteHeader(http.StatusServiceUnavailable)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "maintenance_mode", "message": msg, "maintenance": true})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
