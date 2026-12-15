package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/service"
)

// AdminOpsController handles admin users, devices, marketing, notifications, backups, security RBAC, ops chat, and platform ops.
type AdminOpsController struct {
	svc       *service.AdminOpsDomainService
	jwtSecret string
}

// NewAdminOpsController creates an AdminOpsController.
func NewAdminOpsController(svc *service.AdminOpsDomainService, jwtSecret string) *AdminOpsController {
	return &AdminOpsController{svc: svc, jwtSecret: jwtSecret}
}

func (c *AdminOpsController) AdminUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/users", "api/admin/users", "admin/users")
	if len(parts) > 0 {
		if len(parts) != 2 {
			WriteErrorJSON(w, http.StatusNotFound, "not found")
			return
		}
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id <= 0 {
			WriteErrorJSON(w, http.StatusBadRequest, "invalid user id")
			return
		}
		action := parts[1]
		switch {
		case action == "status" && (r.Method == http.MethodPut || r.Method == http.MethodPost || r.Method == http.MethodPatch):
			body, _ := DecodeJSONMap(r, true)
			status, _ := body["status"].(string)
			resp, svcErr := c.svc.UpdateAdminUserStatus(ctx, id, status)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, resp)
			return
		case action == "revoke-devices" && r.Method == http.MethodPost:
			resp, svcErr := c.svc.RevokeAdminUserDevices(ctx, id)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, resp)
			return
		case action == "reset-password" && r.Method == http.MethodPost:
			body, _ := DecodeJSONMap(r, true)
			pw, _ := body["newPassword"].(string)
			if pw == "" {
				pw, _ = body["password"].(string)
			}
			resp, svcErr := c.svc.ResetAdminUserPassword(ctx, id, pw)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, resp)
			return
		}
		WriteErrorJSON(w, http.StatusNotFound, "not found")
		return
	}
	resp, err := c.svc.ListUsers(ctx, strings.TrimSpace(r.URL.Query().Get("search")))
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AdminOpsController) AdminDevices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/devices", "api/admin/devices", "admin/devices")
	if len(parts) == 2 && parts[1] == "revoke" && r.Method == http.MethodPost {
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id <= 0 {
			WriteErrorJSON(w, http.StatusBadRequest, "invalid device id")
			return
		}
		if svcErr := c.svc.RevokeDeviceByID(ctx, id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "ok", "id": id, "revoked": true})
		return
	}
	resp, err := c.svc.ListDevices(ctx, r.URL.Query().Get("userId"))
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *AdminOpsController) AdminMarketing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/marketing", "api/admin/marketing", "admin/marketing")
	if len(parts) >= 1 && parts[0] == "agents" && len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListMarketingAgents(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateMarketingAgent(ctx, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	if len(parts) >= 1 {
		if id, err := strconv.ParseInt(parts[0], 10, 64); err == nil {
			if len(parts) == 2 && parts[1] == "members" && r.Method == http.MethodGet {
				rows, err := c.svc.ListMarketingAgentMembers(ctx, id)
				if err != nil {
					WriteServiceError(w, err)
					return
				}
				WriteJSON(w, rows)
				return
			}
			if len(parts) == 2 && parts[1] == "toggle-status" && r.Method == http.MethodPost {
				next, _ := c.svc.ToggleMarketingAgent(ctx, id)
				WriteJSON(w, map[string]interface{}{"id": id, "status": next})
				return
			}
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *AdminOpsController) AdminNotifications(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/notifications", "api/admin/notifications", "admin/notifications")

	if len(parts) == 1 && parts[0] == "campaigns" {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListPushCampaigns(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			var input service.PushCampaignInput
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				WriteErrorJSON(w, http.StatusBadRequest, "Invalid campaign details.")
				return
			}
			id, err := c.svc.CreatePushCampaign(ctx, input)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteStatusJSON(w, http.StatusAccepted, map[string]interface{}{"id": id, "status": "queued"})
		default:
			WriteErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
		return
	}

	if len(parts) >= 1 && parts[0] == "templates" {
		if len(parts) == 1 {
			if r.Method == http.MethodGet {
				rows, _ := c.svc.ListNotificationTemplates(ctx)
				WriteJSON(w, rows)
				return
			}
			if r.Method == http.MethodPost {
				body, err := DecodeJSONMap(r, false)
				if err != nil {
					http.Error(w, "invalid json", http.StatusBadRequest)
					return
				}
				created, _ := c.svc.CreateNotificationTemplate(ctx, body)
				WriteStatusJSON(w, http.StatusCreated, created)
				return
			}
		}
		if len(parts) == 2 {
			id, _ := strconv.ParseInt(parts[1], 10, 64)
			if r.Method == http.MethodPut || r.Method == http.MethodPatch {
				body, err := DecodeJSONMap(r, false)
				if err != nil {
					http.Error(w, "invalid json", http.StatusBadRequest)
					return
				}
				_ = c.svc.UpdateNotificationTemplate(ctx, id, body)
				WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
				return
			}
			if r.Method == http.MethodDelete {
				_ = c.svc.DeleteNotificationTemplate(ctx, id)
				WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
				return
			}
		}
	}
	if len(parts) == 1 && parts[0] == "history" && r.Method == http.MethodGet {
		rows, _ := c.svc.ListNotificationHistory(ctx)
		WriteJSON(w, rows)
		return
	}
	if len(parts) == 3 && parts[0] == "push" && parts[1] == "user" && r.Method == http.MethodPost {
		uid, _ := strconv.ParseInt(parts[2], 10, 64)
		body, _ := DecodeJSONMap(r, true)
		title, _ := body["title"].(string)
		msg, _ := body["body"].(string)
		image, _ := body["imageUrl"].(string)
		cnt, err := c.svc.PushUserNotification(ctx, uid, title, msg, image)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "queued", "tokens": cnt})
		return
	}
	if len(parts) == 2 && parts[0] == "push" && parts[1] == "topic" && r.Method == http.MethodPost {
		body, _ := DecodeJSONMap(r, true)
		title, _ := body["title"].(string)
		msg, _ := body["body"].(string)
		if msg == "" {
			msg, _ = body["message"].(string)
		}
		image, _ := body["imageUrl"].(string)
		topic, _ := body["topic"].(string)
		if err := c.svc.PushTopicNotification(topic, title, msg, image); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "queued"})
		return
	}
	if len(parts) == 2 && parts[0] == "email" && parts[1] == "send" && r.Method == http.MethodPost {
		body, _ := DecodeJSONMap(r, true)
		to, _ := body["to"].(string)
		subject, _ := body["subject"].(string)
		msg, _ := body["body"].(string)
		if to == "" {
			to, _ = body["email"].(string)
		}
		if subject == "" {
			subject, _ = body["title"].(string)
		}
		if err := c.svc.SendAdminEmail(to, subject, msg); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "queued"})
		return
	}
	if len(parts) == 2 && parts[0] == "sms" && parts[1] == "send" && r.Method == http.MethodPost {
		body, _ := DecodeJSONMap(r, true)
		to, _ := body["phone"].(string)
		if to == "" {
			to, _ = body["to"].(string)
		}
		if to == "" {
			to, _ = body["mobile"].(string)
		}
		msg, _ := body["message"].(string)
		if msg == "" {
			msg, _ = body["body"].(string)
		}
		status, err := c.svc.QueueSMS(ctx, to, msg)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": status})
		return
	}
	if len(parts) == 1 && parts[0] == "run-expiry-check" && r.Method == http.MethodPost {
		WriteJSON(w, c.svc.RunExpiryCheck(ctx))
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *AdminOpsController) AdminActivityLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	action := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("action")))
	module := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("module")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, _ := c.svc.ListActivityLogs(r.Context(), limit, action, module, q)
	WriteJSON(w, rows)
}

