package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/backup"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/worker"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"github.com/maxxpixels/go-monolith/pkg/newrelic"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

var adminServiceStartedAt = time.Now().UTC()

const pushDisabledMessage = "Push notifications are disabled on the server. Check the push configuration."

// AdminOpsDomainService manages admin users, devices, marketing, notifications, backups, security RBAC, ops chat, and platform ops.
type AdminOpsDomainService struct {
	repo         repositories.AdminOpsRepository
	db           *gorm.DB
	cfg          *config.AppConfig
	fcm          *notification.FCMClient
	email        *notification.EmailSender
	async        *async.Dispatcher
	redis        *cache.Store
	httpClient   *http.Client
	newRelicLogs *newrelic.Logs
}

// NewAdminOpsDomainService creates an AdminOpsDomainService.
func NewAdminOpsDomainService(
	repo repositories.AdminOpsRepository,
	db *gorm.DB,
	cfg *config.AppConfig,
	fcm *notification.FCMClient,
	email *notification.EmailSender,
	asyncDispatcher *async.Dispatcher,
	redis *cache.Store,
) *AdminOpsDomainService {
	if repo != nil {
		repo.EnsureNotificationTables()
		repo.EnsureBackupTable()
		repo.EnsureSecurityTables()
		repo.EnsureOpsChatTable()
		repo.EnsureAppErrorLogsTable()
	}
	return &AdminOpsDomainService{
		repo:         repo,
		db:           db,
		cfg:          cfg,
		fcm:          fcm,
		email:        email,
		async:        asyncDispatcher,
		redis:        redis,
		httpClient:   &http.Client{Timeout: 30 * time.Second},
		newRelicLogs: newrelic.FromEnv(),
	}
}

func (s *AdminOpsDomainService) ListUsers(ctx context.Context, search string) (map[string]interface{}, error) {
	rows, err := s.repo.ListAdminUsers(ctx, search)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": rows, "items": rows, "total": len(rows)}, nil
}

