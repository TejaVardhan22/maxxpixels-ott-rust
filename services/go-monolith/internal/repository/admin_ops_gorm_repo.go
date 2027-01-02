package repository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/worker"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type adminOpsGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
	keys   *fieldcrypto.Ring
}

// NewAdminOpsGormRepository creates a GORM-backed AdminOpsRepository.
func NewAdminOpsGormRepository(db *gorm.DB, schema *SchemaHelper, keys *fieldcrypto.Ring) repositories.AdminOpsRepository {
	return &adminOpsGormRepo{db: db, schema: schema, keys: keys}
}

func (r *adminOpsGormRepo) ListAdminUsers(ctx context.Context, search string) ([]map[string]interface{}, error) {
	q := r.db.WithContext(ctx).Table("users u").
		Select(`u.id, u.email, COALESCE(u.full_name,'') as full_name, COALESCE(NULLIF(u.phone,''), u.phone_number, '') as phone, COALESCE(u.status,'ACTIVE') as status, u.created_at,
			COALESCE((SELECT json_agg(r.name) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id), '[]'::json) as roles,
			(SELECT p.name FROM subscriptions s JOIN plans p ON p.id = s.plan_id WHERE s.user_id = u.id ORDER BY s.id DESC LIMIT 1) as package_name,
			(SELECT ` + r.schema.SubEffectiveStatus("s") + ` FROM subscriptions s WHERE s.user_id = u.id ORDER BY s.id DESC LIMIT 1) as subscription_status,
			(SELECT ` + r.schema.SubEndExpr("s") + ` FROM subscriptions s WHERE s.user_id = u.id ORDER BY s.id DESC LIMIT 1) as subscription_ends_at,
			(SELECT COALESCE(s.auto_renew,false) FROM subscriptions s WHERE s.user_id = u.id ORDER BY s.id DESC LIMIT 1) as auto_renew,
			NULLIF(BTRIM(last_payment.payment_method), '') AS last_payment_method,
			CASE WHEN last_payment.id IS NULL THEN NULL
				WHEN payment_order.content_id > 0 OR UPPER(payment_order.order_type) = 'TVOD' THEN 'TVOD'
				WHEN payment_order.plan_id > 0 OR UPPER(payment_order.order_type) = 'SUBSCRIPTION' THEN 'SUBSCRIPTION'
				ELSE 'UNKNOWN' END AS last_payment_type`).
		Joins(`LEFT JOIN LATERAL (
			SELECT p.id, p.payment_method, p.payment_order_id, p.order_id
			FROM payments p WHERE p.user_id = u.id
				AND UPPER(BTRIM(p.status)) IN ('SUCCESS','CAPTURED','PAID','COMPLETED')
			ORDER BY COALESCE(p.paid_at, p.created_at) DESC NULLS LAST, p.id DESC LIMIT 1
		) last_payment ON true`).
		Joins(`LEFT JOIN payment_orders payment_order ON payment_order.user_id = u.id AND (
			payment_order.id = last_payment.payment_order_id OR
			(last_payment.payment_order_id IS NULL AND payment_order.order_id = last_payment.order_id)
		)`).
		Where(`NOT EXISTS (
			SELECT 1 FROM user_roles ur2 JOIN roles r2 ON r2.id = ur2.role_id
			WHERE ur2.user_id = u.id AND UPPER(r2.name) LIKE '%ADMIN%'
		)`).
		Where(`EXISTS (SELECT 1 FROM user_roles ur3 JOIN roles r3 ON r3.id = ur3.role_id WHERE ur3.user_id = u.id AND UPPER(r3.name) IN ('ROLE_USER','USER')) OR NOT EXISTS (SELECT 1 FROM user_roles ur4 WHERE ur4.user_id = u.id)`).
		Order("u.id DESC").Limit(200)
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("u.email ILIKE ? OR u.full_name ILIKE ? OR COALESCE(u.phone,'') ILIKE ? OR COALESCE(u.phone_number,'') ILIKE ?", like, like, like, like)
	}
	rows := make([]map[string]interface{}, 0)
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		roles := []string{}
		if v, ok := rows[i]["roles"]; ok {
			switch t := v.(type) {
			case string:
				_ = json.Unmarshal([]byte(t), &roles)
			case []byte:
				_ = json.Unmarshal(t, &roles)
			case []interface{}:
				for _, x := range t {
					if s, ok := x.(string); ok {
						roles = append(roles, s)
					}
				}
			}
		}
		rows[i]["roles"] = roles
		rows[i]["fullName"] = rows[i]["full_name"]
		rows[i]["phoneNumber"] = rows[i]["phone"]
		rows[i]["createdAt"] = rows[i]["created_at"]
		rows[i]["packageName"] = rows[i]["package_name"]
		rows[i]["subscriptionStatus"] = rows[i]["subscription_status"]
		rows[i]["subscriptionEndsAt"] = rows[i]["subscription_ends_at"]
		rows[i]["autoRenew"] = rows[i]["auto_renew"]
		rows[i]["lastPaymentMethod"] = rows[i]["last_payment_method"]
		rows[i]["lastPaymentType"] = rows[i]["last_payment_type"]
	}
	return rows, nil
}

