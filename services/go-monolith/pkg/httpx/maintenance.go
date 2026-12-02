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
	mu          sync.Mutex
	on          bool
	msg         string
	checked     time.Time
	schemaDone  bool
	keyCol      string
	valCol      string
}

func isPublicInfraPath(p string) bool {
	if strings.Contains(p, "/admin") {
		return true
	}
	switch p {
	case "/health", "/api/health", "/api/v1/health",
		"/ping", "/api/ping", "/api/v1/ping",
		"/settings", "/api/settings", "/api/v1/settings",
		"/settings/public", "/api/settings/public", "/api/v1/settings/public",
		"/ads.txt", "/app-ads.txt":
		return true
	}
	return strings.HasSuffix(p, "/auth/login") || strings.HasSuffix(p, "/auth/refresh") ||
		strings.HasSuffix(p, "/auth/admin/login")
}

func MaintenanceMiddleware(db *gorm.DB) func(http.Handler) http.Handler {
	var c maintCache
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions || db == nil || isPublicInfraPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			c.mu.Lock()
			if !c.schemaDone {
				c.keyCol = "key"
				c.valCol = "value"
				var cols []string
				_ = db.Raw("SELECT column_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'system_settings'").Scan(&cols).Error
				hasSK, hasSV := false, false
				for _, col := range cols {
					if col == "setting_key" {
						hasSK = true
					} else if col == "setting_value" {
						hasSV = true
					}
				}
				if hasSK && hasSV {
					c.keyCol = "setting_key"
					c.valCol = "setting_value"
				}
				c.schemaDone = true
			}
			if time.Since(c.checked) > 15*time.Second {
				var row struct{ Value string }
				db.Raw("SELECT COALESCE("+c.valCol+",'false') as value FROM system_settings WHERE "+c.keyCol+"='maintenanceMode' LIMIT 1").Scan(&row)
				v := strings.ToLower(strings.TrimSpace(row.Value))
				c.on = v == "true" || v == "1"
				var msgRow struct{ Value string }
				db.Raw("SELECT COALESCE("+c.valCol+",'') as value FROM system_settings WHERE "+c.keyCol+"='maintenanceMessage' LIMIT 1").Scan(&msgRow)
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