func (s *AdminOpsDomainService) ListDevices(ctx context.Context, userID string) (map[string]interface{}, error) {
	rows, err := s.repo.ListAdminDevices(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": rows, "items": rows, "total": len(rows)}, nil
}

func (s *AdminOpsDomainService) ListMarketingAgents(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListMarketingAgents(ctx)
}

func (s *AdminOpsDomainService) CreateMarketingAgent(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	clean := repository.NormalizeSnakeBody(body, map[string]bool{
		"agent_code": true, "full_name": true, "mobile_number": true, "email": true,
		"aadhaar_number": true, "pan_number": true, "aadhaar_doc_url": true, "pan_doc_url": true,
		"status": true, "created_at": true, "updated_at": true,
	})
	return s.repo.CreateMarketingAgent(ctx, clean)
}

func (s *AdminOpsDomainService) ToggleMarketingAgent(ctx context.Context, id int64) (string, error) {
	return s.repo.ToggleMarketingAgentStatus(ctx, id)
}

func (s *AdminOpsDomainService) ListNotificationTemplates(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListNotificationTemplates(ctx)
}

func (s *AdminOpsDomainService) CreateNotificationTemplate(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	if (body["name"] == nil || body["name"] == "") && body["code"] != nil {
		body["name"] = body["code"]
	}
	clean := repository.NormalizeSnakeBody(body, map[string]bool{"code": true, "name": true, "title": true, "body": true, "channel": true, "days_before_expiry": true, "is_active": true, "created_at": true, "updated_at": true})
	return s.repo.CreateNotificationTemplate(ctx, clean)
}

func (s *AdminOpsDomainService) UpdateNotificationTemplate(ctx context.Context, id int64, body map[string]interface{}) error {
	if (body["name"] == nil || body["name"] == "") && body["code"] != nil {
		body["name"] = body["code"]
	}
	clean := repository.NormalizeSnakeBody(body, map[string]bool{"code": true, "name": true, "title": true, "body": true, "channel": true, "days_before_expiry": true, "is_active": true, "updated_at": true})
	return s.repo.UpdateNotificationTemplate(ctx, id, clean)
}

func (s *AdminOpsDomainService) DeleteNotificationTemplate(ctx context.Context, id int64) error {
	return s.repo.DeleteNotificationTemplate(ctx, id)
}

func (s *AdminOpsDomainService) ListNotificationHistory(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListNotificationHistory(ctx)
}

func (s *AdminOpsDomainService) PushUserNotification(ctx context.Context, uid int64, title, msg, image string) (int, error) {
	if uid <= 0 {
		return 0, BadRequestErr("A valid numeric user ID is required")
	}
	if strings.TrimSpace(title) == "" || strings.TrimSpace(msg) == "" {
		return 0, BadRequestErr("title and body required")
	}
	if s.fcm == nil || !s.fcm.Enabled() {
		return 0, ConflictErr(pushDisabledMessage)
	}
	tokens, err := s.repo.GetUserDeviceFCMTokens(ctx, uid)
	if err != nil {
		return 0, fmt.Errorf("look up push devices for user %d: %w", uid, err)
	}
	if len(tokens) == 0 {
		return 0, ConflictErr("This user has no active devices registered for push notifications.")
	}
	if !s.async.GoWithTimeout("push.user", 60*time.Second, func(bg context.Context) {
		sent, errs := 0, 0
		for _, t := range tokens {
			if _, err := s.fcm.SendToToken(bg, t, title, msg, image, nil); err != nil {
				errs++
			} else {
				sent++
			}
		}
		status := "sent"
		if sent == 0 {
			status = "failed"
		} else if errs > 0 {
			status = "partial"
		}
		historyCtx, cancel := context.WithTimeout(context.WithoutCancel(bg), 5*time.Second)
		defer cancel()
		s.repo.RecordNotificationHistory(historyCtx, "PUSH", fmt.Sprintf("user:%d", uid), title, msg, status, fmt.Sprintf("sent=%d errs=%d", sent, errs))
	}) {
		return 0, NewServiceError(http.StatusServiceUnavailable, "Notification queue is busy")
	}
	return len(tokens), nil
}

func normalizePushTopic(topic string) string {
	topic = strings.TrimSpace(topic)
	if topic == "" || strings.EqualFold(topic, "all") {
		return "all_users"
	}
	return topic
}

func (s *AdminOpsDomainService) PushTopicNotification(topic, title, msg, image string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(msg) == "" {
		return BadRequestErr("title and body required")
	}
	if s.fcm == nil || !s.fcm.Enabled() {
		return ConflictErr(pushDisabledMessage)
	}
	topic = normalizePushTopic(topic)
	if !s.async.Go("push.topic", func(bg context.Context) {
		id, err := s.fcm.SendToTopic(bg, topic, title, msg, image, nil)
		status, resp := "sent", id
		if err != nil {
			status, resp = "failed", err.Error()
		}
		historyCtx, cancel := context.WithTimeout(context.WithoutCancel(bg), 5*time.Second)
		defer cancel()
		s.repo.RecordNotificationHistory(historyCtx, "PUSH", "topic:"+topic, title, msg, status, resp)
	}) {
		return NewServiceError(http.StatusServiceUnavailable, "Notification queue is busy")
	}
	return nil
}

func (s *AdminOpsDomainService) SendAdminEmail(to, subject, msg string) error {
	if to == "" || msg == "" {
		return BadRequestErr("to and body required")
	}
	if subject == "" {
		subject = "MaxxPixels Notification"
	}
	s.async.Go("email.admin_send", func(bg context.Context) {
		err := s.email.Send(bg, to, subject, msg)
		status, resp := "sent", "ok"
		if err != nil {
			status, resp = "failed", err.Error()
		}
		s.repo.RecordNotificationHistory(bg, "EMAIL", to, subject, msg, status, resp)
	})
	return nil
}

func normalizeSMSPhone(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := strings.TrimLeft(b.String(), "0")
	if len(digits) == 10 {
		return "91" + digits
	}
	return digits
}

func (s *AdminOpsDomainService) dispatchMSG91(ctx context.Context, to, phone, msg, authKey, senderID, templateID string) {
	urlStr := "https://api.msg91.com/api/v2/sendsms"
	var payload map[string]interface{}
	if templateID != "" {
		urlStr = "https://control.msg91.com/api/v5/flow/"
		payload = map[string]interface{}{
			"template_id": templateID,
			"sender":      senderID,
			"short_url":   "0",
			"mobiles":     phone,
			"var1":        msg,
		}
	} else {
		payload = map[string]interface{}{
			"sender":  senderID,
			"route":   "4",
			"country": "91",
			"sms":     []map[string]interface{}{{"message": msg, "to": []string{phone}}},
		}
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, urlStr, strings.NewReader(string(b)))
	if err != nil {
		if s.repo != nil {
			s.repo.RecordNotificationHistory(ctx, "SMS", to, "SMS", msg, "failed", err.Error())
		}
		return
	}
	req.Header.Set("authkey", authKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	status, respText := "sent", "ok"
	if err != nil {
		status, respText = "failed", err.Error()
	} else {
		defer res.Body.Close()
		rawBody, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		respText = strings.TrimSpace(string(rawBody))
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			status = "failed"
		}
		if respText == "" {
			respText = fmt.Sprintf("HTTP %d", res.StatusCode)
		}
	}
	if s.repo != nil {
		s.repo.RecordNotificationHistory(ctx, "SMS", to, "SMS", msg, status, respText)
	}
}

func (s *AdminOpsDomainService) QueueSMS(ctx context.Context, to, msg string) (string, error) {
	to = strings.TrimSpace(to)
	msg = strings.TrimSpace(msg)
	if to == "" || msg == "" {
		return "", BadRequestErr("phone and message required")
	}
	authKey := strings.TrimSpace(os.Getenv("MSG91_AUTH_KEY"))
	if authKey == "" && s.cfg != nil {
		authKey = strings.TrimSpace(s.cfg.MSG91AuthKey)
	}
	templateID := strings.TrimSpace(os.Getenv("MSG91_TEMPLATE_ID"))
	if templateID == "" && s.cfg != nil {
		templateID = strings.TrimSpace(s.cfg.MSG91TemplateID)
	}
	senderID := strings.TrimSpace(os.Getenv("MSG91_SENDER_ID"))
	if senderID == "" {
		senderID = "MAXXPX"
	}
	if authKey == "" {
		if s.repo != nil {
			s.repo.RecordNotificationHistory(ctx, "SMS", to, "SMS", msg, "unconfigured", "MSG91_AUTH_KEY not configured")
		}
		return "unconfigured", nil
	}
	phone := normalizeSMSPhone(to)
	if phone == "" {
		return "", BadRequestErr("invalid phone number")
	}
	if s.async != nil {
		s.async.Go("sms.admin_send", func(bg context.Context) {
			s.dispatchMSG91(bg, to, phone, msg, authKey, senderID, templateID)
		})
		return "queued", nil
	}
	s.dispatchMSG91(ctx, to, phone, msg, authKey, senderID, templateID)
	return "sent", nil
}

func (s *AdminOpsDomainService) RunExpiryCheck(ctx context.Context) map[string]interface{} {
	rows, _ := s.repo.ListExpiringSubscriptions(ctx)
	sent := 0
	pubURL := ""
	if s.cfg != nil {
		pubURL = strings.TrimRight(s.cfg.PublicBaseURL, "/")
	}
	renewURL := pubURL + "/subscription"
	for _, n := range rows {
		email, _ := n["email"].(string)
		if strings.TrimSpace(email) == "" {
			continue
		}
		name, _ := n["fullName"].(string)
		endDate := fmt.Sprintf("%v", repository.FirstNonNil(n["currentEndAt"], n["endDate"]))
		subject, body := notification.SubscriptionExpiryEmail(name, endDate, renewURL)
		if err := s.email.Send(ctx, email, subject, body); err == nil {
			sent++
			s.repo.RecordNotificationHistory(ctx, "EMAIL", email, subject, "Subscription expiry reminder", "sent", "ok")
		} else {
			s.repo.RecordNotificationHistory(ctx, "EMAIL", email, subject, "Subscription expiry reminder", "failed", err.Error())
		}
	}
	return map[string]interface{}{"status": "ok", "sent": sent, "checked": len(rows)}
}

func (s *AdminOpsDomainService) ListActivityLogs(ctx context.Context, limit int, action, module, q string) ([]map[string]interface{}, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	return s.repo.ListActivityLogs(ctx, limit, action, module, q)
}

func (s *AdminOpsDomainService) ListServiceLogs(ctx context.Context, limit int, level, service, q string) ([]map[string]interface{}, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if s.repo == nil {
		return []map[string]interface{}{}, nil
	}
	return s.repo.ListServiceLogs(ctx, limit, level, service, q)
}

func truncateStr(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

// RecordAppErrorLog normalizes and persists a server or client error log into app_error_logs.
func (s *AdminOpsDomainService) RecordAppErrorLog(ctx context.Context, input map[string]interface{}) {
	s.recordAppErrorLog(ctx, input, false)
}

// RecordServerErrorLog is reserved for internally captured Go failures.
func (s *AdminOpsDomainService) RecordServerErrorLog(ctx context.Context, input map[string]interface{}) {
	s.recordAppErrorLog(ctx, input, true)
}

func (s *AdminOpsDomainService) recordAppErrorLog(ctx context.Context, input map[string]interface{}, server bool) {
	if s == nil || s.repo == nil || input == nil {
		return
	}
	app := strings.ToUpper(strings.TrimSpace(fmt.Sprintf("%v", input["app"])))
	switch app {
	case "API", "WEB", "MOBILE", "PRODUCER", "ADMIN":
	default:
		app = "API"
	}
	level := strings.ToUpper(strings.TrimSpace(fmt.Sprintf("%v", input["level"])))
	switch level {
	case "INFO", "WARN", "ERROR":
	default:
		level = "ERROR"
	}
	extraJSON := ""
	if ex, ok := input["extra"]; ok && ex != nil {
		if b, err := json.Marshal(ex); err == nil {
			extraJSON = truncateStr(string(b), 4000)
		}
	} else if exStr, ok := input["extraJson"].(string); ok {
		extraJSON = truncateStr(exStr, 4000)
	}
	strField := func(k string, maxLen int) string {
		if v, ok := input[k].(string); ok {
			return truncateStr(v, maxLen)
		}
		return ""
	}
	row := map[string]interface{}{
		"app":          app,
		"level":        level,
		"reference_id": strField("referenceId", 32),
		"method":       strings.ToUpper(strField("method", 16)),
		"path":         strField("path", 500),
		"status_code":  repository.ToInt64(input["statusCode"]),
		"user_id":      repository.ToInt64(input["userId"]),
		"user_email":   strField("userEmail", 255),
		"ip_address":   strField("ipAddress", 100),
		"message":      strField("message", 2000),
		"raw_error":    strField("rawError", 4000),
		"stack_trace":  strField("stackTrace", 8000),
		"extra_json":   extraJSON,
		"created_at":   time.Now().UTC(),
	}
	_ = s.repo.InsertAppErrorLog(ctx, row)
	// Dual-write during migration. Never send unconstrained client/error payloads.
	if s.newRelicLogs != nil && s.async != nil {
		event := newrelic.NewErrorLog(app, level, strings.ToUpper(strField("method", 16)), repository.ToInt64(input["statusCode"]))
		if server {
			event = event.WithServerDiagnostic(strField("referenceId", 32), strField("message", 2000), strField("rawError", 4000))
		}
		s.async.GoWithTimeout("new-relic-error-log", 3*time.Second, func(bg context.Context) {
			if err := s.newRelicLogs.Send(bg, event); err != nil {
				slog.Warn("New Relic error log delivery failed", "error", err)
			}
		})
	}
}

func (s *AdminOpsDomainService) ListAppErrorLogs(ctx context.Context, limit int, app, level, q string, summary bool, id int64) ([]map[string]interface{}, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if s.repo == nil {
		return []map[string]interface{}{}, nil
	}
	return s.repo.ListAppErrorLogs(ctx, limit, app, level, q, summary, id)
}

func (s *AdminOpsDomainService) ListBackups(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListBackups(ctx)
}

func (s *AdminOpsDomainService) ExportBackup() (interface{}, error) {
	return worker.RunDBBackup(s.db, s.cfg, "manual")
}

func (s *AdminOpsDomainService) ListMigrations(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListMigrations(ctx)
}

// ResolveBackupDownload returns either an open HTTP response body from Bunny Storage or a local file path.
func (s *AdminOpsDomainService) ResolveBackupDownload(ctx context.Context, filename string) (remoteResp *http.Response, localPath string, err error) {
	if filename == "" || strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		return nil, "", BadRequestErr("invalid filename")
	}
	base := strings.TrimSuffix(filename, ".json")
	if backup.IsArchiveName(base) {
		storage, _ := s.repo.GetBackupLocation(ctx, base)
		if storage == "" {
			return nil, "", NotFoundErr("backup not found")
		}
		path := filepath.Join(backup.Directory(), filename)
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			return nil, path, nil
		}
		if storage == "bunny-private" && s.cfg != nil {
			bunny, err := backup.BunnyFromEnvironment(s.cfg.BunnyStorageZoneName)
			if err == nil && bunny != nil {
				resp, err := bunny.Download(ctx, filename)
				if err == nil {
					return resp, "", nil
				}
			}
			return nil, "", NewServiceError(http.StatusBadGateway, "Encrypted backup storage is unavailable")
		}
		return nil, "", NotFoundErr("backup not found")
	}
	storage, p := s.repo.GetBackupLocation(ctx, filename)
	if storage == "bunny" && p != "" && s.cfg != nil && s.cfg.BunnyStorageZoneName != "" && s.cfg.BunnyStorageZonePass != "" {
		upURL := fmt.Sprintf("https://storage.bunnycdn.com/%s/%s", s.cfg.BunnyStorageZoneName, p)
		req, rErr := http.NewRequestWithContext(ctx, http.MethodGet, upURL, nil)
		if rErr != nil {
			return nil, "", NewServiceError(502, "upstream error")
		}
		req.Header.Set("AccessKey", s.cfg.BunnyStorageZonePass)
		resp, dErr := s.httpClient.Do(req)
		if dErr != nil {
			return nil, "", NewServiceError(502, "upstream error")
		}
		if resp.StatusCode >= 300 {
			resp.Body.Close()
			return nil, "", NotFoundErr("backup not found")
		}
		return resp, "", nil
	}
	lp := filepath.Join("/app/data/backups", filename)
	if p != "" && storage == "local" {
		lp = p
	}
	if _, statErr := os.Stat(lp); statErr != nil {
		return nil, "", NotFoundErr("backup not found")
	}
	return nil, lp, nil
}