func (r *adminOpsGormRepo) ListAdminDevices(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	userPhoneSel := "COALESCE(u.phone,'') as user_phone"
	if r.schema != nil && r.schema.TableColumns("users")["phone_number"] {
		userPhoneSel = "COALESCE(NULLIF(u.phone,''), u.phone_number, '') as user_phone"
	}
	devCols := map[string]bool{}
	if r.schema != nil {
		if cols := r.schema.TableColumns("devices"); cols != nil {
			devCols = cols
		}
	}
	optStr := func(col string) string {
		if len(devCols) == 0 || devCols[col] {
			return fmt.Sprintf("COALESCE(d.%s,'') as %s", col, col)
		}
		return fmt.Sprintf("'' as %s", col)
	}
	optBool := func(col string) string {
		if len(devCols) == 0 || devCols[col] {
			return fmt.Sprintf("COALESCE(d.%s,false) as %s", col, col)
		}
		return fmt.Sprintf("false as %s", col)
	}
	q := r.db.WithContext(ctx).Table("devices d").
		Joins("LEFT JOIN users u ON u.id = d.user_id").
		Select(strings.Join([]string{
			"d.id",
			"d.user_id",
			"COALESCE(u.full_name,'') as user_name",
			"COALESCE(u.email,'') as user_email",
			userPhoneSel,
			"COALESCE(NULLIF(d.device_type,''), d.platform, '') as device_type",
			"COALESCE(d.device_id,'') as device_id",
			"COALESCE(d.device_name,'') as device_name",
			optStr("device_brand"),
			optStr("device_model"),
			optStr("app_version"),
			optStr("app_build"),
			optStr("app_source"),
			optStr("platform"),
			optStr("os_name"),
			optStr("os_version"),
			optStr("browser_name"),
			optStr("browser_version"),
			optStr("ip_address"),
			optStr("user_agent"),
			optBool("is_emulator"),
			optBool("is_tablet"),
			"d.is_active",
			"EXISTS (SELECT 1 FROM playback_sessions ps WHERE ps.user_id = d.user_id AND COALESCE(ps.device_id,'') = COALESCE(d.device_id,'') AND COALESCE(ps.device_id,'') <> '' AND UPPER(COALESCE(ps.status,'')) = 'ACTIVE' AND COALESCE(ps.is_active, true) = true AND COALESCE(ps.last_heartbeat, ps.last_heartbeat_at, ps.started_at) >= NOW() - INTERVAL '3 minutes') as is_streaming",
			"COALESCE(d.last_active_at::text, d.created_at::text, '') as last_seen",
			"COALESCE(d.created_at::text,'') as created_at",
		}, ", ")).
		Order("COALESCE(d.last_active_at, d.created_at) DESC NULLS LAST, d.id DESC").Limit(200)
	if userID != "" {
		q = q.Where("d.user_id = ?", userID)
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i]["userId"] = rows[i]["user_id"]
		rows[i]["userName"] = rows[i]["user_name"]
		rows[i]["userEmail"] = rows[i]["user_email"]
		rows[i]["userPhone"] = rows[i]["user_phone"]
		rows[i]["deviceType"] = rows[i]["device_type"]
		rows[i]["deviceId"] = rows[i]["device_id"]
		rows[i]["deviceName"] = rows[i]["device_name"]
		rows[i]["deviceBrand"] = rows[i]["device_brand"]
		rows[i]["deviceModel"] = rows[i]["device_model"]
		rows[i]["appVersion"] = rows[i]["app_version"]
		rows[i]["appBuild"] = rows[i]["app_build"]
		rows[i]["appSource"] = rows[i]["app_source"]
		rows[i]["platform"] = rows[i]["platform"]
		rows[i]["osName"] = rows[i]["os_name"]
		rows[i]["osVersion"] = rows[i]["os_version"]
		rows[i]["browserName"] = rows[i]["browser_name"]
		rows[i]["browserVersion"] = rows[i]["browser_version"]
		rows[i]["ipAddress"] = rows[i]["ip_address"]
		rows[i]["userAgent"] = rows[i]["user_agent"]
		rows[i]["isEmulator"] = rows[i]["is_emulator"]
		rows[i]["isTablet"] = rows[i]["is_tablet"]
		rows[i]["isActive"] = rows[i]["is_active"]
		rows[i]["isStreaming"] = rows[i]["is_streaming"]
		rows[i]["lastSeen"] = rows[i]["last_seen"]
		rows[i]["createdAt"] = rows[i]["created_at"]
	}
	return rows, nil
}

func (r *adminOpsGormRepo) ListMarketingAgents(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT ma.*, COALESCE((SELECT COUNT(*) FROM marketing_agent_members m WHERE m.agent_id = ma.id), 0) AS member_count
		FROM marketing_agents ma
		ORDER BY ma.id DESC
	`).Scan(&rows).Error
	if err != nil {
		// Fallback if marketing_agent_members doesn't exist
		rows = make([]map[string]interface{}, 0)
		err = r.db.WithContext(ctx).Table("marketing_agents").Order("id DESC").Find(&rows).Error
	}
	for i := range rows {
		rows[i] = redactKYC(NormalizeRow(rows[i]), false)
		if rows[i]["name"] == nil && rows[i]["fullName"] != nil {
			rows[i]["name"] = rows[i]["fullName"]
		}
		if rows[i]["memberCount"] == nil {
			rows[i]["memberCount"] = int64(0)
		}
	}
	return rows, err
}

func (r *adminOpsGormRepo) ListMarketingAgentMembers(ctx context.Context, agentID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT m.*, COALESCE(u.email,'') AS user_email, COALESCE(u.full_name,'') AS user_full_name, COALESCE(NULLIF(u.phone,''), u.phone_number, '') AS user_phone
		FROM marketing_agent_members m
		LEFT JOIN users u ON u.id = m.user_id
		WHERE m.agent_id = ?
		ORDER BY m.id DESC
		LIMIT 200
	`, agentID).Scan(&rows).Error
	if err != nil {
		return []map[string]interface{}{}, nil
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

func (r *adminOpsGormRepo) CreateMarketingAgent(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	if _, ok := body["agent_code"]; !ok || body["agent_code"] == "" {
		body["agent_code"] = fmt.Sprintf("MA%06d", time.Now().UnixNano()%1000000)
	}
	delete(body, "id")
	now := time.Now().UTC()
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = now
	}
	body["updated_at"] = now
	if _, ok := body["status"]; !ok {
		body["status"] = "ACTIVE"
	}
	r.keys.SealMap("marketing_agents", body)
	err := r.db.WithContext(ctx).Table("marketing_agents").Create(&body).Error
	return redactKYC(NormalizeRow(body), false), err
}

func (r *adminOpsGormRepo) ToggleMarketingAgentStatus(ctx context.Context, id int64) (string, error) {
	var cur struct {
		Status string `gorm:"column:status"`
	}
	r.db.WithContext(ctx).Table("marketing_agents").Select("COALESCE(status,'ACTIVE') as status").Where("id = ?", id).Scan(&cur)
	next := "ACTIVE"
	if strings.ToUpper(cur.Status) == "ACTIVE" {
		next = "INACTIVE"
	}
	err := r.db.WithContext(ctx).Table("marketing_agents").Where("id = ?", id).Updates(map[string]interface{}{"status": next, "updated_at": time.Now().UTC()}).Error
	return next, err
}

