package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/cache"
)

// SettingsDomainService manages public & admin system settings, Redis cache invalidation, and audit logs.
type SettingsDomainService struct {
	repo  repositories.SettingsAdminRepository
	redis *cache.Store
	async *async.Dispatcher
}

// NewSettingsDomainService creates a SettingsDomainService.
func NewSettingsDomainService(repo repositories.SettingsAdminRepository, redis *cache.Store, asyncDispatcher *async.Dispatcher) *SettingsDomainService {
	return &SettingsDomainService{repo: repo, redis: redis, async: asyncDispatcher}
}

var publicSettingKeys = map[string]bool{
	"appname": true, "app_name": true, "appshortname": true, "app_short_name": true,
	"platformname": true, "platform_name": true, "companyname": true, "company_name": true,
	"logourl": true, "logo_url": true, "darklogourl": true, "dark_logo_url": true,
	"app_logo_url": true, "app_logo": true, "faviconurl": true, "favicon_url": true,
	"seotitle": true, "seo_title": true, "seodescription": true, "seo_description": true,
	"appdescription": true, "app_description": true, "app_desripation": true,
	"supportemail": true, "support_email": true, "supportphone": true, "support_phone": true,
	"websiteurl": true, "website_url": true, "androidappurl": true, "android_app_url": true,
	"playstoreurl": true, "play_store_url": true, "iosappurl": true, "ios_app_url": true,
	"maintenancemode": true, "maintenance_mode": true, "maintenance_mode_enabled": true,
	"maintenancemessage": true, "maintenance_message": true,
	"admob_enabled": true, "admob_test_mode": true, "admob_banner_id": true,
	"admob_banner_enabled": true, "admob_interstitial_enabled": true, "admob_inspector_enabled": true,
	"admob_interstitial_id": true, "admob_rewarded_id": true, "meta_enabled": true,
	"inmobi_enabled": true, "ad_mediation_mode": true, "ad_network_priority": true,
	"mobile_sentry_dsn": true, "sentry_mobile_dsn": true,
}

// GetPublicSettings returns non-secret system settings with admob_enabled defaulted safely.
func (s *SettingsDomainService) GetPublicSettings(ctx context.Context) map[string]interface{} {
	rows, _ := s.repo.ListPublicSettingsRaw(ctx)
	settings := map[string]interface{}{}
	for _, row := range rows {
		k, _ := repository.FirstNonNil(row["k"], row["setting_key"], row["key"]).(string)
		k = strings.TrimSpace(k)
		if !publicSettingKeys[strings.ToLower(k)] {
			continue
		}
		if secret, _ := row["is_secret"].(bool); secret {
			continue
		}
		v := repository.FirstNonNil(row["v"], row["setting_value"], row["value"])
		if v == nil {
			v = ""
		}
		settings[k] = v
	}
	if _, ok := settings["admob_enabled"]; !ok {
		settings["admob_enabled"] = "true"
	}
	// Older MaxxPixels configurations used a partner-bidding banner unit or
	// assigned a banner unit to the interstitial slot. Keep custom IDs intact.
	bannerID, _ := settings["admob_banner_id"].(string)
	switch strings.TrimSpace(bannerID) {
	case "", "ca-app-pub-2191993313473081/7343539365":
		settings["admob_banner_id"] = "ca-app-pub-2191993313473081/9642555174"
	}
	if id, _ := settings["admob_interstitial_id"].(string); strings.TrimSpace(id) == "ca-app-pub-2191993313473081/8776873716" {
		settings["admob_interstitial_id"] = "ca-app-pub-2191993313473081/2987672632"
	}
	return map[string]interface{}{"settings": settings, "data": settings}
}

func (s *SettingsDomainService) invalidateRedisSettingsCache(ctx context.Context) {
	if s.redis == nil || s.redis.Client() == nil {
		return
	}
	for _, pattern := range []string{"*settings*", "*SETTINGS*"} {
		if keys, err := s.redis.Client().Keys(ctx, pattern).Result(); err == nil && len(keys) > 0 {
			_ = s.redis.Del(ctx, keys...)
		}
	}
}

func (s *SettingsDomainService) GetAdminSettings(ctx context.Context) map[string]interface{} {
	return map[string]interface{}{"settings": s.repo.GetCurrentSettings(ctx)}
}

func (s *SettingsDomainService) UpdateAdminSettings(ctx context.Context, body map[string]interface{}) map[string]interface{} {
	payload := body
	if nested, ok := body["settings"].(map[string]interface{}); ok {
		payload = nested
	}
	before := s.repo.GetCurrentSettings(ctx)
	updated, _ := s.repo.UpsertSettings(ctx, payload)
	if updated > 0 {
		s.invalidateRedisSettingsCache(ctx)
		after := s.repo.GetCurrentSettings(ctx)
		if s.async != nil {
			bJSON, aJSON := repository.MustJSON(before), repository.MustJSON(after)
			s.async.Go("settings.audit_log", func(bg context.Context) {
				s.repo.LogSettingsAudit(bg, "UPDATE", fmt.Sprintf("Updated %d settings", updated), bJSON, aJSON)
			})
		} else {
			s.repo.LogSettingsAudit(ctx, "UPDATE", fmt.Sprintf("Updated %d settings", updated), repository.MustJSON(before), repository.MustJSON(after))
		}
	}
	return map[string]interface{}{"status": "ok", "updated": updated, "count": updated, "settings": payload}
}

func (s *SettingsDomainService) UpdateSettingByKey(ctx context.Context, key string, body map[string]interface{}) (map[string]interface{}, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, BadRequestErr("setting key required")
	}
	val := repository.FirstNonNil(body["value"], body["settingValue"], body["setting_value"], body["val"], "")
	updated, err := s.repo.UpsertSettings(ctx, map[string]interface{}{key: val})
	if err != nil {
		return nil, err
	}
	if updated > 0 {
		s.invalidateRedisSettingsCache(ctx)
	}
	return map[string]interface{}{"status": "ok", "key": key, "value": val, "updated": updated}, nil
}

func (s *SettingsDomainService) DeleteSettingByKey(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return BadRequestErr("setting key required")
	}
	if err := s.repo.DeleteSettingByKey(ctx, key); err != nil {
		return err
	}
	s.invalidateRedisSettingsCache(ctx)
	return nil
}

func (s *SettingsDomainService) ListHistory(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListSettingsAuditHistory(ctx)
}

func (s *SettingsDomainService) RollbackSetting(ctx context.Context, id int64) (map[string]interface{}, error) {
	beforeSnap, afterSnap, err := s.repo.GetSettingsAuditRecord(ctx, id)
	if err != nil {
		return nil, NotFoundErr("audit record not found")
	}
	snap := strings.TrimSpace(beforeSnap)
	if snap == "" {
		snap = strings.TrimSpace(afterSnap)
	}
	if snap == "" {
		return nil, BadRequestErr("no snapshot to rollback")
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(snap), &payload); err != nil {
		return nil, BadRequestErr("invalid snapshot")
	}
	updated, _ := s.repo.UpsertSettings(ctx, payload)
	if updated > 0 {
		s.invalidateRedisSettingsCache(ctx)
	}
	after := repository.MustJSON(s.repo.GetCurrentSettings(ctx))
	s.repo.LogSettingsAudit(ctx, "ROLLBACK", fmt.Sprintf("Rolled back to audit #%d", id), snap, after)
	return map[string]interface{}{"status": "ok", "updated": updated}, nil
}