func (s *AdminOpsDomainService) DeleteBackup(ctx context.Context, filename string) error {
	if filename == "" || strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		return BadRequestErr("invalid filename")
	}
	if backup.IsArchiveName(strings.TrimSuffix(filename, ".json")) {
		return ForbiddenErr("Encrypted recovery archives are managed by backup retention policy")
	}
	storage, p := s.repo.GetBackupLocation(ctx, filename)
	if storage == "bunny" && p != "" && s.cfg != nil && s.cfg.BunnyStorageZoneName != "" && s.cfg.BunnyStorageZonePass != "" {
		upURL := fmt.Sprintf("https://storage.bunnycdn.com/%s/%s", s.cfg.BunnyStorageZoneName, p)
		if req, err := http.NewRequestWithContext(ctx, http.MethodDelete, upURL, nil); err == nil {
			req.Header.Set("AccessKey", s.cfg.BunnyStorageZonePass)
			if resp, err := s.httpClient.Do(req); err == nil {
				resp.Body.Close()
			}
		}
	}
	if p != "" {
		_ = os.Remove(p)
	}
	_ = os.Remove(filepath.Join("/app/data/backups", filename))
	s.repo.DeleteBackupRecord(ctx, filename)
	return nil
}

func (s *AdminOpsDomainService) ListSecurityRoles(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListSecurityRoles(ctx)
}