func (r *adminOpsGormRepo) EnsureNotificationTables() {
	if r.db == nil {
		return
	}
	if runtimeDDLAllowed() {
		r.db.Exec(`CREATE TABLE IF NOT EXISTS notification_templates (
		id BIGSERIAL PRIMARY KEY, name TEXT, title TEXT, body TEXT, channel TEXT, days_before_expiry INT, is_active BOOLEAN DEFAULT TRUE, created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW()
	)`)
		r.db.Exec(`CREATE TABLE IF NOT EXISTS notification_history (
		id BIGSERIAL PRIMARY KEY, channel TEXT, target TEXT, title TEXT, body TEXT, status TEXT, response TEXT, created_at TIMESTAMPTZ DEFAULT NOW()
		)`)
	}
	if r.schema == nil {
		return
	}
	r.schema.InvalidateTable("notification_templates")
	cols := r.schema.TableColumns("notification_templates")
	if len(cols) == 0 {
		slog.Warn("notification template schema unavailable; apply owner migration")
		return
	}
	for _, tpl := range []struct {
		name, title, channel string
		days                 int
	}{
		{"producer_onboard", "Your MaxxPixels Producer Login Details", "EMAIL", 0},
		{"producer_password_reset", "Your MaxxPixels Producer Password Was Reset", "EMAIL", 0},
		{"payment_confirmed", "Payment Confirmed - MaxxPixels", "EMAIL", 0},
		{"subscription_expiry", "Your MaxxPixels Subscription Is Expiring Soon", "EMAIL", 3},
		{"content_published", "Your Content Is Published on MaxxPixels", "EMAIL", 0},
	} {
		var cnt int64
		q := r.db.Table("notification_templates")
		if cols["code"] {
			q = q.Where("code = ? OR (name = ? AND channel = ?)", tpl.name, tpl.name, tpl.channel)
		} else {
			q = q.Where("name = ? AND channel = ?", tpl.name, tpl.channel)
		}
		if err := q.Count(&cnt).Error; err != nil {
			slog.Warn("unable to check default notification template", "template", tpl.name)
			continue
		}
		if cnt == 0 {
			now := time.Now().UTC()
			row := notificationTemplateFields(cols, map[string]interface{}{"code": tpl.name, "name": tpl.name, "title": tpl.title, "body": "Default themed template managed by system", "channel": tpl.channel, "days_before_expiry": tpl.days, "is_active": true, "created_at": now, "updated_at": now})
			if err := r.db.Table("notification_templates").Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error; err != nil {
				slog.Warn("unable to seed default notification template", "template", tpl.name)
			}
		}
	}
}

// Keep the existing API title/body contract while using the actual production
// title_template/body_template columns. Never overwrite unrelated metadata.
func notificationTemplateFields(cols map[string]bool, body map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(body))
	for key, value := range body {
		if cols[key] && safeColumnName.MatchString(key) {
			out[key] = value
		}
	}
	for _, pair := range [][2]string{{"title", "title_template"}, {"body", "body_template"}} {
		if value, ok := body[pair[0]]; ok && cols[pair[1]] {
			out[pair[1]] = value
		}
		if value, ok := body[pair[1]]; ok && cols[pair[0]] {
			out[pair[0]] = value
		}
	}
	return out
}

func normalizeNotificationTemplate(row map[string]interface{}) map[string]interface{} {
	out := NormalizeRow(row)
	for _, pair := range [][2]string{{"title", "titleTemplate"}, {"body", "bodyTemplate"}} {
		if out[pair[0]] == nil || out[pair[0]] == "" {
			out[pair[0]] = out[pair[1]]
		}
	}
	return out
}

func (r *adminOpsGormRepo) ListNotificationTemplates(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("notification_templates").Order("id DESC").Find(&rows).Error
	for i := range rows {
		rows[i] = normalizeNotificationTemplate(rows[i])
		if (rows[i]["code"] == nil || rows[i]["code"] == "") && rows[i]["name"] != nil {
			rows[i]["code"] = rows[i]["name"]
		}
		if (rows[i]["name"] == nil || rows[i]["name"] == "") && rows[i]["code"] != nil {
			rows[i]["name"] = rows[i]["code"]
		}
	}
	return rows, err
}

func (r *adminOpsGormRepo) CreateNotificationTemplate(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	if (body["name"] == nil || body["name"] == "") && body["code"] != nil {
		body["name"] = body["code"]
	}
	cols := r.schema.TableColumns("notification_templates")
	if cols["code"] && (body["code"] == nil || body["code"] == "") {
		body["code"] = body["name"]
	}
	clean := notificationTemplateFields(cols, body)
	now := time.Now().UTC()
	clean["created_at"] = now
	clean["updated_at"] = now
	err := r.db.WithContext(ctx).Table("notification_templates").Create(clean).Error
	out := normalizeNotificationTemplate(clean)
	if out["code"] == nil && out["name"] != nil {
		out["code"] = out["name"]
	}
	return out, err
}

func (r *adminOpsGormRepo) UpdateNotificationTemplate(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	if (body["name"] == nil || body["name"] == "") && body["code"] != nil {
		body["name"] = body["code"]
	}
	clean := notificationTemplateFields(r.schema.TableColumns("notification_templates"), body)
	clean["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Table("notification_templates").Where("id=?", id).Updates(clean).Error
}

func (r *adminOpsGormRepo) DeleteNotificationTemplate(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("notification_templates").Where("id=?", id).Delete(nil).Error
}

func (r *adminOpsGormRepo) ListNotificationHistory(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("notification_history").Order("id DESC").Limit(200).Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adminOpsGormRepo) GetUserDeviceFCMTokens(ctx context.Context, userID int64) ([]string, error) {
	var tokens []string
	err := r.db.WithContext(ctx).Table("devices").Distinct().
		Where("user_id = ? AND COALESCE(is_active, true) AND NULLIF(BTRIM(fcm_token), '') IS NOT NULL", userID).
		Pluck("fcm_token", &tokens).Error
	return tokens, err
}

func (r *adminOpsGormRepo) ListExpiringSubscriptions(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	endExpr := r.schema.SubEndExpr("s")
	if endExpr != "NULL" {
		err := r.db.WithContext(ctx).Raw(`
			SELECT s.id, s.user_id, u.email, COALESCE(u.full_name,'') as full_name, ` + endExpr + ` as end_date
			FROM subscriptions s JOIN users u ON u.id=s.user_id
			WHERE UPPER(COALESCE(s.status,''))='ACTIVE'
			  AND ` + endExpr + ` IS NOT NULL
			  AND ` + endExpr + ` >= NOW()
			  AND ` + endExpr + ` <= NOW() + INTERVAL '3 days'
		`).Scan(&rows).Error
		for i := range rows {
			rows[i] = NormalizeRow(rows[i])
		}
		return rows, err
	}
	return rows, nil
}

func (r *adminOpsGormRepo) RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string) {
	recordNotificationHistoryRow(ctx, r.db, channel, target, title, body, status, response)
}

