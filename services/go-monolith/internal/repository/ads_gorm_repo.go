package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

type adsGormRepo struct {
	db *gorm.DB
}

// NewAdsAdminGormRepository creates a GORM-backed AdsAdminRepository.
func NewAdsAdminGormRepository(db *gorm.DB) repositories.AdsAdminRepository {
	return &adsGormRepo{db: db}
}

func (r *adsGormRepo) ListActiveCampaigns(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("ad_campaigns").
		Where("UPPER(COALESCE(status,'ACTIVE')) IN ('ACTIVE','RUNNING','LIVE')").
		Order("id DESC").Limit(50).Find(&rows).Error
	return rows, err
}

func (r *adsGormRepo) GetContentTargetingMeta(ctx context.Context, contentID int64) (string, string, string) {
	var content struct {
		OriginalLanguageCode string
		ContentType          string
		Monetization         string
	}
	err := r.db.WithContext(ctx).Table("contents").
		Select(`COALESCE(original_language_code,'') AS original_language_code, COALESCE(content_type,'') AS content_type,
			COALESCE(NULLIF(BTRIM(monetization),''), NULLIF(BTRIM(access_type),''),
				CASE WHEN is_premium THEN 'SVOD' ELSE 'AVOD' END) AS monetization`).
		Where("id = ? AND UPPER(status) = 'PUBLISHED'", contentID).Scan(&content).Error
	if err != nil {
		return "", "", ""
	}
	return content.OriginalLanguageCode, content.ContentType, content.Monetization
}

func (r *adsGormRepo) GetContentVASTTag(ctx context.Context, contentID int64) (string, error) {
	var vastTagURL string
	err := r.db.WithContext(ctx).Table("contents").
		Select("COALESCE(vast_tag_url, '')").
		Where("id = ? AND UPPER(status) = 'PUBLISHED'", contentID).Scan(&vastTagURL).Error
	if err != nil {
		return "", err
	}
	return vastTagURL, nil
}

func (r *adsGormRepo) ListCampaigns(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("ad_campaigns").Order("id DESC").Limit(200).Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adsGormRepo) ListProviders(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("ad_providers").Order("id ASC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adsGormRepo) CreateProvider(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	now := time.Now().UTC()
	body["created_at"] = now
	body["updated_at"] = now
	err := r.db.WithContext(ctx).Table("ad_providers").Create(&body).Error
	return NormalizeRow(body), err
}

func (r *adsGormRepo) UpdateProvider(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	body["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Table("ad_providers").Where("id = ?", id).Updates(body).Error
}

func (r *adsGormRepo) GetAdPerformance(ctx context.Context) (totalEvents, impressions, clicks, revenuePaise int64) {
	r.db.WithContext(ctx).Table("ad_events").Count(&totalEvents)
	r.db.WithContext(ctx).Table("ad_events").Where("UPPER(COALESCE(event_type,''))='IMPRESSION'").Count(&impressions)
	r.db.WithContext(ctx).Table("ad_events").Where("UPPER(COALESCE(event_type,''))='CLICK'").Count(&clicks)
	r.db.WithContext(ctx).Table("ad_events").Select("COALESCE(SUM(COALESCE(revenue_paise,0)),0)").Scan(&revenuePaise)
	return totalEvents, impressions, clicks, revenuePaise
}

func (r *adsGormRepo) ListAdEvents(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("ad_events").Order("id DESC").Limit(200).Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *adsGormRepo) CreateAdEvent(ctx context.Context, body map[string]interface{}) error {
	if r.db == nil {
		return fmt.Errorf("database unavailable")
	}
	delete(body, "id")
	if sessionToken, _ := body["session_token"].(string); strings.TrimSpace(sessionToken) == "" {
		body["session_token"] = "ad-event-" + uuid.NewString()
	}
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = time.Now().UTC()
	}
	return r.db.WithContext(ctx).Table("ad_events").Create(&body).Error
}

func (r *adsGormRepo) IncrementCampaignImpressions(ctx context.Context, campaignID int64) error {
	return r.db.WithContext(ctx).Exec("UPDATE ad_campaigns SET impressions_delivered = COALESCE(impressions_delivered, 0) + 1 WHERE id = ?", campaignID).Error
}