func (s *AdminOpsDomainService) CreateSecurityRole(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	row, err := s.repo.CreateSecurityRole(ctx, body)
	if err == nil {
		s.async.Go("security.audit", func(context.Context) {
			s.repo.LogSecurityAudit("ROLE_CREATE", fmt.Sprintf("Created role %v", body["code"]))
		})
	}
	return row, err
}

func (s *AdminOpsDomainService) UpdateSecurityRole(ctx context.Context, id int64, body map[string]interface{}) error {
	if err := s.repo.UpdateSecurityRole(ctx, id, body); err != nil {
		return err
	}
	s.async.Go("security.audit", func(context.Context) {
		s.repo.LogSecurityAudit("ROLE_UPDATE", fmt.Sprintf("Updated role id=%d", id))
	})
	return nil
}

func (s *AdminOpsDomainService) DeleteSecurityRole(ctx context.Context, id int64) error {
	if err := s.repo.DeleteSecurityRole(ctx, id); err != nil {
		return err
	}
	s.async.Go("security.audit", func(context.Context) {
		s.repo.LogSecurityAudit("ROLE_DELETE", fmt.Sprintf("Deleted role id=%d", id))
	})
	return nil
}

func (s *AdminOpsDomainService) GetSecurityMatrix(ctx context.Context) string {
	return s.repo.GetSecurityMatrixJSON(ctx)
}