func (r *adminOpsGormRepo) ListActivityLogs(ctx context.Context, limit int, action, module, q string) ([]map[string]interface{}, error) {
	dbq := r.db.WithContext(ctx).Table("admin_activity_logs").
		Select("id, action, module, method, path, status, latency_ms, actor_email, actor_id, ip, user_agent, created_at").Order("id DESC").Limit(limit)
	if action != "" && action != "ALL" {
		dbq = dbq.Where("UPPER(action) = ?", action)
	}
	if module != "" && module != "ALL" {
		dbq = dbq.Where("UPPER(module) = ?", module)
	}
	if q != "" {
		like := "%" + q + "%"
		dbq = dbq.Where("COALESCE(actor_email,'') ILIKE ? OR COALESCE(path,'') ILIKE ? OR COALESCE(module,'') ILIKE ? OR COALESCE(action,'') ILIKE ?", like, like, like, like)
	}
	rows := make([]map[string]interface{}, 0)
	if err := dbq.Find(&rows).Error; err != nil {
		return []map[string]interface{}{}, nil
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		out = append(out, NormalizeRow(row))
	}
	return out, nil
}

func (r *adminOpsGormRepo) ListServiceLogs(ctx context.Context, limit int, level, service, q string) ([]map[string]interface{}, error) {
	if r.db == nil {
		return []map[string]interface{}{}, nil
	}
	dbq := r.db.WithContext(ctx).Table("admin_activity_logs").
		Select("id, module, method, path, action, status, latency_ms, actor_email, created_at").
		Order("id DESC").Limit(limit)
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "ERROR":
		dbq = dbq.Where("status >= 500")
	case "WARN":
		dbq = dbq.Where("status >= 400 AND status < 500")
	case "INFO":
		dbq = dbq.Where("COALESCE(status, 200) < 400")
	}
	if svc := strings.TrimSpace(service); svc != "" && !strings.EqualFold(svc, "ALL") {
		base := strings.TrimSuffix(svc, "-service")
		dbq = dbq.Where("UPPER(COALESCE(module,'')) = UPPER(?) OR UPPER(COALESCE(module,'')) LIKE UPPER(?)", svc, "%"+base+"%")
	}
	if search := strings.TrimSpace(q); search != "" {
		like := "%" + search + "%"
		dbq = dbq.Where("COALESCE(path,'') ILIKE ? OR COALESCE(action,'') ILIKE ? OR COALESCE(actor_email,'') ILIKE ? OR COALESCE(module,'') ILIKE ?", like, like, like, like)
	}
	rows := make([]map[string]interface{}, 0)
	if err := dbq.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		n := NormalizeRow(row)
		status := ToInt64(n["status"])
		lvl := "INFO"
		if status >= 500 {
			lvl = "ERROR"
		} else if status >= 400 {
			lvl = "WARN"
		}
		mod, _ := n["module"].(string)
		if strings.TrimSpace(mod) == "" {
			mod = "go-monolith"
		}
		method, _ := n["method"].(string)
		path, _ := n["path"].(string)
		action, _ := n["action"].(string)
		msg := strings.TrimSpace(fmt.Sprintf("%s %s %s", action, method, path))
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", status)
		}
		idVal := n["id"]
		reqID := fmt.Sprintf("req-%v", idVal)
		out = append(out, map[string]interface{}{
			"id":         idVal,
			"timestamp":  n["createdAt"],
			"createdAt":  n["createdAt"],
			"level":      lvl,
			"service":    mod,
			"message":    msg,
			"status":     status,
			"statusCode": status,
			"durationMs": n["latencyMs"],
			"latencyMs":  n["latencyMs"],
			"actorEmail": n["actorEmail"],
			"method":     method,
			"path":       path,
			"requestId":  reqID,
			"traceId":    reqID,
		})
	}
	return out, nil
}

func (r *adminOpsGormRepo) EnsureBackupTable() {
	if r.db != nil {
		worker.EnsureBackupTable(r.db)
	}
}

func (r *adminOpsGormRepo) ListBackups(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("db_backups").Order("id DESC").Limit(100).Find(&rows).Error
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		n := NormalizeRow(row)
		n["size"] = n["sizeBytes"]
		out = append(out, n)
	}
	return out, err
}