func (c *AdminOpsController) AdminServiceLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	level := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("level")))
	serviceName := strings.TrimSpace(r.URL.Query().Get("service"))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := c.svc.ListServiceLogs(r.Context(), limit, level, serviceName, q)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, rows)
}

func (c *AdminOpsController) AdminAppErrorLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	app := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("app")))
	level := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("level")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	var id int64
	if rawID := r.URL.Query().Get("id"); rawID != "" {
		var err error
		id, err = strconv.ParseInt(rawID, 10, 64)
		if err != nil || id <= 0 {
			WriteErrorJSON(w, http.StatusBadRequest, "Invalid error log ID.")
			return
		}
	}
	summary := r.URL.Query().Get("view") == "summary"
	rows, err := c.svc.ListAppErrorLogs(r.Context(), limit, app, level, q, summary, id)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, rows)
}

func (c *AdminOpsController) RecordClientErrorLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, _ := DecodeJSONMap(r, true)
	uid := ExtractUserID(r, c.jwtSecret)
	if uid > 0 {
		body["userId"] = uid
	}
	body["ipAddress"] = ClientIPFromRequest(r)
	if _, ok := body["rawError"]; !ok {
		if msg, ok2 := body["message"].(string); ok2 {
			body["rawError"] = msg
		}
	}
	if _, ok := body["stackTrace"]; !ok {
		if st, ok2 := body["stack"].(string); ok2 {
			body["stackTrace"] = st
		}
	}
	c.svc.RecordAppErrorLog(r.Context(), body)
	WriteStatusJSON(w, http.StatusAccepted, map[string]interface{}{"status": "ok"})
}