func (s *AdminOpsDomainService) SaveSecurityMatrix(body interface{}) {
	b, _ := json.Marshal(body)
	s.repo.SaveSecurityMatrixJSON(string(b))
	s.async.Go("security.audit", func(context.Context) {
		s.repo.LogSecurityAudit("MATRIX_UPDATE", "Updated RBAC permission matrix")
	})
}

func (s *AdminOpsDomainService) GetSecuritySettings(ctx context.Context) string {
	return s.repo.GetSecuritySettingsJSON(ctx)
}

func (s *AdminOpsDomainService) SaveSecuritySettings(body interface{}) {
	b, _ := json.Marshal(body)
	s.repo.SaveSecuritySettingsJSON(string(b))
	s.async.Go("security.audit", func(context.Context) {
		s.repo.LogSecurityAudit("SECURITY_SETTINGS_UPDATE", "Updated security and MFA policies")
	})
}

func (s *AdminOpsDomainService) ProducerMFARequired(ctx context.Context) bool {
	return loadSecurityPolicy(ctx, s.db, 0).EnforceMFAProducer
}

func (s *AdminOpsDomainService) SetProducerMFARequired(ctx context.Context, required bool, actorID int64) error {
	err := s.db.WithContext(ctx).Exec(`
		INSERT INTO security_policies (id, data, updated_at)
		VALUES (1, jsonb_build_object('enforceMfaProducer', ?::boolean), NOW())
		ON CONFLICT (id) DO UPDATE SET data =
			(CASE WHEN jsonb_typeof(security_policies.data) = 'object' THEN security_policies.data ELSE '{}'::jsonb END)
			|| EXCLUDED.data, updated_at = NOW()`, required).Error
	if err != nil {
		return err
	}
	s.async.Go("security.audit", func(context.Context) {
		s.repo.LogSecurityAudit("PRODUCER_MFA_UPDATE", fmt.Sprintf("Producer MFA required=%t by user %d", required, actorID))
	})
	return nil
}

