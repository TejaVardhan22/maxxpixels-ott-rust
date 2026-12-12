package httpx

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
)

type maintenanceState struct {
	on      bool
	msg     string
	checked time.Time
}

func loadMaintenanceState(db *gorm.DB, previous *maintenanceState) *maintenanceState {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	var rows []struct{ Key, Value string }
	// Support both system_settings column layouts in one query.
	err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(to_jsonb(s)->>'setting_key', to_jsonb(s)->>'key') AS key,
		       COALESCE(to_jsonb(s)->>'setting_value', to_jsonb(s)->>'value', '') AS value
		FROM system_settings s
		WHERE COALESCE(to_jsonb(s)->>'setting_key', to_jsonb(s)->>'key') IN (?, ?)
	`, "maintenanceMode", "maintenanceMessage").Scan(&rows).Error

	state := &maintenanceState{checked: time.Now()}
	if err != nil {
		if previous != nil {
			state.on, state.msg = previous.on, previous.msg
		}
		return state
	}
	for _, row := range rows {
		value := strings.TrimSpace(row.Value)
		switch row.Key {
		case "maintenanceMode":
			state.on = strings.EqualFold(value, "true") || value == "1"
		case "maintenanceMessage":
			state.msg = value
		}
	}
	return state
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
	var initial sync.Once
	var current atomic.Pointer[maintenanceState]
	var refreshing atomic.Bool
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions || db == nil || isPublicInfraPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			initial.Do(func() { current.Store(loadMaintenanceState(db, nil)) })
			state := current.Load()
			if time.Since(state.checked) > 15*time.Second && refreshing.CompareAndSwap(false, true) {
				go func() {
					defer refreshing.Store(false)
					latest := current.Load()
					if time.Since(latest.checked) > 15*time.Second {
						current.Store(loadMaintenanceState(db, latest))
					}
				}()
			}
			if state.on {
				msg := state.msg
				if msg == "" {
					msg = "We are currently performing scheduled maintenance. Please check back shortly."
				}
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