func (c *AdminOpsController) AdminBackup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	path, _ := StripPrefixes(r.URL.Path, "api/v1/admin/backup", "api/admin/backup", "admin/backup")
	switch {
	case path == "list" && r.Method == http.MethodGet:
		rows, err := c.svc.ListBackups(ctx)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rows)
		return
	case path == "export" && r.Method == http.MethodPost:
		rec, err := c.svc.ExportBackup()
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rec)
		return
	case path == "migrations" && r.Method == http.MethodGet:
		rows, _ := c.svc.ListMigrations(ctx)
		WriteJSON(w, rows)
		return
	case strings.HasPrefix(path, "download/") && r.Method == http.MethodGet:
		filename, _ := url.PathUnescape(strings.TrimPrefix(path, "download/"))
		resp, localPath, err := c.svc.ResolveBackupDownload(ctx, filename)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		contentType := "application/octet-stream"
		if strings.HasSuffix(filename, ".json") {
			contentType = "application/json"
		} else if strings.HasSuffix(filename, ".gz") {
			contentType = "application/gzip"
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
		if resp != nil {
			defer resp.Body.Close()
			_, _ = io.Copy(w, resp.Body)
			return
		}
		http.ServeFile(w, r, localPath)
		return
	case path != "" && r.Method == http.MethodDelete:
		filename, _ := url.PathUnescape(path)
		if err := c.svc.DeleteBackup(ctx, filename); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "deleted", "filename": filename})
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *AdminOpsController) AdminOutbox(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	path, _ := StripPrefixes(r.URL.Path, "api/v1/admin/outbox", "api/admin/outbox", "admin/outbox")
	if path == "retry" && r.Method == http.MethodPost {
		retried, err := c.svc.RetryFailedOutboxEvents(ctx)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "ok", "retried": retried})
		return
	}
	if r.Method == http.MethodGet {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		rows, err := c.svc.ListOutboxEvents(ctx, r.URL.Query().Get("status"), limit)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rows)
		return
	}
	WriteErrorJSON(w, http.StatusNotFound, "not found")
}