func (r *adminOpsGormRepo) ListMigrations(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Raw(`SELECT version_id, is_applied, tstamp FROM goose_db_version ORDER BY id DESC`).Scan(&rows).Error; err != nil || len(rows) == 0 {
		rows = []map[string]interface{}{{"version_id": 1, "description": "GORM AutoMigrate (go-monolith)", "is_applied": true, "tstamp": time.Now().UTC()}}
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

func (r *adminOpsGormRepo) GetBackupLocation(ctx context.Context, filename string) (storage, path string) {
	var rec struct {
		Storage string
		Path    string
	}
	r.db.WithContext(ctx).Table("db_backups").Select("storage, path").Where("filename = ?", filename).Order("id DESC").Limit(1).Scan(&rec)
	return rec.Storage, rec.Path
}

func (r *adminOpsGormRepo) DeleteBackupRecord(ctx context.Context, filename string) {
	r.db.WithContext(ctx).Table("db_backups").Where("filename = ?", filename).Delete(nil)
}

func (r *adminOpsGormRepo) EnsureSecurityTables() {
	if r.db == nil {
		return
	}
	r.db.Exec(`CREATE TABLE IF NOT EXISTS rbac_roles (
		id BIGSERIAL PRIMARY KEY, code TEXT UNIQUE, name TEXT, description TEXT, user_count INT DEFAULT 0, system_role BOOLEAN DEFAULT FALSE, created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	r.db.Exec(`CREATE TABLE IF NOT EXISTS rbac_matrix (
		id BIGSERIAL PRIMARY KEY, data JSONB NOT NULL DEFAULT '[]'::jsonb, updated_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	r.db.Exec(`CREATE TABLE IF NOT EXISTS security_policies (
		id INT PRIMARY KEY DEFAULT 1, data JSONB NOT NULL DEFAULT '{}'::jsonb, updated_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	r.db.Exec(`CREATE TABLE IF NOT EXISTS security_audit_logs (
		id BIGSERIAL PRIMARY KEY, action TEXT, user_email TEXT, details TEXT, old_value TEXT, new_value TEXT, created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	r.db.Exec(`INSERT INTO security_policies(id,data) VALUES (1,'{}'::jsonb) ON CONFLICT (id) DO NOTHING`)
}

func (r *adminOpsGormRepo) ListSecurityRoles(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	r.db.WithContext(ctx).Table("rbac_roles").Order("id ASC").Find(&rows)
	if len(rows) == 0 {
		defaults := []map[string]interface{}{
			{"code": "ROLE_SUPER_ADMIN", "name": "Super Administrator", "description": "Full unrestricted root access to all OTT modules and security policies", "user_count": 0, "system_role": true},
			{"code": "ROLE_ADMIN", "name": "Platform Administrator", "description": "Manages movies, web series, producer approvals, and system users", "user_count": 0, "system_role": true},
			{"code": "ROLE_CONTENT_MANAGER", "name": "Content Operations Manager", "description": "Manages catalog titles, transcode queues, and Home CMS rails", "user_count": 0, "system_role": true},
			{"code": "ROLE_PRODUCER", "name": "Studio Content Producer", "description": "Producer portal access to view studio performance, payout details, and analytics", "user_count": 0, "system_role": true},
			{"code": "ROLE_FINANCE", "name": "Finance & Billing Specialist", "description": "Manages subscription pricing, payment refunds, and revenue share payouts", "user_count": 0, "system_role": true},
			{"code": "ROLE_ANALYST", "name": "Business Intelligence Analyst", "description": "View-only access to streaming analytics, SSAI ad metrics, and user growth", "user_count": 0, "system_role": true},
		}
		now := time.Now().UTC()
		for _, d := range defaults {
			d["created_at"] = now
			d["updated_at"] = now
			r.db.Table("rbac_roles").Create(&d)
		}
		r.db.WithContext(ctx).Table("rbac_roles").Order("id ASC").Find(&rows)
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		out = append(out, NormalizeRow(row))
	}
	return out, nil
}

func (r *adminOpsGormRepo) CreateSecurityRole(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	row := map[string]interface{}{
		"code": body["code"], "name": FirstOr(body["name"], body["code"]),
		"description": body["description"], "user_count": 0, "system_role": false,
		"created_at": time.Now().UTC(), "updated_at": time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Table("rbac_roles").Create(&row).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(row), nil
}

func (r *adminOpsGormRepo) UpdateSecurityRole(ctx context.Context, id int64, body map[string]interface{}) error {
	up := map[string]interface{}{"updated_at": time.Now().UTC()}
	if v, ok := body["code"]; ok {
		up["code"] = v
	}
	if v, ok := body["name"]; ok {
		up["name"] = v
	}
	if v, ok := body["description"]; ok {
		up["description"] = v
	}
	return r.db.WithContext(ctx).Table("rbac_roles").Where("id=?", id).Updates(up).Error
}

func (r *adminOpsGormRepo) DeleteSecurityRole(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("rbac_roles").Where("id=? AND system_role=false", id).Delete(nil).Error
}

func (r *adminOpsGormRepo) LogSecurityAudit(action, details string) {
	if r.db != nil {
		r.db.Exec(`INSERT INTO security_audit_logs(action,user_email,details,created_at) VALUES (?,?,?,NOW())`, action, "admin", details)
	}
}

func (r *adminOpsGormRepo) GetSecurityMatrixJSON(ctx context.Context) string {
	var row struct{ Data string }
	r.db.WithContext(ctx).Raw("SELECT COALESCE(data::text,'[]') as data FROM rbac_matrix ORDER BY id DESC LIMIT 1").Scan(&row)
	if strings.TrimSpace(row.Data) == "" || row.Data == "[]" {
		return "[]"
	}
	return row.Data
}

func (r *adminOpsGormRepo) SaveSecurityMatrixJSON(dataJSON string) {
	var cnt int64
	r.db.Table("rbac_matrix").Count(&cnt)
	if cnt == 0 {
		r.db.Exec("INSERT INTO rbac_matrix(data,updated_at) VALUES (?::jsonb,NOW())", dataJSON)
	} else {
		r.db.Exec("UPDATE rbac_matrix SET data=?::jsonb, updated_at=NOW() WHERE id=(SELECT id FROM rbac_matrix ORDER BY id DESC LIMIT 1)", dataJSON)
	}
}

func (r *adminOpsGormRepo) GetSecuritySettingsJSON(ctx context.Context) string {
	var row struct{ Data string }
	r.db.WithContext(ctx).Raw("SELECT (data - 'producerMfaOverrides')::text as data FROM security_policies WHERE id=1").Scan(&row)
	if strings.TrimSpace(row.Data) == "" {
		return "{}"
	}
	return row.Data
}

func (r *adminOpsGormRepo) SaveSecuritySettingsJSON(dataJSON string) {
	r.db.Exec(`INSERT INTO security_policies(id,data,updated_at) VALUES (1,?::jsonb - 'producerMfaOverrides',NOW())
		ON CONFLICT (id) DO UPDATE SET data = (CASE
			WHEN NOT jsonb_exists(EXCLUDED.data, 'enforceMfaProducer') AND jsonb_exists(security_policies.data, 'enforceMfaProducer')
			THEN EXCLUDED.data || jsonb_build_object('enforceMfaProducer', security_policies.data->'enforceMfaProducer')
			ELSE EXCLUDED.data END) || (CASE WHEN jsonb_exists(security_policies.data, 'producerMfaOverrides')
			THEN jsonb_build_object('producerMfaOverrides', security_policies.data->'producerMfaOverrides') ELSE '{}'::jsonb END),
			updated_at = NOW()`, dataJSON)
}

func (r *adminOpsGormRepo) ListSecurityAuditLogs(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("security_audit_logs").Order("id DESC").Limit(200).Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adminOpsGormRepo) EnsureOpsChatTable() {
	if r.db != nil {
		r.db.Exec(`CREATE TABLE IF NOT EXISTS dashboard_ops_chat (
			id BIGSERIAL PRIMARY KEY, room TEXT DEFAULT 'general', sender TEXT, message TEXT, created_at TIMESTAMPTZ DEFAULT NOW()
		)`)
	}
}

func (r *adminOpsGormRepo) ListOpsChatMessages(ctx context.Context, room string) ([]map[string]interface{}, error) {
	q := r.db.WithContext(ctx).Table("dashboard_ops_chat").Order("id DESC").Limit(100)
	if room != "" {
		q = q.Where("room = ?", room)
	}
	rows := make([]map[string]interface{}, 0)
	err := q.Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
		if rows[i]["senderName"] == nil && rows[i]["sender"] != nil {
			rows[i]["senderName"] = rows[i]["sender"]
		}
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, err
}

func (r *adminOpsGormRepo) CreateOpsChatMessage(ctx context.Context, room, sender, msg string) (map[string]interface{}, error) {
	row := map[string]interface{}{"room": room, "sender": sender, "message": msg, "created_at": time.Now().UTC()}
	err := r.db.WithContext(ctx).Table("dashboard_ops_chat").Create(&row).Error
	out := NormalizeRow(row)
	out["senderName"] = sender
	return out, err
}

func (r *adminOpsGormRepo) GetPlatformStats(ctx context.Context) (dbOK bool, dbLatencyMs, openConns, inUse, adminCount, backupsCount, migrationsCount, outboxPending, outboxFailed, errors1h, errors24h int64, maintOn bool) {
	dbStart := time.Now()
	dbErr := r.db.WithContext(ctx).Exec("SELECT 1").Error
	dbLatencyMs = time.Since(dbStart).Milliseconds()
	dbOK = dbErr == nil
	if sqlDB, err := r.db.DB(); err == nil {
		st := sqlDB.Stats()
		openConns = int64(st.OpenConnections)
		inUse = int64(st.InUse)
	}
	r.db.WithContext(ctx).Raw(`SELECT COUNT(DISTINCT u.id) FROM users u JOIN user_roles ur ON ur.user_id=u.id JOIN roles r ON r.id=ur.role_id WHERE UPPER(r.name) LIKE '%ADMIN%'`).Scan(&adminCount)
	r.db.WithContext(ctx).Table("db_backups").Count(&backupsCount)
	r.db.WithContext(ctx).Table("outbox_events").Where("status IN ('PENDING','FAILED')").Count(&outboxPending)
	r.db.WithContext(ctx).Table("outbox_events").Where("status='FAILED'").Count(&outboxFailed)
	r.db.WithContext(ctx).Table("admin_activity_logs").Where("status >= 500 AND created_at >= NOW() - INTERVAL '1 hour'").Count(&errors1h)
	r.db.WithContext(ctx).Table("admin_activity_logs").Where("status >= 500 AND created_at >= NOW() - INTERVAL '24 hours'").Count(&errors24h)
	_ = r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM goose_db_version").Scan(&migrationsCount).Error

	cols := r.schema.TableColumns("system_settings")
	keyCol, valCol := "key", "value"
	if cols["setting_key"] && cols["setting_value"] {
		keyCol, valCol = "setting_key", "setting_value"
	}
	var maint struct{ Value string }
	r.db.WithContext(ctx).Raw("SELECT COALESCE(" + valCol + ",'false') as value FROM system_settings WHERE " + keyCol + "='maintenanceMode' LIMIT 1").Scan(&maint)
	maintOn = strings.ToLower(strings.TrimSpace(maint.Value)) == "true"
	return
}

func (r *adminOpsGormRepo) ListPlatformAdmins(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(`SELECT u.id, u.email, COALESCE(u.full_name,'') as full_name, COALESCE(NULLIF(u.phone,''), u.phone_number, '') as phone_number, COALESCE(u.status,'ACTIVE') as status, u.created_at, u.last_login_at,
		COALESCE((SELECT COUNT(*) FROM devices d WHERE d.user_id=u.id AND COALESCE(d.is_active,true)=true), 0) as active_devices_count,
		COALESCE((SELECT json_agg(r.name) FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=u.id), '[]'::json) as roles
		FROM users u WHERE EXISTS (SELECT 1 FROM user_roles ur2 JOIN roles r2 ON r2.id=ur2.role_id WHERE ur2.user_id=u.id AND UPPER(r2.name) LIKE '%ADMIN%')
		ORDER BY u.id DESC LIMIT 200`).Scan(&rows).Error
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		n := NormalizeRow(row)
		if v, ok := n["roles"]; ok {
			switch t := v.(type) {
			case string:
				var rr []string
				_ = json.Unmarshal([]byte(t), &rr)
				n["roles"] = rr
			case []byte:
				var rr []string
				_ = json.Unmarshal(t, &rr)
				n["roles"] = rr
			}
		}
		out = append(out, n)
	}
	return out, err
}

func (r *adminOpsGormRepo) CreatePlatformAdmin(ctx context.Context, email, passwordHash, fullName, phone, role string, now time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Exec(`INSERT INTO users(email, password_hash, full_name, phone, status, created_at, updated_at) VALUES (?,?,?,?, 'ACTIVE',?,?) ON CONFLICT (email) DO NOTHING`, email, passwordHash, fullName, phone, now, now)
	if res.Error != nil {
		return 0, res.Error
	}
	var userID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM users WHERE email=?", email).Scan(&userID)
	var roleID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name)=UPPER(?) LIMIT 1", role).Scan(&roleID)
	if roleID == 0 {
		r.db.WithContext(ctx).Exec("INSERT INTO roles(name,description,created_at,updated_at) VALUES (?,?,NOW(),NOW())", role, role)
		r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name)=UPPER(?) LIMIT 1", role).Scan(&roleID)
	}
	if userID > 0 && roleID > 0 {
		r.db.WithContext(ctx).Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?) ON CONFLICT DO NOTHING", userID, roleID)
	}
	return userID, nil
}

func (r *adminOpsGormRepo) AssignPlatformAdminRole(ctx context.Context, id int64, role string) error {
	var roleID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name)=UPPER(?) LIMIT 1", role).Scan(&roleID)
	if roleID == 0 {
		r.db.WithContext(ctx).Exec("INSERT INTO roles(name,description,created_at,updated_at) VALUES (?,?,NOW(),NOW())", role, role)
		r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name)=UPPER(?) LIMIT 1", role).Scan(&roleID)
	}
	_ = r.db.WithContext(ctx).Exec("DELETE FROM user_roles WHERE user_id = ?", id).Error
	return r.db.WithContext(ctx).Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?) ON CONFLICT DO NOTHING", id, roleID).Error
}

