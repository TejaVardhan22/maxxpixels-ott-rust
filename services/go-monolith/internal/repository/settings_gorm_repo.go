package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

type settingsGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
}

// NewSettingsAdminGormRepository creates a GORM-backed SettingsAdminRepository.
func NewSettingsAdminGormRepository(db *gorm.DB, schema *SchemaHelper) repositories.SettingsAdminRepository {
	return &settingsGormRepo{db: db, schema: schema}
}

func (r *settingsGormRepo) ListPublicSettingsRaw(ctx context.Context) ([]map[string]interface{}, error) {
	cols := r.schema.TableColumns("system_settings")
	rows := make([]map[string]interface{}, 0)
	var err error
	switch {
	case cols["setting_key"] && cols["setting_value"]:
		err = r.db.WithContext(ctx).Table("system_settings").Select("setting_key as k, setting_value as v").Find(&rows).Error
	case cols["key"] && cols["value"]:
		err = r.db.WithContext(ctx).Table("system_settings").Select("key as k, value as v, COALESCE(is_secret,false) as is_secret, COALESCE(is_public,false) as is_public").Find(&rows).Error
	default:
		err = r.db.WithContext(ctx).Table("system_settings").Find(&rows).Error
	}
	return rows, err
}

func (r *settingsGormRepo) GetCurrentSettings(ctx context.Context) map[string]interface{} {
	cols := r.schema.TableColumns("system_settings")
	rows := make([]map[string]interface{}, 0)
	keyCol, valCol := "setting_key", "setting_value"
	if !cols["setting_key"] && cols["key"] {
		keyCol, valCol = "key", "value"
	}
	r.db.WithContext(ctx).Table("system_settings").Select(keyCol + " as k, " + valCol + " as v").Order(keyCol + " ASC").Find(&rows)
	settings := map[string]interface{}{}
	for _, row := range rows {
		k, _ := FirstNonNil(row["k"], row["setting_key"], row["key"]).(string)
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		settings[k] = FirstNonNil(row["v"], row["setting_value"], row["value"])
	}
	return settings
}

func (r *settingsGormRepo) UpsertSettings(ctx context.Context, payload map[string]interface{}) (int, error) {
	cols := r.schema.TableColumns("system_settings")
	keyCol, valCol := "setting_key", "setting_value"
	if !cols["setting_key"] && cols["key"] {
		keyCol, valCol = "key", "value"
	}
	count := 0
	now := time.Now().UTC()
	for k, v := range payload {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		val := fmt.Sprintf("%v", v)
		isPublic := strings.HasPrefix(k, "admob_") || strings.HasPrefix(k, "maintenance") || k == "appName" || k == "logoUrl" || k == "darkLogoUrl" || k == "supportEmail" || k == "supportPhone" || k == "websiteUrl"
		var existing int64
		r.db.WithContext(ctx).Table("system_settings").Where(keyCol+" = ?", k).Count(&existing)
		row := map[string]interface{}{
			keyCol:       k,
			valCol:       val,
			"updated_at": now,
			"is_public":  isPublic,
			"is_secret":  false,
		}
		if existing > 0 {
			clean := r.schema.FilterColumns("system_settings", row)
			delete(clean, keyCol)
			if err := r.db.WithContext(ctx).Table("system_settings").Where(keyCol+" = ?", k).Updates(clean).Error; err == nil {
				count++
			}
		} else {
			row["created_at"] = now
			clean := r.schema.FilterColumns("system_settings", row)
			if err := r.db.WithContext(ctx).Table("system_settings").Create(clean).Error; err == nil {
				count++
			}
		}
	}
	return count, nil
}

func (r *settingsGormRepo) DeleteSettingByKey(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" || r.db == nil {
		return nil
	}
	cols := r.schema.TableColumns("system_settings")
	keyCol := "setting_key"
	if !cols["setting_key"] && cols["key"] {
		keyCol = "key"
	}
	return r.db.WithContext(ctx).Table("system_settings").Where(keyCol+" = ?", key).Delete(nil).Error
}

func (r *settingsGormRepo) ListSettingsAuditHistory(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("setting_audit_logs").Order("id DESC").Limit(100).Find(&rows).Error; err != nil {
		return rows, err
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		n := NormalizeRow(row)
		if v, ok := n["userEmail"]; ok {
			n["changedBy"] = v
		}
		if _, ok := n["details"]; !ok || fmt.Sprintf("%v", n["details"]) == "" {
			bs, _ := n["beforeSnapshot"].(string)
			as, _ := n["afterSnapshot"].(string)
			n["details"] = fmt.Sprintf("before=%s after=%s", bs, as)
		}
		out = append(out, n)
	}
	return out, nil
}

func (r *settingsGormRepo) GetSettingsAuditRecord(ctx context.Context, id int64) (beforeSnap, afterSnap string, err error) {
	var rec struct {
		BeforeSnapshot string `gorm:"column:before_snapshot"`
		AfterSnapshot  string `gorm:"column:after_snapshot"`
	}
	err = r.db.WithContext(ctx).Table("setting_audit_logs").Select("before_snapshot, after_snapshot").Where("id = ?", id).Scan(&rec).Error
	return rec.BeforeSnapshot, rec.AfterSnapshot, err
}

func (r *settingsGormRepo) LogSettingsAudit(ctx context.Context, action, details, before, after string) {
	_ = r.db.WithContext(ctx).Exec(
		`INSERT INTO setting_audit_logs(action,user_email,user_role,details,before_snapshot,after_snapshot,created_at) VALUES (?,?,?,?,?::jsonb,?::jsonb,NOW())`,
		action, "admin", "ADMIN", details, before, after,
	).Error
}