func (c *AdminOpsController) AdminDRMRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr, _ := StripPrefixes(r.URL.Path, "api/v1/admin/drm/rules", "api/admin/drm/rules", "admin/drm/rules")
	if idStr == "" {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListDRMRules(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
				return
			}
			created, svcErr := c.svc.CreateDRMRule(ctx, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid drm rule id")
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
			return
		}
		if svcErr := c.svc.UpdateDRMRule(ctx, id, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.DeleteDRMRule(ctx, id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "deleted"})
	default:
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (c *AdminOpsController) AdminSecurityRoles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr, _ := StripPrefixes(r.URL.Path, "api/v1/admin/security/roles", "api/admin/security/roles", "admin/security/roles")
	if r.Method == http.MethodGet && idStr == "" {
		rows, _ := c.svc.ListSecurityRoles(ctx)
		WriteJSON(w, rows)
		return
	}
	if r.Method == http.MethodPost {
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		created, svcErr := c.svc.CreateSecurityRole(ctx, body)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteStatusJSON(w, http.StatusCreated, created)
		return
	}
	if (r.Method == http.MethodPut || r.Method == http.MethodPatch) && idStr != "" {
		id, _ := strconv.ParseInt(idStr, 10, 64)
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		_ = c.svc.UpdateSecurityRole(ctx, id, body)
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
		return
	}
	if r.Method == http.MethodDelete && idStr != "" {
		id, _ := strconv.ParseInt(idStr, 10, 64)
		_ = c.svc.DeleteSecurityRole(ctx, id)
		WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *AdminOpsController) AdminSecurityMatrix(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(c.svc.GetSecurityMatrix(r.Context())))
		return
	}
	if r.Method == http.MethodPut || r.Method == http.MethodPost {
		var body interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		c.svc.SaveSecurityMatrix(body)
		WriteJSON(w, map[string]interface{}{"status": "ok"})
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (c *AdminOpsController) AdminSecuritySettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(c.svc.GetSecuritySettings(r.Context())))
		return
	}
	if r.Method == http.MethodPut || r.Method == http.MethodPost {
		var body interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		c.svc.SaveSecuritySettings(body)
		WriteJSON(w, map[string]interface{}{"status": "ok"})
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (c *AdminOpsController) AdminProducerMFA(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		WriteJSON(w, map[string]bool{"required": c.svc.ProducerMFARequired(r.Context())})
	case http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		var body struct {
			Required *bool `json:"required"`
		}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Required == nil || decoder.Decode(new(any)) != io.EOF {
			WriteErrorJSON(w, http.StatusBadRequest, "Send required as true or false")
			return
		}
		if err := c.svc.SetProducerMFARequired(r.Context(), *body.Required, ExtractUserID(r, c.jwtSecret)); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]bool{"required": *body.Required})
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *AdminOpsController) AdminProducerAccountMFA(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue("userID"), 10, 64)
	if err != nil || userID <= 0 {
		WriteErrorJSON(w, http.StatusBadRequest, "Invalid Producer account ID")
		return
	}
	var policy service.ProducerAccountMFA
	switch r.Method {
	case http.MethodGet:
		policy, err = c.svc.ProducerAccountMFASettings(r.Context(), userID)
	case http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		var body struct {
			Mode string `json:"mode"`
		}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || decoder.Decode(new(any)) != io.EOF {
			WriteErrorJSON(w, http.StatusBadRequest, "Choose inherit, required, or disabled")
			return
		}
		policy, err = c.svc.SetProducerAccountMFA(r.Context(), userID, ExtractUserID(r, c.jwtSecret), body.Mode)
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, policy)
}

func (c *AdminOpsController) AdminSecurityAuditLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rows, _ := c.svc.ListSecurityAuditLogs(r.Context())
	WriteJSON(w, rows)
}

func (c *AdminOpsController) AdminOpsChat(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		resp, _ := c.svc.ListOpsChatMessages(r.Context(), strings.TrimSpace(r.URL.Query().Get("room")))
		WriteJSON(w, resp)
		return
	}
	if r.Method == http.MethodPost {
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
			return
		}
		room, _ := body["room"].(string)
		msg, _ := body["message"].(string)
		sender, _ := body["senderName"].(string)
		if strings.TrimSpace(sender) == "" {
			sender, _ = body["sender"].(string)
		}
		created, svcErr := c.svc.CreateOpsChatMessage(r.Context(), room, sender, msg)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteStatusJSON(w, http.StatusCreated, created)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (c *AdminOpsController) AdminPlatformOverview(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, c.svc.GetPlatformOverview(r.Context()))
}