type ProducerAccountMFA struct {
	Mode     string `json:"mode"`
	Required bool   `json:"required"`
	Editable bool   `json:"editable"`
}

func (s *AdminOpsDomainService) ProducerAccountMFASettings(ctx context.Context, userID int64) (ProducerAccountMFA, error) {
	roles, err := getUserRoles(ctx, s.db, userID)
	if err != nil {
		return ProducerAccountMFA{}, err
	}
	if !slices.ContainsFunc(roles, httpx.ProducerPortalRole) {
		return ProducerAccountMFA{}, NotFoundErr("Producer account not found")
	}
	policy := loadSecurityPolicy(ctx, s.db, userID)
	mode := "inherit"
	if policy.producerMFAOverride != nil {
		mode = "required"
		if !*policy.producerMFAOverride {
			mode = "disabled"
		}
	}
	return ProducerAccountMFA{Mode: mode, Required: !policy.AllowsProducerPassword(roles), Editable: httpx.IsProducerOnlyPortalAccount(roles)}, nil
}

func (s *AdminOpsDomainService) SetProducerAccountMFA(ctx context.Context, userID, actorID int64, mode string) (ProducerAccountMFA, error) {
	var required *bool
	switch mode {
	case "inherit":
	case "required", "disabled":
		value := mode == "required"
		required = &value
	default:
		return ProducerAccountMFA{}, BadRequestErr("Choose inherit, required, or disabled")
	}
	current, err := s.ProducerAccountMFASettings(ctx, userID)
	if err != nil {
		return ProducerAccountMFA{}, err
	}
	if !current.Editable {
		return ProducerAccountMFA{}, ForbiddenErr("This account must use Google Authenticator")
	}
	if current.Mode == mode {
		return current, nil
	}
	key := strconv.FormatInt(userID, 10)
	update, err := json.Marshal(map[string]*bool{key: required})
	if err != nil {
		return ProducerAccountMFA{}, err
	}
	err = s.db.WithContext(ctx).Exec(`
		INSERT INTO security_policies (id, data, updated_at)
		VALUES (1, jsonb_build_object('producerMfaOverrides', jsonb_strip_nulls(?::jsonb)), NOW())
		ON CONFLICT (id) DO UPDATE SET data = jsonb_set(
			CASE WHEN jsonb_typeof(security_policies.data) = 'object' THEN security_policies.data ELSE '{}'::jsonb END,
			'{producerMfaOverrides}', jsonb_strip_nulls(
				(CASE WHEN jsonb_typeof(security_policies.data->'producerMfaOverrides') = 'object'
					THEN security_policies.data->'producerMfaOverrides' ELSE '{}'::jsonb END) || ?::jsonb
			)), updated_at = NOW()`, string(update), string(update)).Error
	if err != nil {
		return ProducerAccountMFA{}, err
	}
	s.async.Go("security.audit", func(context.Context) {
		s.repo.LogSecurityAudit("PRODUCER_MFA_OVERRIDE", fmt.Sprintf("Producer account %d MFA mode=%s by user %d", userID, mode, actorID))
	})
	return s.ProducerAccountMFASettings(ctx, userID)
}

func (s *AdminOpsDomainService) ListSecurityAuditLogs(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListSecurityAuditLogs(ctx)
}

func (s *AdminOpsDomainService) ListOpsChatMessages(ctx context.Context, room string) (map[string]interface{}, error) {
	rows, err := s.repo.ListOpsChatMessages(ctx, room)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"messages": rows, "data": rows}, nil
}

func (s *AdminOpsDomainService) CreateOpsChatMessage(ctx context.Context, room, sender, msg string) (map[string]interface{}, error) {
	if room == "" {
		room = "general"
	}
	if sender == "" {
		sender = "admin"
	}
	if strings.TrimSpace(msg) == "" {
		return nil, BadRequestErr("message required")
	}
	return s.repo.CreateOpsChatMessage(ctx, room, sender, msg)
}