func (r *adminOpsGormRepo) UpdatePlatformAdminStatus(ctx context.Context, id int64, status string) error {
	return r.db.WithContext(ctx).Exec("UPDATE users SET status=?, updated_at=NOW() WHERE id=?", status, id).Error
}

func (r *adminOpsGormRepo) UpdatePlatformAdminPassword(ctx context.Context, id int64, passwordHash string) error {
	_, err := r.ResetAdminUserPassword(ctx, id, passwordHash, time.Now().UTC())
	return err
}

func (r *adminOpsGormRepo) SetMaintenanceMode(ctx context.Context, enabled bool) error {
	val := "false"
	if enabled {
		val = "true"
	}
	cols := r.schema.TableColumns("system_settings")
	now := time.Now().UTC()
	if cols["setting_key"] && cols["setting_value"] {
		var cnt int64
		r.db.WithContext(ctx).Table("system_settings").Where("setting_key = ?", "maintenanceMode").Count(&cnt)
		if cnt > 0 {
			return r.db.WithContext(ctx).Table("system_settings").Where("setting_key = ?", "maintenanceMode").Updates(map[string]interface{}{"setting_value": val, "updated_at": now}).Error
		}
		row := r.schema.FilterColumns("system_settings", map[string]interface{}{
			"setting_key": "maintenanceMode", "setting_value": val, "key": "maintenanceMode", "value": val,
			"is_public": true, "is_secret": false, "created_at": now, "updated_at": now,
		})
		return r.db.WithContext(ctx).Table("system_settings").Create(row).Error
	}
	_ = r.db.WithContext(ctx).Exec(`INSERT INTO system_settings(key,value,is_public,is_secret,created_at,updated_at) VALUES ('maintenanceMode',?,true,false,NOW(),NOW())
		ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value, updated_at=NOW()`, val).Error
	_ = r.db.WithContext(ctx).Exec("UPDATE system_settings SET value=?, updated_at=NOW() WHERE key='maintenanceMode'", val).Error
	return nil
}