func (c *AdminOpsController) AdminPlatformAdmins(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/platform/admins", "api/admin/platform/admins", "admin/platform/admins")
	if len(parts) == 0 && r.Method == http.MethodGet {
		rows, _ := c.svc.ListPlatformAdmins(ctx)
		WriteJSON(w, rows)
		return
	}
	if len(parts) == 0 && r.Method == http.MethodPost {
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		email, _ := body["email"].(string)
		fullName, _ := body["fullName"].(string)
		phone, _ := body["phoneNumber"].(string)
		password, _ := body["password"].(string)
		role, _ := body["role"].(string)
		created, svcErr := c.svc.CreatePlatformAdmin(ctx, email, password, fullName, phone, role)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteStatusJSON(w, http.StatusCreated, created)
		return
	}
	if len(parts) == 2 {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		action := parts[1]
		if action == "role" && (r.Method == http.MethodPut || r.Method == http.MethodPost) {
			body, _ := DecodeJSONMap(r, true)
			role, _ := body["role"].(string)
			if err := c.svc.AssignPlatformAdminRole(ctx, id, role); err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, map[string]interface{}{"status": "ok"})
			return
		}
		if action == "status" && r.Method == http.MethodPost {
			body, _ := DecodeJSONMap(r, true)
			status, _ := body["status"].(string)
			_ = c.svc.UpdatePlatformAdminStatus(ctx, id, status)
			WriteJSON(w, map[string]interface{}{"status": "ok"})
			return
		}
		if action == "reset-password" && r.Method == http.MethodPost {
			body, _ := DecodeJSONMap(r, true)
			pw, _ := body["newPassword"].(string)
			if err := c.svc.ResetPlatformAdminPassword(ctx, id, pw); err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, map[string]interface{}{"status": "ok"})
			return
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *AdminOpsController) AdminPlatformMaintenance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, _ := DecodeJSONMap(r, true)
	enabled, _ := body["enabled"].(bool)
	WriteJSON(w, c.svc.SetMaintenanceMode(r.Context(), enabled))
}

func (c *AdminOpsController) UserNotifications(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/notifications", "api/notifications", "notifications")

	if len(parts) == 1 && parts[0] == "preferences" && (r.Method == http.MethodGet || r.Method == http.MethodPut) {
		var update *service.PushPreferences
		if r.Method == http.MethodPut {
			var input struct {
				Releases   *bool
				Promotions *bool
			}
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Releases == nil || input.Promotions == nil {
				WriteErrorJSON(w, http.StatusBadRequest, "Provide both notification preferences.")
				return
			}
			update = &service.PushPreferences{Releases: *input.Releases, Promotions: *input.Promotions}
		}
		out, err := c.svc.ViewerPushPreferences(ctx, uid, update)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, out)
		return
	}
	if len(parts) == 1 && parts[0] == "reminders" && r.Method == http.MethodGet {
		rows, err := c.svc.ViewerReleaseReminders(ctx, uid)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rows)
		return
	}
	if len(parts) == 2 && parts[0] == "reminders" && (r.Method == http.MethodPut || r.Method == http.MethodDelete) {
		id, _ := strconv.ParseInt(parts[1], 10, 64)
		if err := c.svc.SetViewerReleaseReminder(ctx, uid, id, r.Method == http.MethodPut); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]bool{"enabled": r.Method == http.MethodPut})
		return
	}
	if len(parts) == 2 && (parts[1] == "open" || parts[1] == "received") && r.Method == http.MethodPost {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		if err := c.svc.RecordPushEvent(ctx, uid, id, parts[1]); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]bool{"ok": true})
		return
	}

	if len(parts) == 0 && r.Method == http.MethodGet {
		resp, err := c.svc.ListUserNotifications(ctx, uid)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}
	if len(parts) == 1 && parts[0] == "unread-count" && r.Method == http.MethodGet {
		resp, err := c.svc.ListUserNotifications(ctx, uid)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"unreadCount": resp["unreadCount"], "unread_count": resp["unread_count"], "count": resp["unreadCount"]})
		return
	}
	if len(parts) == 1 && (parts[0] == "read-all" || parts[0] == "mark-all-read") && r.Method == http.MethodPost {
		if err := c.svc.MarkAllUserNotificationsRead(ctx, uid); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "ok"})
		return
	}
	if len(parts) == 1 && parts[0] == "clear-all" && r.Method == http.MethodDelete {
		if err := c.svc.ClearUserNotifications(ctx, uid); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "ok"})
		return
	}
	if len(parts) >= 2 && parts[0] == "read" && r.Method == http.MethodPost {
		id, _ := strconv.ParseInt(parts[1], 10, 64)
		if err := c.svc.MarkUserNotificationRead(ctx, uid, id); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "ok", "id": id})
		return
	}
	if len(parts) >= 2 && parts[1] == "read" && r.Method == http.MethodPost {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		if err := c.svc.MarkUserNotificationRead(ctx, uid, id); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "ok", "id": id})
		return
	}
	if len(parts) == 1 && r.Method == http.MethodDelete {
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil && id > 0 {
			if svcErr := c.svc.MarkUserNotificationRead(ctx, uid, id); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"status": "ok", "id": id})
			return
		}
	}
	WriteErrorJSON(w, http.StatusNotFound, "not found")
}