// GetPlatformOverview probes DB and Redis concurrently via errgroup and builds runtime telemetry.
func (s *AdminOpsDomainService) GetPlatformOverview(ctx context.Context) map[string]interface{} {
	var (
		dbOK                                                                                               bool
		dbLatency, openConns, inUse, adminCount, backupsCount, migrationsCount, pending, failed, e1h, e24h int64
		maintOn                                                                                            bool
		redisStatus, redisMeta                                                                             string
		redisLatency                                                                                       int64
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		dbOK, dbLatency, openConns, inUse, adminCount, backupsCount, migrationsCount, pending, failed, e1h, e24h, maintOn = s.repo.GetPlatformStats(gctx)
		return nil
	})
	g.Go(func() error {
		redisStatus, redisLatency, redisMeta = probeRedis(gctx, s.redis)
		return nil
	})
	_ = g.Wait()

	dbStatus := "UP"
	if !dbOK {
		dbStatus = "DOWN"
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	pgMeta := fmt.Sprintf("open=%d inUse=%d", openConns, inUse)
	services := []map[string]interface{}{
		{"name": "Go Monolith API", "status": "UP", "latencyMs": dbLatency, "meta": "HTTP server", "detail": "HTTP server", "type": "api"},
		{"name": "PostgreSQL", "status": dbStatus, "latencyMs": dbLatency, "meta": pgMeta, "detail": pgMeta, "type": "db"},
		{"name": "Redis", "status": redisStatus, "latencyMs": redisLatency, "meta": redisMeta, "detail": redisMeta, "type": "cache"},
		{"name": "Backup Worker", "status": "UP", "latencyMs": 0, "meta": "daily 01:00 AM", "detail": "daily 01:00 AM", "type": "worker"},
		{"name": "Scheduled Publish Worker", "status": "UP", "latencyMs": 0, "meta": "30s interval", "detail": "30s interval", "type": "worker"},
	}
	servicesUp := 0
	for _, sv := range services {
		if sv["status"] == "UP" || sv["status"] == "Healthy" {
			servicesUp++
		}
	}
	uptimeSecs := int64(time.Since(adminServiceStartedAt).Seconds())
	return map[string]interface{}{
		"summary": map[string]interface{}{
			"servicesUp": servicesUp, "servicesTotal": len(services), "adminStaffCount": adminCount,
			"errorsLast1h": e1h, "errorsLast24h": e24h,
			"outboxFailed": failed, "outboxPending": pending,
			"backupsCount": backupsCount, "migrationsCount": migrationsCount, "maintenanceMode": maintOn,
		},
		"services": services,
		"database": map[string]interface{}{"status": dbStatus, "openConnections": openConns, "inUse": inUse, "latencyMs": dbLatency},
		"redis":    map[string]interface{}{"status": redisStatus, "latencyMs": redisLatency},
		"runtime":  map[string]interface{}{"goroutines": runtime.NumGoroutine(), "allocMB": math.Round(float64(mem.Alloc)/(1024*1024)*100) / 100, "uptimeSeconds": uptimeSecs},
	}
}

func (s *AdminOpsDomainService) ListPlatformAdmins(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListPlatformAdmins(ctx)
}

func (s *AdminOpsDomainService) CreatePlatformAdmin(ctx context.Context, email, password, fullName, phone, role string) (map[string]interface{}, error) {
	if role == "" {
		role = "ROLE_ADMIN"
	}
	if email == "" || password == "" {
		return nil, BadRequestErr("email and password required")
	}
	hash, err := portalPasswordHash(password)
	if err != nil {
		return nil, err
	}
	uid, err := s.repo.CreatePlatformAdmin(ctx, email, string(hash), fullName, phone, role, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"id": uid, "email": email, "status": "created"}, nil
}

func (s *AdminOpsDomainService) AssignPlatformAdminRole(ctx context.Context, id int64, role string) error {
	if role == "" {
		return BadRequestErr("role required")
	}
	return s.repo.AssignPlatformAdminRole(ctx, id, role)
}

func (s *AdminOpsDomainService) UpdatePlatformAdminStatus(ctx context.Context, id int64, status string) error {
	if status == "" {
		status = "ACTIVE"
	}
	return s.repo.UpdatePlatformAdminStatus(ctx, id, status)
}

func (s *AdminOpsDomainService) ResetPlatformAdminPassword(ctx context.Context, id int64, pw string) error {
	hash, err := portalPasswordHash(pw)
	if err != nil {
		return err
	}
	return s.repo.UpdatePlatformAdminPassword(ctx, id, string(hash))
}