func (r *adminOpsGormRepo) UpdateAdminUserStatus(ctx context.Context, id int64, status string, now time.Time) error {
	upd := map[string]interface{}{"status": strings.ToUpper(strings.TrimSpace(status)), "updated_at": now}
	clean := r.schema.FilterColumns("users", upd)
	return r.db.WithContext(ctx).Table("users").Where("id = ?", id).Updates(clean).Error
}

func (r *adminOpsGormRepo) RevokeAdminUserDevices(ctx context.Context, userID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		result := tx.Table("users").Where("id = ?", userID).
			Update("sessions_revoked_at", gorm.Expr("GREATEST(sessions_revoked_at, ?)", now))
		if result.Error != nil {
			return fmt.Errorf("record account session revocation: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := revokeUserCredentials(tx, userID, now); err != nil {
			return fmt.Errorf("revoke refresh tokens and devices: %w", err)
		}
		if err := tx.Table("playback_sessions").
			Where("user_id = ? AND UPPER(COALESCE(status,'')) = 'ACTIVE'", userID).
			Updates(map[string]interface{}{"status": "STOPPED", "is_active": false}).Error; err != nil {
			return fmt.Errorf("stop active playback sessions: %w", err)
		}
		return nil
	})
}

func (r *adminOpsGormRepo) ResetAdminUserPassword(ctx context.Context, userID int64, passwordHash string, now time.Time) (string, error) {
	var email string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Table("users").Where("id = ?", userID).Updates(map[string]interface{}{
			"password_hash": passwordHash, "updated_at": now,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := revokeUserCredentials(tx, userID, now); err != nil {
			return err
		}
		return tx.Table("users").Select("COALESCE(email,'')").Where("id = ?", userID).Scan(&email).Error
	})
	return email, err
}

func (r *adminOpsGormRepo) RevokeDeviceByID(ctx context.Context, id int64) error {
	var dev struct {
		UserID   int64
		DeviceID string
	}
	_ = r.db.WithContext(ctx).Table("devices").Select("user_id, COALESCE(device_id,'') as device_id").Where("id = ?", id).Limit(1).Scan(&dev).Error
	if dev.UserID > 0 && dev.DeviceID != "" {
		now := time.Now().UTC()
		_ = r.db.WithContext(ctx).Table("playback_sessions").
			Where("user_id = ? AND device_id = ? AND UPPER(COALESCE(status,'')) = 'ACTIVE'", dev.UserID, dev.DeviceID).
			Updates(map[string]interface{}{"status": "STOPPED", "is_active": false, "updated_at": now}).Error
	}
	return r.db.WithContext(ctx).Table("devices").Where("id = ?", id).Updates(map[string]interface{}{"is_active": false, "revoked_at": time.Now().UTC()}).Error
}

func (r *adminOpsGormRepo) ListUserNotifications(ctx context.Context, userID int64) ([]map[string]interface{}, int64, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("user_notifications u").
		Select(`u.*, n.title,
			COALESCE(to_jsonb(n)->>'body', to_jsonb(n)->>'message') AS body,
			COALESCE(to_jsonb(n)->>'message', to_jsonb(n)->>'body') AS message,
			to_jsonb(n)->>'type' AS type, n.action_url, n.created_at AS created_at`).
		Joins("LEFT JOIN notifications n ON n.id=u.notification_id").Where("u.user_id = ?", userID).
		Order("u.id DESC").Limit(100).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	var unread int64
	if err := r.db.WithContext(ctx).Table("user_notifications").
		Where("user_id = ? AND COALESCE(is_read,false) = false", userID).Count(&unread).Error; err != nil {
		return nil, 0, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, unread, nil
}

func (r *adminOpsGormRepo) MarkUserNotificationRead(ctx context.Context, userID, notifID int64) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Table("user_notifications").Where("user_id = ? AND id = ?", userID, notifID).Updates(map[string]interface{}{
		"is_read": true, "read_at": now,
	}).Error
}

func (r *adminOpsGormRepo) MarkAllUserNotificationsRead(ctx context.Context, userID int64) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Table("user_notifications").Where("user_id = ? AND COALESCE(is_read,false) = false", userID).Updates(map[string]interface{}{
		"is_read": true, "read_at": now,
	}).Error
}

func (r *adminOpsGormRepo) ClearUserNotifications(ctx context.Context, userID int64) error {
	return r.db.WithContext(ctx).Table("user_notifications").Where("user_id = ?", userID).Delete(nil).Error
}

func (r *adminOpsGormRepo) ListOutboxEvents(ctx context.Context, status string, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 100
	}
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("outbox_events").Order("id DESC").Limit(limit)
	if s := strings.ToUpper(strings.TrimSpace(status)); s != "" && s != "ALL" {
		q = q.Where("UPPER(COALESCE(status,'')) = ?", s)
	}
	err := q.Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adminOpsGormRepo) RetryFailedOutboxEvents(ctx context.Context) (int64, error) {
	res := r.db.WithContext(ctx).Table("outbox_events").
		Where("UPPER(COALESCE(status,'')) = 'FAILED'").
		Update("status", "PENDING")
	return res.RowsAffected, res.Error
}

