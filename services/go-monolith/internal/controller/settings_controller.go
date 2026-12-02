package controller

import (
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/service"
)

// SettingsController handles public settings and admin settings CRUD / history / rollback.
type SettingsController struct {
	svc *service.SettingsDomainService
}

// NewSettingsController creates a SettingsController.
func NewSettingsController(svc *service.SettingsDomainService) *SettingsController {
	return &SettingsController{svc: svc}
}

func (c *SettingsController) PublicSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resp := c.svc.GetPublicSettings(r.Context())
	if dsn := strings.TrimSpace(os.Getenv("MOBILE_SENTRY_DSN")); dsn != "" {
		injectSettingIfMissing := func(m map[string]interface{}) {
			if m == nil {
				return
			}
			if existing, _ := m["mobile_sentry_dsn"].(string); strings.TrimSpace(existing) == "" {
				m["mobile_sentry_dsn"] = dsn
			}
		}
		if sMap, ok := resp["settings"].(map[string]interface{}); ok {
			injectSettingIfMissing(sMap)
		}
		if dMap, ok := resp["data"].(map[string]interface{}); ok {
			injectSettingIfMissing(dMap)
		}
	}
	WriteJSON(w, resp)
}

func (c *SettingsController) AdminSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	path, _ := StripPrefixes(r.URL.Path, "api/v1/admin/settings", "api/admin/settings", "admin/settings")

	if path == "history" && r.Method == http.MethodGet {
		rows, err := c.svc.ListHistory(ctx)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rows)
		return
	}

	if strings.HasPrefix(path, "rollback/") && r.Method == http.MethodPost {
		idStr := strings.TrimPrefix(path, "rollback/")
		id, _ := strconv.ParseInt(idStr, 10, 64)
		resp, err := c.svc.RollbackSetting(ctx, id)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}

	if strings.HasPrefix(path, "key/") {
		key := strings.TrimSpace(strings.TrimPrefix(path, "key/"))
		switch r.Method {
		case http.MethodPut, http.MethodPost, http.MethodPatch:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
				return
			}
			resp, svcErr := c.svc.UpdateSettingByKey(ctx, key, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, resp)
			return
		case http.MethodDelete:
			if svcErr := c.svc.DeleteSettingByKey(ctx, key); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"status": "deleted", "key": key})
			return
		default:
			WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	if path != "" && path != "/" {
		WriteErrorJSON(w, http.StatusNotFound, "not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		WriteJSON(w, c.svc.GetAdminSettings(ctx))
	case http.MethodPut, http.MethodPost:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		WriteJSON(w, c.svc.UpdateAdminSettings(ctx, body))
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