func (s *AdminOpsDomainService) SetMaintenanceMode(ctx context.Context, enabled bool) map[string]interface{} {
	_ = s.repo.SetMaintenanceMode(ctx, enabled)
	return map[string]interface{}{"status": "ok", "maintenanceMode": enabled}
}

func (s *AdminOpsDomainService) UpdateAdminUserStatus(ctx context.Context, id int64, status string) (map[string]interface{}, error) {
	if id <= 0 {
		return nil, BadRequestErr("invalid user id")
	}
	if strings.TrimSpace(status) == "" {
		status = "ACTIVE"
	}
	if err := s.repo.UpdateAdminUserStatus(ctx, id, status, time.Now().UTC()); err != nil {
		return nil, err
	}
	return map[string]interface{}{"id": id, "status": strings.ToUpper(strings.TrimSpace(status))}, nil
}

func (s *AdminOpsDomainService) RevokeAdminUserDevices(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, BadRequestErr("invalid user id")
	}
	if err := s.repo.RevokeAdminUserDevices(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundErr("User not found")
		}
		return nil, err
	}
	return map[string]interface{}{"status": "ok", "userId": userID}, nil
}

func (s *AdminOpsDomainService) ResetAdminUserPassword(ctx context.Context, userID int64, newPw string) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, BadRequestErr("invalid user id")
	}
	pw := strings.TrimSpace(newPw)
	if pw == "" {
		pw = rand.Text()
	}
	if len(pw) < 6 {
		return nil, BadRequestErr("password too short")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return nil, BadRequestErr("password must be at most 72 bytes")
	}
	email, err := s.repo.ResetAdminUserPassword(ctx, userID, string(hash), time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"status": "ok", "id": userID, "email": email, "newPassword": pw}, nil
}

func (s *AdminOpsDomainService) RevokeDeviceByID(ctx context.Context, id int64) error {
	if id <= 0 {
		return BadRequestErr("invalid device id")
	}
	return s.repo.RevokeDeviceByID(ctx, id)
}

func (s *AdminOpsDomainService) ListMarketingAgentMembers(ctx context.Context, agentID int64) ([]map[string]interface{}, error) {
	return s.repo.ListMarketingAgentMembers(ctx, agentID)
}

func (s *AdminOpsDomainService) ListUserNotifications(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, unread, err := s.repo.ListUserNotifications(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"status": 200, "data": rows, "result": rows, "notifications": rows, "unreadCount": unread, "unread_count": unread,
	}, nil
}

func (s *AdminOpsDomainService) MarkUserNotificationRead(ctx context.Context, userID, notifID int64) error {
	if userID <= 0 {
		return UnauthorizedErr("unauthorized")
	}
	return s.repo.MarkUserNotificationRead(ctx, userID, notifID)
}

func (s *AdminOpsDomainService) MarkAllUserNotificationsRead(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return UnauthorizedErr("unauthorized")
	}
	return s.repo.MarkAllUserNotificationsRead(ctx, userID)
}

func (s *AdminOpsDomainService) ClearUserNotifications(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return UnauthorizedErr("unauthorized")
	}
	return s.repo.ClearUserNotifications(ctx, userID)
}

func (s *AdminOpsDomainService) ListOutboxEvents(ctx context.Context, status string, limit int) ([]map[string]interface{}, error) {
	return s.repo.ListOutboxEvents(ctx, status, limit)
}

func (s *AdminOpsDomainService) RetryFailedOutboxEvents(ctx context.Context) (int64, error) {
	return s.repo.RetryFailedOutboxEvents(ctx)
}

func (s *AdminOpsDomainService) ListDRMRules(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListDRMRules(ctx)
}

func (s *AdminOpsDomainService) CreateDRMRule(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	clean := repository.NormalizeSnakeBody(body, map[string]bool{
		"name": true, "widevine_enabled": true, "fairplay_enabled": true, "playready_enabled": true,
		"watermark_enabled": true, "hdcp_required": true, "license_server_url": true, "is_active": true,
	})
	return s.repo.CreateDRMRule(ctx, clean)
}

func (s *AdminOpsDomainService) UpdateDRMRule(ctx context.Context, id int64, body map[string]interface{}) error {
	clean := repository.NormalizeSnakeBody(body, map[string]bool{
		"name": true, "widevine_enabled": true, "fairplay_enabled": true, "playready_enabled": true,
		"watermark_enabled": true, "hdcp_required": true, "license_server_url": true, "is_active": true,
	})
	return s.repo.UpdateDRMRule(ctx, id, clean)
}

func (s *AdminOpsDomainService) DeleteDRMRule(ctx context.Context, id int64) error {
	return s.repo.DeleteDRMRule(ctx, id)
}