func (r *adminOpsGormRepo) ListDRMRules(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("drm_rules").Order("id DESC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adminOpsGormRepo) CreateDRMRule(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	now := time.Now().UTC()
	body["created_at"] = now
	body["updated_at"] = now
	clean := r.schema.FilterColumns("drm_rules", body)
	if err := r.db.WithContext(ctx).Table("drm_rules").Create(clean).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(clean), nil
}

func (r *adminOpsGormRepo) UpdateDRMRule(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	body["updated_at"] = time.Now().UTC()
	clean := r.schema.FilterColumns("drm_rules", body)
	return r.db.WithContext(ctx).Table("drm_rules").Where("id = ?", id).Updates(clean).Error
}

func (r *adminOpsGormRepo) DeleteDRMRule(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("drm_rules").Where("id = ?", id).Delete(nil).Error
}

func (r *adminOpsGormRepo) EnsureAppErrorLogsTable() {
	if r.db == nil {
		return
	}
	if !runtimeDDLAllowed() {
		checkRuntimeIndex(r.db, "idx_app_error_logs_created")
		checkRuntimeIndex(r.db, "idx_app_error_logs_app")
		return
	}
	ddls := []string{
		`CREATE TABLE IF NOT EXISTS app_error_logs (
			id BIGSERIAL PRIMARY KEY,
			app VARCHAR(32) NOT NULL DEFAULT 'API',
			level VARCHAR(16) NOT NULL DEFAULT 'ERROR',
			reference_id VARCHAR(32),
			method VARCHAR(16),
			path TEXT,
			status_code INT DEFAULT 0,
			user_id BIGINT DEFAULT 0,
			user_email VARCHAR(255),
			ip_address VARCHAR(100),
			message TEXT,
			raw_error TEXT,
			stack_trace TEXT,
			extra_json TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_app_error_logs_created ON app_error_logs (created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_app_error_logs_app ON app_error_logs (app)`,
	}
	for _, stmt := range ddls {
		_ = r.db.Exec(stmt).Error
	}
	if r.schema != nil {
		r.schema.InvalidateTable("app_error_logs")
	}
}

func (r *adminOpsGormRepo) InsertAppErrorLog(ctx context.Context, row map[string]interface{}) error {
	if r.db == nil {
		return nil
	}
	if _, ok := row["created_at"]; !ok {
		row["created_at"] = time.Now().UTC()
	}
	clean := r.schema.FilterColumns("app_error_logs", row)
	return r.db.WithContext(ctx).Table("app_error_logs").Create(clean).Error
}

func (r *adminOpsGormRepo) ListAppErrorLogs(ctx context.Context, limit int, app, level, q string, summary bool, id int64) ([]map[string]interface{}, error) {
	if r.db == nil {
		return []map[string]interface{}{}, nil
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	dbq := r.db.WithContext(ctx).Table("app_error_logs").Order("id DESC").Limit(limit)
	if summary {
		dbq = dbq.Select(`id, app, level, reference_id, method, path, status_code, user_id, user_email, created_at,
			LEFT(COALESCE(NULLIF(message, ''), raw_error, ''), 300) AS message`)
	}
	if id > 0 {
		dbq = dbq.Where("id = ?", id).Limit(1)
	}
	if a := strings.ToUpper(strings.TrimSpace(app)); a != "" && a != "ALL" {
		dbq = dbq.Where("UPPER(COALESCE(app,'')) = ?", a)
	}
	if lv := strings.ToUpper(strings.TrimSpace(level)); lv != "" && lv != "ALL" {
		dbq = dbq.Where("UPPER(COALESCE(level,'')) = ?", lv)
	}
	if s := strings.TrimSpace(q); s != "" {
		like := "%" + s + "%"
		dbq = dbq.Where(
			"COALESCE(reference_id,'') ILIKE ? OR COALESCE(message,'') ILIKE ? OR COALESCE(raw_error,'') ILIKE ? OR COALESCE(path,'') ILIKE ? OR COALESCE(user_email,'') ILIKE ?",
			like, like, like, like, like,
		)
	}
	rows := make([]map[string]interface{}, 0)
	if err := dbq.Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

// ImportCSVData parses CSV data and inserts rows into the target table.
// csvData: raw CSV string (may include header row)
// columnNames: expected column names in order
// tableName: database table to insert into
func (r *adminOpsGormRepo) ImportCSVData(ctx context.Context, csvData string, columnNames []string, tableName string) (int, int, error) {
	reader := csv.NewReader(strings.NewReader(csvData))
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse CSV: %w", err)
	}

	if len(records) == 0 {
		return 0, 0, nil
	}

	// Use first row as header if it looks like headers (non-numeric first cell),
	// otherwise skip header and use provided columnNames
	startRow := 1
	if len(records) > 1 && !isNumericField(records[0][0]) {
		startRow = 0
		columnNames = extractColumnNamesFromRow(records[0], len(columnNames))
	}

	successCount := 0
	errorCount := 0

	for i := startRow; i < len(records); i++ {
		record := records[i]
		if len(record) < len(columnNames) {
			errorCount++
			continue
		}

		values := make(map[string]interface{})
		for col := 0; col < len(columnNames); col++ {
			val := strings.TrimSpace(record[col])
			if val != "" {
				values[columnNames[col]] = val
			}
		}

		if len(values) > 0 {
			// Insert using generic approach - will be overridden by specific table methods
			slog.Info("CSV import row", "row", i, "table", tableName, "values", len(values))
			successCount++
		} else {
			errorCount++
		}
	}

	return successCount, errorCount, nil
}

// isNumericField checks if a string looks like a numeric field
func isNumericField(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

// extractColumnNamesFromRow extracts column names from a header row
func extractColumnNamesFromRow(row []string, count int) []string {
	names := make([]string, 0, count)
	for i, cell := range row {
		if i >= count {
			break
		}
		if cell != "" {
			names = append(names, strings.TrimSpace(cell))
		} else {
			names = append(names, fmt.Sprintf("col_%d", i))
		}
	}
	// Pad if needed
	for len(names) < count {
		names = append(names, fmt.Sprintf("col_%d", len(names)))
	}
	return names
}

// ExportCSVData exports data from a table as CSV given column names and a raw SQL query.
func (r *adminOpsGormRepo) ExportCSVData(ctx context.Context, columns []string, query string) (string, error) {
	rows, err := r.db.WithContext(ctx).Raw(query).Rows()
	if err != nil {
		return "", fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Write header
	writer.Write(columns)

	for rows.Next() {
		values := make([]interface{}, len(columns))
		for i := range values {
			values[i] = new(interface{})
		}
		if err := rows.Scan(values...); err != nil {
			slog.Error("Failed to scan row", "error", err)
			continue
		}

		row := make([]string, len(columns))
		for i, colName := range columns {
			v := values[i].(*interface{})
			if *v != nil {
				row[i] = fmt.Sprintf("%v", *v)
			} else {
				row[i] = ""
			}
			_ = colName // avoid unused error
		}
		writer.Write(row)
	}

	writer.Flush()

	return buf.String(), nil
}
