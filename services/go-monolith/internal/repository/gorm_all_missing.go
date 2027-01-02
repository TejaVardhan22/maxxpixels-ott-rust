package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

// ============================================================
// Series GORM Repository
// ============================================================
type GormSeriesRepository struct{ db *gorm.DB }

func NewGormSeriesRepository(db *gorm.DB) repositories.SeriesRepository {
	return &GormSeriesRepository{db: db}
}
func (r *GormSeriesRepository) WithDB(db *gorm.DB) repositories.SeriesRepository {
	return &GormSeriesRepository{db: db}
}
func (r *GormSeriesRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSeriesRepository) Create(ctx context.Context, s *models.Series) (int64, error) {
	if err := r.dbFor(ctx).Create(s).Error; err != nil {
		return 0, fmt.Errorf("series create: %w", err)
	}
	return s.ID, nil
}
func (r *GormSeriesRepository) GetByID(ctx context.Context, id int64) (*models.Series, error) {
	var s models.Series
	if err := r.dbFor(ctx).First(&s, id).Error; err != nil {
		return nil, fmt.Errorf("series get by id: %w", err)
	}
	return &s, nil
}
func (r *GormSeriesRepository) List(ctx context.Context, page, size int) ([]*models.Series, int64, error) {
	var items []*models.Series
	var total int64
	q := r.dbFor(ctx).Model(&models.Series{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("series count: %w", err)
	}
	offset := (page - 1) * size
	if offset < 0 { offset = 0 }
	if err := q.Order("id DESC").Limit(size).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("series list: %w", err)
	}
	return items, total, nil
}
func (r *GormSeriesRepository) Update(ctx context.Context, s *models.Series) error {
	if err := r.dbFor(ctx).Model(s).Updates(s).Error; err != nil {
		return fmt.Errorf("series update: %w", err)
	}
	return nil
}
func (r *GormSeriesRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Series{}, id).Error; err != nil {
		return fmt.Errorf("series delete: %w", err)
	}
	return nil
}

// ============================================================
// Season GORM Repository
// ============================================================
type GormSeasonRepository struct{ db *gorm.DB }

func NewGormSeasonRepository(db *gorm.DB) repositories.SeasonRepository {
	return &GormSeasonRepository{db: db}
}
func (r *GormSeasonRepository) WithDB(db *gorm.DB) repositories.SeasonRepository {
	return &GormSeasonRepository{db: db}
}
func (r *GormSeasonRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSeasonRepository) Create(ctx context.Context, s *models.Season) (int64, error) {
	if err := r.dbFor(ctx).Create(s).Error; err != nil {
		return 0, fmt.Errorf("season create: %w", err)
	}
	return s.ID, nil
}
func (r *GormSeasonRepository) GetByID(ctx context.Context, id int64) (*models.Season, error) {
	var s models.Season
	if err := r.dbFor(ctx).First(&s, id).Error; err != nil {
		return nil, fmt.Errorf("season get by id: %w", err)
	}
	return &s, nil
}
func (r *GormSeasonRepository) ListBySeries(ctx context.Context, seriesID int64) ([]*models.Season, error) {
	var items []*models.Season
	if err := r.dbFor(ctx).Where("series_id = ?", seriesID).Order("season_no ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("season list by series: %w", err)
	}
	return items, nil
}
func (r *GormSeasonRepository) Update(ctx context.Context, s *models.Season) error {
	if err := r.dbFor(ctx).Model(s).Updates(s).Error; err != nil {
		return fmt.Errorf("season update: %w", err)
	}
	return nil
}
func (r *GormSeasonRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Season{}, id).Error; err != nil {
		return fmt.Errorf("season delete: %w", err)
	}
	return nil
}

// ============================================================
// Episode GORM Repository
// ============================================================
type GormEpisodeRepository struct{ db *gorm.DB }

func NewGormEpisodeRepository(db *gorm.DB) repositories.EpisodeRepository {
	return &GormEpisodeRepository{db: db}
}
func (r *GormEpisodeRepository) WithDB(db *gorm.DB) repositories.EpisodeRepository {
	return &GormEpisodeRepository{db: db}
}
func (r *GormEpisodeRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormEpisodeRepository) Create(ctx context.Context, e *models.Episode) (int64, error) {
	if err := r.dbFor(ctx).Create(e).Error; err != nil {
		return 0, fmt.Errorf("episode create: %w", err)
	}
	return e.ID, nil
}
func (r *GormEpisodeRepository) GetByID(ctx context.Context, id int64) (*models.Episode, error) {
	var e models.Episode
	if err := r.dbFor(ctx).First(&e, id).Error; err != nil {
		return nil, fmt.Errorf("episode get by id: %w", err)
	}
	return &e, nil
}
func (r *GormEpisodeRepository) ListBySeason(ctx context.Context, seasonID int64) ([]*models.Episode, error) {
	var items []*models.Episode
	if err := r.dbFor(ctx).Where("season_id = ?", seasonID).Order("episode_no ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("episode list by season: %w", err)
	}
	return items, nil
}
func (r *GormEpisodeRepository) Update(ctx context.Context, e *models.Episode) error {
	if err := r.dbFor(ctx).Model(e).Updates(e).Error; err != nil {
		return fmt.Errorf("episode update: %w", err)
	}
	return nil
}
func (r *GormEpisodeRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Episode{}, id).Error; err != nil {
		return fmt.Errorf("episode delete: %w", err)
	}
	return nil
}

// ============================================================
// Device GORM Repository
// ============================================================
type GormDeviceRepository struct{ db *gorm.DB }

func NewGormDeviceRepository(db *gorm.DB) repositories.DeviceRepository {
	return &GormDeviceRepository{db: db}
}
func (r *GormDeviceRepository) WithDB(db *gorm.DB) repositories.DeviceRepository {
	return &GormDeviceRepository{db: db}
}
func (r *GormDeviceRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormDeviceRepository) Create(ctx context.Context, d *models.Device) (int64, error) {
	if err := r.dbFor(ctx).Create(d).Error; err != nil {
		return 0, fmt.Errorf("device create: %w", err)
	}
	return d.ID, nil
}
func (r *GormDeviceRepository) GetByID(ctx context.Context, id int64) (*models.Device, error) {
	var d models.Device
	if err := r.dbFor(ctx).First(&d, id).Error; err != nil {
		return nil, fmt.Errorf("device get by id: %w", err)
	}
	return &d, nil
}
func (r *GormDeviceRepository) GetByDeviceID(ctx context.Context, deviceID string) (*models.Device, error) {
	var d models.Device
	if err := r.dbFor(ctx).Where("device_id = ?", deviceID).First(&d).Error; err != nil {
		return nil, fmt.Errorf("device get by device_id: %w", err)
	}
	return &d, nil
}
func (r *GormDeviceRepository) ListByUser(ctx context.Context, userID int64) ([]*models.Device, error) {
	var items []*models.Device
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("device list by user: %w", err)
	}
	return items, nil
}
func (r *GormDeviceRepository) Update(ctx context.Context, d *models.Device) error {
	if err := r.dbFor(ctx).Model(d).Updates(d).Error; err != nil {
		return fmt.Errorf("device update: %w", err)
	}
	return nil
}
func (r *GormDeviceRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Device{}, id).Error; err != nil {
		return fmt.Errorf("device delete: %w", err)
	}
	return nil
}
func (r *GormDeviceRepository) Revoke(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Model(&models.Device{}).Where("id = ?", id).
		Updates(map[string]interface{}{"is_active": false}).Error; err != nil {
		return fmt.Errorf("device revoke: %w", err)
	}
	return nil
}

// ============================================================
// Profile GORM Repository
// ============================================================
type GormProfileRepository struct{ db *gorm.DB }

func NewGormProfileRepository(db *gorm.DB) repositories.ProfileRepository {
	return &GormProfileRepository{db: db}
}
func (r *GormProfileRepository) WithDB(db *gorm.DB) repositories.ProfileRepository {
	return &GormProfileRepository{db: db}
}
func (r *GormProfileRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormProfileRepository) Create(ctx context.Context, p *models.Profile) (int64, error) {
	if err := r.dbFor(ctx).Create(p).Error; err != nil {
		return 0, fmt.Errorf("profile create: %w", err)
	}
	return p.ID, nil
}
func (r *GormProfileRepository) GetByID(ctx context.Context, id int64) (*models.Profile, error) {
	var p models.Profile
	if err := r.dbFor(ctx).First(&p, id).Error; err != nil {
		return nil, fmt.Errorf("profile get by id: %w", err)
	}
	return &p, nil
}
func (r *GormProfileRepository) ListByUser(ctx context.Context, userID int64) ([]*models.Profile, error) {
	var items []*models.Profile
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("profile list by user: %w", err)
	}
	return items, nil
}
func (r *GormProfileRepository) Update(ctx context.Context, p *models.Profile) error {
	if err := r.dbFor(ctx).Model(p).Updates(p).Error; err != nil {
		return fmt.Errorf("profile update: %w", err)
	}
	return nil
}
func (r *GormProfileRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Profile{}, id).Error; err != nil {
		return fmt.Errorf("profile delete: %w", err)
	}
	return nil
}

// ============================================================
// RefreshToken GORM Repository
// ============================================================
type GormRefreshTokenRepository struct{ db *gorm.DB }

func NewGormRefreshTokenRepository(db *gorm.DB) *GormRefreshTokenRepository {
	return &GormRefreshTokenRepository{db: db}
}
func (r *GormRefreshTokenRepository) WithDB(db *gorm.DB) repositories.RefreshTokenRepository {
	return &GormRefreshTokenRepository{db: db}
}
func (r *GormRefreshTokenRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormRefreshTokenRepository) Create(ctx context.Context, rt *models.RefreshToken) (int64, error) {
	if err := r.dbFor(ctx).Create(rt).Error; err != nil {
		return 0, fmt.Errorf("refresh token create: %w", err)
	}
	return rt.ID, nil
}
func (r *GormRefreshTokenRepository) GetByToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var rt models.RefreshToken
	if err := r.dbFor(ctx).Where("token = ?", token).First(&rt).Error; err != nil {
		return nil, fmt.Errorf("refresh token get by token: %w", err)
	}
	return &rt, nil
}
func (r *GormRefreshTokenRepository) CreateRefreshSession(ctx context.Context, userID int64, sessionID, tokenHash string, expiresAt time.Time) error {
	if r.db == nil {
		return errors.New("database unavailable")
	}
	return r.dbFor(ctx).Table("refresh_tokens").Create(map[string]interface{}{
		"user_id": userID, "session_id": sessionID, "token": tokenHash,
		"expires_at": expiresAt, "revoked": false, "created_at": time.Now().UTC(),
	}).Error
}

func (r *GormRefreshTokenRepository) RotateRefreshSession(ctx context.Context, userID int64, sessionID, previousHash, nextHash string) (bool, error) {
	if r.db == nil {
		return false, errors.New("database unavailable")
	}
	var revoked bool
	err := r.dbFor(ctx).Raw(`
		UPDATE refresh_tokens
		SET revoked = token <> ?, token = CASE WHEN token = ? THEN ? ELSE token END
		WHERE user_id = ? AND session_id = ? AND COALESCE(revoked, FALSE) = FALSE AND expires_at > NOW()
		RETURNING revoked
	`, previousHash, previousHash, nextHash, userID, sessionID).Row().Scan(&revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil && !revoked, err
}

func (r *GormRefreshTokenRepository) RevokeRefreshSession(ctx context.Context, userID int64, sessionID string) error {
	if r.db == nil {
		return errors.New("database unavailable")
	}
	return r.dbFor(ctx).Table("refresh_tokens").
		Where("user_id = ? AND session_id = ?", userID, sessionID).
		Update("revoked", true).Error
}

func (r *GormRefreshTokenRepository) Revoke(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Model(&models.RefreshToken{}).Where("id = ?", id).
		Updates(map[string]interface{}{"revoked": true}).Error; err != nil {
		return fmt.Errorf("refresh token revoke: %w", err)
	}
	return nil
}
func (r *GormRefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID int64) error {
	if err := r.dbFor(ctx).Model(&models.RefreshToken{}).Where("user_id = ?", userID).
		Updates(map[string]interface{}{"revoked": true}).Error; err != nil {
		return fmt.Errorf("refresh token revoke all: %w", err)
	}
	return nil
}
func (r *GormRefreshTokenRepository) DeleteExpired(ctx context.Context) error {
	if err := r.dbFor(ctx).Where("expires_at < ?", time.Now()).Delete(&models.RefreshToken{}).Error; err != nil {
		return fmt.Errorf("refresh token delete expired: %w", err)
	}
	return nil
}

// ============================================================
// Payment GORM Repository
// ============================================================
type GormPaymentRepository struct{ db *gorm.DB }

func NewGormPaymentRepository(db *gorm.DB) repositories.PaymentRepository {
	return &GormPaymentRepository{db: db}
}
func (r *GormPaymentRepository) WithDB(db *gorm.DB) repositories.PaymentRepository {
	return &GormPaymentRepository{db: db}
}
func (r *GormPaymentRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormPaymentRepository) Create(ctx context.Context, p *models.Payment) (int64, error) {
	if err := r.dbFor(ctx).Create(p).Error; err != nil {
		return 0, fmt.Errorf("payment create: %w", err)
	}
	return p.ID, nil
}
func (r *GormPaymentRepository) GetByID(ctx context.Context, id int64) (*models.Payment, error) {
	var p models.Payment
	if err := r.dbFor(ctx).First(&p, id).Error; err != nil {
		return nil, fmt.Errorf("payment get by id: %w", err)
	}
	return &p, nil
}
func (r *GormPaymentRepository) GetByRazorpayOrderID(ctx context.Context, orderID string) (*models.Payment, error) {
	var p models.Payment
	if err := r.dbFor(ctx).Where("razorpay_order_id = ?", orderID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("payment get by razorpay order id: %w", err)
	}
	return &p, nil
}
func (r *GormPaymentRepository) ListByUser(ctx context.Context, userID int64, page, size int) ([]*models.Payment, int64, error) {
	var items []*models.Payment
	var total int64
	q := r.dbFor(ctx).Model(&models.Payment{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("payment count: %w", err)
	}
	offset := (page - 1) * size
	if offset < 0 { offset = 0 }
	if err := q.Order("created_at DESC").Limit(size).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("payment list: %w", err)
	}
	return items, total, nil
}
func (r *GormPaymentRepository) Update(ctx context.Context, p *models.Payment) error {
	if err := r.dbFor(ctx).Model(p).Updates(p).Error; err != nil {
		return fmt.Errorf("payment update: %w", err)
	}
	return nil
}

// ============================================================
// PaymentOrder GORM Repository
// ============================================================
type GormPaymentOrderRepository struct{ db *gorm.DB }

func NewGormPaymentOrderRepository(db *gorm.DB) repositories.PaymentOrderRepository {
	return &GormPaymentOrderRepository{db: db}
}
func (r *GormPaymentOrderRepository) WithDB(db *gorm.DB) repositories.PaymentOrderRepository {
	return &GormPaymentOrderRepository{db: db}
}
func (r *GormPaymentOrderRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormPaymentOrderRepository) Create(ctx context.Context, po *models.PaymentOrder) (int64, error) {
	if err := r.dbFor(ctx).Create(po).Error; err != nil {
		return 0, fmt.Errorf("payment order create: %w", err)
	}
	return po.ID, nil
}
func (r *GormPaymentOrderRepository) GetByRazorpayOrderID(ctx context.Context, orderID string) (*models.PaymentOrder, error) {
	var po models.PaymentOrder
	if err := r.dbFor(ctx).Where("razorpay_order_id = ?", orderID).First(&po).Error; err != nil {
		return nil, fmt.Errorf("payment order get by razorpay order id: %w", err)
	}
	return &po, nil
}
func (r *GormPaymentOrderRepository) Update(ctx context.Context, po *models.PaymentOrder) error {
	if err := r.dbFor(ctx).Model(po).Updates(po).Error; err != nil {
		return fmt.Errorf("payment order update: %w", err)
	}
	return nil
}

// ============================================================
// Coupon GORM Repository
// ============================================================
type GormCouponRepository struct{ db *gorm.DB }

func NewGormCouponRepository(db *gorm.DB) repositories.CouponRepository {
	return &GormCouponRepository{db: db}
}
func (r *GormCouponRepository) WithDB(db *gorm.DB) repositories.CouponRepository {
	return &GormCouponRepository{db: db}
}
func (r *GormCouponRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormCouponRepository) Create(ctx context.Context, c *models.Coupon) (int64, error) {
	if err := r.dbFor(ctx).Create(c).Error; err != nil {
		return 0, fmt.Errorf("coupon create: %w", err)
	}
	return c.ID, nil
}
func (r *GormCouponRepository) GetByID(ctx context.Context, id int64) (*models.Coupon, error) {
	var c models.Coupon
	if err := r.dbFor(ctx).First(&c, id).Error; err != nil {
		return nil, fmt.Errorf("coupon get by id: %w", err)
	}
	return &c, nil
}
func (r *GormCouponRepository) GetByCode(ctx context.Context, code string) (*models.Coupon, error) {
	var c models.Coupon
	if err := r.dbFor(ctx).Where("code = ?", code).First(&c).Error; err != nil {
		return nil, fmt.Errorf("coupon get by code: %w", err)
	}
	return &c, nil
}
func (r *GormCouponRepository) List(ctx context.Context, activeOnly bool) ([]*models.Coupon, error) {
	var items []*models.Coupon
	q := r.dbFor(ctx).Model(&models.Coupon{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("coupon list: %w", err)
	}
	return items, nil
}
func (r *GormCouponRepository) Update(ctx context.Context, c *models.Coupon) error {
	if err := r.dbFor(ctx).Model(c).Updates(c).Error; err != nil {
		return fmt.Errorf("coupon update: %w", err)
	}
	return nil
}
func (r *GormCouponRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Coupon{}, id).Error; err != nil {
		return fmt.Errorf("coupon delete: %w", err)
	}
	return nil
}
func (r *GormCouponRepository) IncrementUsage(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Model(&models.Coupon{}).Where("id = ?", id).
		UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error; err != nil {
		return fmt.Errorf("coupon increment usage: %w", err)
	}
	return nil
}

// ============================================================
// Subscription GORM Repository
// ============================================================
type GormSubscriptionRepository struct{ db *gorm.DB }

func NewGormSubscriptionRepository(db *gorm.DB) repositories.SubscriptionRepository {
	return &GormSubscriptionRepository{db: db}
}
func (r *GormSubscriptionRepository) WithDB(db *gorm.DB) repositories.SubscriptionRepository {
	return &GormSubscriptionRepository{db: db}
}
func (r *GormSubscriptionRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSubscriptionRepository) Create(ctx context.Context, s *models.Subscription) (int64, error) {
	if err := r.dbFor(ctx).Create(s).Error; err != nil {
		return 0, fmt.Errorf("subscription create: %w", err)
	}
	return s.ID, nil
}
func (r *GormSubscriptionRepository) GetByID(ctx context.Context, id int64) (*models.Subscription, error) {
	var s models.Subscription
	if err := r.dbFor(ctx).First(&s, id).Error; err != nil {
		return nil, fmt.Errorf("subscription get by id: %w", err)
	}
	return &s, nil
}
func (r *GormSubscriptionRepository) GetByUser(ctx context.Context, userID int64) (*models.Subscription, error) {
	var s models.Subscription
	if err := r.dbFor(ctx).Where("user_id = ? AND status = 'ACTIVE'", userID).First(&s).Error; err != nil {
		return nil, fmt.Errorf("subscription get by user: %w", err)
	}
	return &s, nil
}
func (r *GormSubscriptionRepository) ListByUser(ctx context.Context, userID int64) ([]*models.Subscription, error) {
	var items []*models.Subscription
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("subscription list by user: %w", err)
	}
	return items, nil
}
func (r *GormSubscriptionRepository) Update(ctx context.Context, s *models.Subscription) error {
	if err := r.dbFor(ctx).Model(s).Updates(s).Error; err != nil {
		return fmt.Errorf("subscription update: %w", err)
	}
	return nil
}
func (r *GormSubscriptionRepository) ExpireEnded(ctx context.Context) error {
	now := time.Now()
	var cols []string
	_ = r.dbFor(ctx).Raw(`
		SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'subscriptions'
		  AND column_name IN ('end_date', 'current_end_at')
	`).Scan(&cols).Error
	hasEndDate, hasCurrentEndAt := false, false
	for _, col := range cols {
		if col == "end_date" {
			hasEndDate = true
		} else if col == "current_end_at" {
			hasCurrentEndAt = true
		}
	}
	whereClause := "status = 'ACTIVE' AND end_date < ?"
	if hasEndDate && hasCurrentEndAt {
		whereClause = "status = 'ACTIVE' AND COALESCE(end_date, current_end_at) < ?"
	} else if !hasEndDate && hasCurrentEndAt {
		whereClause = "status = 'ACTIVE' AND current_end_at < ?"
	} else if !hasEndDate && !hasCurrentEndAt {
		return nil
	}
	if err := r.dbFor(ctx).Table("subscriptions").Where(whereClause, now).
		Updates(map[string]interface{}{"status": "EXPIRED", "updated_at": now}).Error; err != nil {
		return fmt.Errorf("subscription expire ended: %w", err)
	}
	return nil
}

// ============================================================
// TVODProduct GORM Repository
// ============================================================
type GormTVODProductRepository struct{ db *gorm.DB }

func NewGormTVODProductRepository(db *gorm.DB) repositories.TVODProductRepository {
	return &GormTVODProductRepository{db: db}
}
func (r *GormTVODProductRepository) WithDB(db *gorm.DB) repositories.TVODProductRepository {
	return &GormTVODProductRepository{db: db}
}
func (r *GormTVODProductRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormTVODProductRepository) Create(ctx context.Context, p *models.TVODProduct) (int64, error) {
	if err := r.dbFor(ctx).Create(p).Error; err != nil {
		return 0, fmt.Errorf("tvod product create: %w", err)
	}
	return p.ID, nil
}
func (r *GormTVODProductRepository) GetByID(ctx context.Context, id int64) (*models.TVODProduct, error) {
	var p models.TVODProduct
	if err := r.dbFor(ctx).First(&p, id).Error; err != nil {
		return nil, fmt.Errorf("tvod product get by id: %w", err)
	}
	return &p, nil
}
func (r *GormTVODProductRepository) GetByContentID(ctx context.Context, contentID int64) (*models.TVODProduct, error) {
	var p models.TVODProduct
	if err := r.dbFor(ctx).Where("content_id = ?", contentID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("tvod product get by content id: %w", err)
	}
	return &p, nil
}
func (r *GormTVODProductRepository) List(ctx context.Context, activeOnly bool) ([]*models.TVODProduct, error) {
	var items []*models.TVODProduct
	q := r.dbFor(ctx).Model(&models.TVODProduct{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("tvod product list: %w", err)
	}
	return items, nil
}
func (r *GormTVODProductRepository) Update(ctx context.Context, p *models.TVODProduct) error {
	if err := r.dbFor(ctx).Model(p).Updates(p).Error; err != nil {
		return fmt.Errorf("tvod product update: %w", err)
	}
	return nil
}
func (r *GormTVODProductRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.TVODProduct{}, id).Error; err != nil {
		return fmt.Errorf("tvod product delete: %w", err)
	}
	return nil
}

// ============================================================
// ContentPurchase GORM Repository
// ============================================================
type GormContentPurchaseRepository struct{ db *gorm.DB }

func NewGormContentPurchaseRepository(db *gorm.DB) repositories.ContentPurchaseRepository {
	return &GormContentPurchaseRepository{db: db}
}
func (r *GormContentPurchaseRepository) WithDB(db *gorm.DB) repositories.ContentPurchaseRepository {
	return &GormContentPurchaseRepository{db: db}
}
func (r *GormContentPurchaseRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormContentPurchaseRepository) Create(ctx context.Context, cp *models.ContentPurchase) (int64, error) {
	if err := r.dbFor(ctx).Create(cp).Error; err != nil {
		return 0, fmt.Errorf("content purchase create: %w", err)
	}
	return cp.ID, nil
}
func (r *GormContentPurchaseRepository) GetByID(ctx context.Context, id int64) (*models.ContentPurchase, error) {
	var cp models.ContentPurchase
	if err := r.dbFor(ctx).First(&cp, id).Error; err != nil {
		return nil, fmt.Errorf("content purchase get by id: %w", err)
	}
	return &cp, nil
}
func (r *GormContentPurchaseRepository) ListByUser(ctx context.Context, userID int64) ([]*models.ContentPurchase, error) {
	var items []*models.ContentPurchase
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("content purchase list by user: %w", err)
	}
	return items, nil
}

// ============================================================
// PlaybackSession GORM Repository
// ============================================================
type GormPlaybackSessionRepository struct{ db *gorm.DB }

func NewGormPlaybackSessionRepository(db *gorm.DB) repositories.PlaybackSessionRepository {
	return &GormPlaybackSessionRepository{db: db}
}
func (r *GormPlaybackSessionRepository) WithDB(db *gorm.DB) repositories.PlaybackSessionRepository {
	return &GormPlaybackSessionRepository{db: db}
}
func (r *GormPlaybackSessionRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormPlaybackSessionRepository) Create(ctx context.Context, ps *models.PlaybackSession) (int64, error) {
	if err := r.dbFor(ctx).Create(ps).Error; err != nil {
		return 0, fmt.Errorf("playback session create: %w", err)
	}
	return ps.ID, nil
}
func (r *GormPlaybackSessionRepository) GetByID(ctx context.Context, id int64) (*models.PlaybackSession, error) {
	var ps models.PlaybackSession
	if err := r.dbFor(ctx).First(&ps, id).Error; err != nil {
		return nil, fmt.Errorf("playback session get by id: %w", err)
	}
	return &ps, nil
}
func (r *GormPlaybackSessionRepository) GetBySessionID(ctx context.Context, sessionID string) (*models.PlaybackSession, error) {
	var ps models.PlaybackSession
	if err := r.dbFor(ctx).Where("session_id = ?", sessionID).First(&ps).Error; err != nil {
		return nil, fmt.Errorf("playback session get by session id: %w", err)
	}
	return &ps, nil
}
func (r *GormPlaybackSessionRepository) Update(ctx context.Context, ps *models.PlaybackSession) error {
	if err := r.dbFor(ctx).Model(ps).Updates(ps).Error; err != nil {
		return fmt.Errorf("playback session update: %w", err)
	}
	return nil
}
func (r *GormPlaybackSessionRepository) Stop(ctx context.Context, sessionID string) error {
	if err := r.dbFor(ctx).Model(&models.PlaybackSession{}).Where("session_id = ?", sessionID).
		Updates(map[string]interface{}{"completed": true}).Error; err != nil {
		return fmt.Errorf("playback session stop: %w", err)
	}
	return nil
}

// ============================================================
// UserInteraction GORM Repository
// ============================================================
type GormUserInteractionRepository struct{ db *gorm.DB }

func NewGormUserInteractionRepository(db *gorm.DB) repositories.UserInteractionRepository {
	return &GormUserInteractionRepository{db: db}
}
func (r *GormUserInteractionRepository) WithDB(db *gorm.DB) repositories.UserInteractionRepository {
	return &GormUserInteractionRepository{db: db}
}
func (r *GormUserInteractionRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormUserInteractionRepository) Create(ctx context.Context, ui *models.UserInteraction) (int64, error) {
	if err := r.dbFor(ctx).Create(ui).Error; err != nil {
		return 0, fmt.Errorf("user interaction create: %w", err)
	}
	return ui.ID, nil
}
func (r *GormUserInteractionRepository) ListByUser(ctx context.Context, userID int64, limit int) ([]*models.UserInteraction, error) {
	var items []*models.UserInteraction
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("user interaction list by user: %w", err)
	}
	return items, nil
}

// ============================================================
// Watchlist GORM Repository
// ============================================================
type GormWatchlistRepository struct{ db *gorm.DB }

func NewGormWatchlistRepository(db *gorm.DB) repositories.WatchlistRepository {
	return &GormWatchlistRepository{db: db}
}
func (r *GormWatchlistRepository) WithDB(db *gorm.DB) repositories.WatchlistRepository {
	return &GormWatchlistRepository{db: db}
}
func (r *GormWatchlistRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormWatchlistRepository) Create(ctx context.Context, wl *models.Watchlist) (int64, error) {
	if err := r.dbFor(ctx).Create(wl).Error; err != nil {
		return 0, fmt.Errorf("watchlist create: %w", err)
	}
	return wl.ID, nil
}
func (r *GormWatchlistRepository) GetByID(ctx context.Context, id int64) (*models.Watchlist, error) {
	var wl models.Watchlist
	if err := r.dbFor(ctx).First(&wl, id).Error; err != nil {
		return nil, fmt.Errorf("watchlist get by id: %w", err)
	}
	return &wl, nil
}
func (r *GormWatchlistRepository) GetByUserAndContent(ctx context.Context, userID, contentID int64) (*models.Watchlist, error) {
	var wl models.Watchlist
	if err := r.dbFor(ctx).Where("user_id = ? AND content_id = ?", userID, contentID).First(&wl).Error; err != nil {
		return nil, fmt.Errorf("watchlist get by user and content: %w", err)
	}
	return &wl, nil
}
func (r *GormWatchlistRepository) ListByUser(ctx context.Context, userID int64) ([]*models.Watchlist, error) {
	var items []*models.Watchlist
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("watchlist list by user: %w", err)
	}
	return items, nil
}
func (r *GormWatchlistRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Watchlist{}, id).Error; err != nil {
		return fmt.Errorf("watchlist delete: %w", err)
	}
	return nil
}
func (r *GormWatchlistRepository) DeleteByUserAndContent(ctx context.Context, userID, contentID int64) error {
	if err := r.dbFor(ctx).Where("user_id = ? AND content_id = ?", userID, contentID).Delete(&models.Watchlist{}).Error; err != nil {
		return fmt.Errorf("watchlist delete by user and content: %w", err)
	}
	return nil
}

// ============================================================
// LiveChannel GORM Repository
// ============================================================
type GormLiveChannelRepository struct{ db *gorm.DB }

func NewGormLiveChannelRepository(db *gorm.DB) repositories.LiveChannelRepository {
	return &GormLiveChannelRepository{db: db}
}
func (r *GormLiveChannelRepository) WithDB(db *gorm.DB) repositories.LiveChannelRepository {
	return &GormLiveChannelRepository{db: db}
}
func (r *GormLiveChannelRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormLiveChannelRepository) Create(ctx context.Context, lc *models.LiveChannel) (int64, error) {
	if err := r.dbFor(ctx).Create(lc).Error; err != nil {
		return 0, fmt.Errorf("live channel create: %w", err)
	}
	return lc.ID, nil
}
func (r *GormLiveChannelRepository) GetByID(ctx context.Context, id int64) (*models.LiveChannel, error) {
	var lc models.LiveChannel
	if err := r.dbFor(ctx).First(&lc, id).Error; err != nil {
		return nil, fmt.Errorf("live channel get by id: %w", err)
	}
	return &lc, nil
}
func (r *GormLiveChannelRepository) GetBySlug(ctx context.Context, slug string) (*models.LiveChannel, error) {
	var lc models.LiveChannel
	if err := r.dbFor(ctx).Where("slug = ?", slug).First(&lc).Error; err != nil {
		return nil, fmt.Errorf("live channel get by slug: %w", err)
	}
	return &lc, nil
}
func (r *GormLiveChannelRepository) List(ctx context.Context, activeOnly bool) ([]*models.LiveChannel, error) {
	var items []*models.LiveChannel
	q := r.dbFor(ctx).Model(&models.LiveChannel{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Order("display_order ASC NULLS LAST, id ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("live channel list: %w", err)
	}
	return items, nil
}
func (r *GormLiveChannelRepository) Update(ctx context.Context, lc *models.LiveChannel) error {
	if err := r.dbFor(ctx).Model(lc).Updates(lc).Error; err != nil {
		return fmt.Errorf("live channel update: %w", err)
	}
	return nil
}
func (r *GormLiveChannelRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.LiveChannel{}, id).Error; err != nil {
		return fmt.Errorf("live channel delete: %w", err)
	}
	return nil
}

// ============================================================
// LiveEvent GORM Repository
// ============================================================
type GormLiveEventRepository struct{ db *gorm.DB }

func NewGormLiveEventRepository(db *gorm.DB) repositories.LiveEventRepository {
	return &GormLiveEventRepository{db: db}
}
func (r *GormLiveEventRepository) WithDB(db *gorm.DB) repositories.LiveEventRepository {
	return &GormLiveEventRepository{db: db}
}
func (r *GormLiveEventRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormLiveEventRepository) Create(ctx context.Context, le *models.LiveEvent) (int64, error) {
	if err := r.dbFor(ctx).Create(le).Error; err != nil {
		return 0, fmt.Errorf("live event create: %w", err)
	}
	return le.ID, nil
}
func (r *GormLiveEventRepository) GetByID(ctx context.Context, id int64) (*models.LiveEvent, error) {
	var le models.LiveEvent
	if err := r.dbFor(ctx).First(&le, id).Error; err != nil {
		return nil, fmt.Errorf("live event get by id: %w", err)
	}
	return &le, nil
}
func (r *GormLiveEventRepository) GetBySlug(ctx context.Context, slug string) (*models.LiveEvent, error) {
	var le models.LiveEvent
	if err := r.dbFor(ctx).Where("slug = ?", slug).First(&le).Error; err != nil {
		return nil, fmt.Errorf("live event get by slug: %w", err)
	}
	return &le, nil
}
func (r *GormLiveEventRepository) List(ctx context.Context, activeOnly bool) ([]*models.LiveEvent, error) {
	var items []*models.LiveEvent
	q := r.dbFor(ctx).Model(&models.LiveEvent{})
	if activeOnly {
		q = q.Where("is_premium = ? OR status = ?", true, "SCHEDULED")
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("live event list: %w", err)
	}
	return items, nil
}
func (r *GormLiveEventRepository) Update(ctx context.Context, le *models.LiveEvent) error {
	if err := r.dbFor(ctx).Model(le).Updates(le).Error; err != nil {
		return fmt.Errorf("live event update: %w", err)
	}
	return nil
}
func (r *GormLiveEventRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.LiveEvent{}, id).Error; err != nil {
		return fmt.Errorf("live event delete: %w", err)
	}
	return nil
}

// ============================================================
// AdCampaign GORM Repository
// ============================================================
type GormAdCampaignRepository struct{ db *gorm.DB }

func NewGormAdCampaignRepository(db *gorm.DB) repositories.AdCampaignRepository {
	return &GormAdCampaignRepository{db: db}
}
func (r *GormAdCampaignRepository) WithDB(db *gorm.DB) repositories.AdCampaignRepository {
	return &GormAdCampaignRepository{db: db}
}
func (r *GormAdCampaignRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormAdCampaignRepository) Create(ctx context.Context, ac *models.AdCampaign) (int64, error) {
	if err := r.dbFor(ctx).Create(ac).Error; err != nil {
		return 0, fmt.Errorf("ad campaign create: %w", err)
	}
	return ac.ID, nil
}
func (r *GormAdCampaignRepository) GetByID(ctx context.Context, id int64) (*models.AdCampaign, error) {
	var ac models.AdCampaign
	if err := r.dbFor(ctx).First(&ac, id).Error; err != nil {
		return nil, fmt.Errorf("ad campaign get by id: %w", err)
	}
	return &ac, nil
}
func (r *GormAdCampaignRepository) List(ctx context.Context, activeOnly bool) ([]*models.AdCampaign, error) {
	var items []*models.AdCampaign
	q := r.dbFor(ctx).Model(&models.AdCampaign{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("ad campaign list: %w", err)
	}
	return items, nil
}
func (r *GormAdCampaignRepository) Update(ctx context.Context, ac *models.AdCampaign) error {
	if err := r.dbFor(ctx).Model(ac).Updates(ac).Error; err != nil {
		return fmt.Errorf("ad campaign update: %w", err)
	}
	return nil
}
func (r *GormAdCampaignRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.AdCampaign{}, id).Error; err != nil {
		return fmt.Errorf("ad campaign delete: %w", err)
	}
	return nil
}

// ============================================================
// AdPlacement GORM Repository
// ============================================================
type GormAdPlacementRepository struct{ db *gorm.DB }

func NewGormAdPlacementRepository(db *gorm.DB) repositories.AdPlacementRepository {
	return &GormAdPlacementRepository{db: db}
}
func (r *GormAdPlacementRepository) WithDB(db *gorm.DB) repositories.AdPlacementRepository {
	return &GormAdPlacementRepository{db: db}
}
func (r *GormAdPlacementRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormAdPlacementRepository) Create(ctx context.Context, ap *models.AdPlacement) (int64, error) {
	if err := r.dbFor(ctx).Create(ap).Error; err != nil {
		return 0, fmt.Errorf("ad placement create: %w", err)
	}
	return ap.ID, nil
}
func (r *GormAdPlacementRepository) GetByID(ctx context.Context, id int64) (*models.AdPlacement, error) {
	var ap models.AdPlacement
	if err := r.dbFor(ctx).First(&ap, id).Error; err != nil {
		return nil, fmt.Errorf("ad placement get by id: %w", err)
	}
	return &ap, nil
}
func (r *GormAdPlacementRepository) List(ctx context.Context, activeOnly bool) ([]*models.AdPlacement, error) {
	var items []*models.AdPlacement
	q := r.dbFor(ctx).Model(&models.AdPlacement{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("ad placement list: %w", err)
	}
	return items, nil
}
func (r *GormAdPlacementRepository) Update(ctx context.Context, ap *models.AdPlacement) error {
	if err := r.dbFor(ctx).Model(ap).Updates(ap).Error; err != nil {
		return fmt.Errorf("ad placement update: %w", err)
	}
	return nil
}
func (r *GormAdPlacementRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.AdPlacement{}, id).Error; err != nil {
		return fmt.Errorf("ad placement delete: %w", err)
	}
	return nil
}

// ============================================================
// AdEvent GORM Repository
// ============================================================
type GormAdEventRepository struct{ db *gorm.DB }

func NewGormAdEventRepository(db *gorm.DB) repositories.AdEventRepository {
	return &GormAdEventRepository{db: db}
}
func (r *GormAdEventRepository) WithDB(db *gorm.DB) repositories.AdEventRepository {
	return &GormAdEventRepository{db: db}
}
func (r *GormAdEventRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormAdEventRepository) Create(ctx context.Context, ae *models.AdEvent) (int64, error) {
	if err := r.dbFor(ctx).Create(ae).Error; err != nil {
		return 0, fmt.Errorf("ad event create: %w", err)
	}
	return ae.ID, nil
}
func (r *GormAdEventRepository) List(ctx context.Context, placementID *int64, limit int) ([]*models.AdEvent, error) {
	var items []*models.AdEvent
	q := r.dbFor(ctx).Model(&models.AdEvent{})
	if placementID != nil {
		q = q.Where("placement_id = ?", *placementID)
	}
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("ad event list: %w", err)
	}
	return items, nil
}

// ============================================================
// ProducerProfile GORM Repository
// ============================================================
type GormProducerProfileRepository struct {
 db *gorm.DB
 keys *fieldcrypto.Ring
}

func NewGormProducerProfileRepository(db *gorm.DB, keys *fieldcrypto.Ring) repositories.ProducerProfileRepository {
	return &GormProducerProfileRepository{db: db, keys: keys}
}
func (r *GormProducerProfileRepository) WithDB(db *gorm.DB) repositories.ProducerProfileRepository {
	return &GormProducerProfileRepository{db: db, keys: r.keys}
}
func (r *GormProducerProfileRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormProducerProfileRepository) seal(pp *models.ProducerProfile) models.ProducerProfile {
 protected := *pp
 protected.AadharNumber = r.keys.SealString("producer_profiles", "aadhar_number", pp.AadharNumber)
 protected.PanNumber = r.keys.SealString("producer_profiles", "pan_number", pp.PanNumber)
 protected.GstNumber = r.keys.SealString("producer_profiles", "gst_number", pp.GstNumber)
 protected.BankAccountNumber = r.keys.SealString("producer_profiles", "bank_account_number", pp.BankAccountNumber)
 protected.BankName = r.keys.SealString("producer_profiles", "bank_name", pp.BankName)
 protected.IfscCode = r.keys.SealString("producer_profiles", "ifsc_code", pp.IfscCode)
 protected.BankIfsc = r.keys.SealString("producer_profiles", "bank_ifsc", pp.BankIfsc)
 return protected
}
func (r *GormProducerProfileRepository) Create(ctx context.Context, pp *models.ProducerProfile) (int64, error) {
	protected := r.seal(pp)
	if err := r.dbFor(ctx).Create(&protected).Error; err != nil {
		return 0, fmt.Errorf("producer profile create: %w", err)
	}
	pp.ID = protected.ID
	return pp.ID, nil
}
func (r *GormProducerProfileRepository) GetByID(ctx context.Context, id int64) (*models.ProducerProfile, error) {
	var pp models.ProducerProfile
	if err := r.dbFor(ctx).First(&pp, id).Error; err != nil {
		return nil, fmt.Errorf("producer profile get by id: %w", err)
	}
	return &pp, nil
}
func (r *GormProducerProfileRepository) GetByUserID(ctx context.Context, userID int64) (*models.ProducerProfile, error) {
	var pp models.ProducerProfile
	if err := r.dbFor(ctx).Where("user_id = ?", userID).First(&pp).Error; err != nil {
		return nil, fmt.Errorf("producer profile get by user id: %w", err)
	}
	return &pp, nil
}
func (r *GormProducerProfileRepository) List(ctx context.Context, activeOnly bool) ([]*models.ProducerProfile, error) {
	var items []*models.ProducerProfile
	q := r.dbFor(ctx).Model(&models.ProducerProfile{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("producer profile list: %w", err)
	}
	return items, nil
}
func (r *GormProducerProfileRepository) Update(ctx context.Context, pp *models.ProducerProfile) error {
	protected := r.seal(pp)
	if err := r.dbFor(ctx).Model(pp).Updates(&protected).Error; err != nil {
		return fmt.Errorf("producer profile update: %w", err)
	}
	return nil
}
func (r *GormProducerProfileRepository) UpdateKYCStatus(ctx context.Context, id int64, status string) error {
	if err := r.dbFor(ctx).Model(&models.ProducerProfile{}).Where("id = ?", id).
		Updates(map[string]interface{}{"kyc_status": status, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("producer profile update kyc: %w", err)
	}
	return nil
}
func (r *GormProducerProfileRepository) ToggleStatus(ctx context.Context, id int64, active bool) error {
	if err := r.dbFor(ctx).Model(&models.ProducerProfile{}).Where("id = ?", id).
		Updates(map[string]interface{}{"is_active": active, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("producer profile toggle status: %w", err)
	}
	return nil
}

// ============================================================
// MarketingAgent GORM Repository
// ============================================================
type GormMarketingAgentRepository struct {
 db *gorm.DB
 keys *fieldcrypto.Ring
}

func NewGormMarketingAgentRepository(db *gorm.DB, keys *fieldcrypto.Ring) repositories.MarketingAgentRepository {
	return &GormMarketingAgentRepository{db: db, keys: keys}
}
func (r *GormMarketingAgentRepository) WithDB(db *gorm.DB) repositories.MarketingAgentRepository {
	return &GormMarketingAgentRepository{db: db, keys: r.keys}
}
func (r *GormMarketingAgentRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormMarketingAgentRepository) seal(ma *models.MarketingAgent) models.MarketingAgent {
 protected := *ma
 protected.AadhaarNumber = r.keys.SealString("marketing_agents", "aadhaar_number", ma.AadhaarNumber)
 protected.PanNumber = r.keys.SealString("marketing_agents", "pan_number", ma.PanNumber)
 return protected
}
func (r *GormMarketingAgentRepository) Create(ctx context.Context, ma *models.MarketingAgent) (int64, error) {
	protected := r.seal(ma)
	if err := r.dbFor(ctx).Create(&protected).Error; err != nil {
		return 0, fmt.Errorf("marketing agent create: %w", err)
	}
	ma.ID = protected.ID
	return ma.ID, nil
}
func (r *GormMarketingAgentRepository) GetByID(ctx context.Context, id int64) (*models.MarketingAgent, error) {
	var ma models.MarketingAgent
	if err := r.dbFor(ctx).First(&ma, id).Error; err != nil {
		return nil, fmt.Errorf("marketing agent get by id: %w", err)
	}
	return &ma, nil
}
func (r *GormMarketingAgentRepository) GetByCode(ctx context.Context, code string) (*models.MarketingAgent, error) {
	var ma models.MarketingAgent
	if err := r.dbFor(ctx).Where("agent_code = ?", code).First(&ma).Error; err != nil {
		return nil, fmt.Errorf("marketing agent get by code: %w", err)
	}
	return &ma, nil
}
func (r *GormMarketingAgentRepository) List(ctx context.Context, activeOnly bool) ([]*models.MarketingAgent, error) {
	var items []*models.MarketingAgent
	q := r.dbFor(ctx).Model(&models.MarketingAgent{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("marketing agent list: %w", err)
	}
	return items, nil
}
func (r *GormMarketingAgentRepository) Update(ctx context.Context, ma *models.MarketingAgent) error {
	protected := r.seal(ma)
	if err := r.dbFor(ctx).Model(ma).Updates(&protected).Error; err != nil {
		return fmt.Errorf("marketing agent update: %w", err)
	}
	return nil
}
func (r *GormMarketingAgentRepository) ToggleStatus(ctx context.Context, id int64, active bool) error {
	status := "ACTIVE"
	if !active {
		status = "INACTIVE"
	}
	if err := r.dbFor(ctx).Model(&models.MarketingAgent{}).Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("marketing agent toggle status: %w", err)
	}
	return nil
}

// ============================================================
// IntroVideo GORM Repository
// ============================================================
type GormIntroVideoRepository struct{ db *gorm.DB }

func NewGormIntroVideoRepository(db *gorm.DB) repositories.IntroVideoRepository {
	return &GormIntroVideoRepository{db: db}
}
func (r *GormIntroVideoRepository) WithDB(db *gorm.DB) repositories.IntroVideoRepository {
	return &GormIntroVideoRepository{db: db}
}
func (r *GormIntroVideoRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormIntroVideoRepository) Create(ctx context.Context, iv *models.IntroVideo) (int64, error) {
	if err := r.dbFor(ctx).Create(iv).Error; err != nil {
		return 0, fmt.Errorf("intro video create: %w", err)
	}
	return iv.ID, nil
}
func (r *GormIntroVideoRepository) GetByID(ctx context.Context, id int64) (*models.IntroVideo, error) {
	var iv models.IntroVideo
	if err := r.dbFor(ctx).First(&iv, id).Error; err != nil {
		return nil, fmt.Errorf("intro video get by id: %w", err)
	}
	return &iv, nil
}
func (r *GormIntroVideoRepository) GetActive(ctx context.Context) (*models.IntroVideo, error) {
	var iv models.IntroVideo
	if err := r.dbFor(ctx).Where("is_active = ?", true).Order("display_order ASC, id DESC").First(&iv).Error; err != nil {
		return nil, fmt.Errorf("intro video get active: %w", err)
	}
	return &iv, nil
}
func (r *GormIntroVideoRepository) List(ctx context.Context) ([]*models.IntroVideo, error) {
	var items []*models.IntroVideo
	if err := r.dbFor(ctx).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("intro video list: %w", err)
	}
	return items, nil
}
func (r *GormIntroVideoRepository) Update(ctx context.Context, iv *models.IntroVideo) error {
	if err := r.dbFor(ctx).Model(iv).Updates(iv).Error; err != nil {
		return fmt.Errorf("intro video update: %w", err)
	}
	return nil
}
func (r *GormIntroVideoRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.IntroVideo{}, id).Error; err != nil {
		return fmt.Errorf("intro video delete: %w", err)
	}
	return nil
}
func (r *GormIntroVideoRepository) Activate(ctx context.Context, id int64) error {
	tx := r.dbFor(ctx).Begin()
	if tx.Error != nil { return fmt.Errorf("begin: %w", tx.Error) }
	if err := tx.Model(&models.IntroVideo{}).Update("is_default", false).Error; err != nil {
		tx.Rollback(); return fmt.Errorf("intro video deactivate all: %w", err)
	}
	if err := tx.Model(&models.IntroVideo{}).Where("id = ?", id).Updates(map[string]interface{}{"is_default": true, "is_active": true}).Error; err != nil {
		tx.Rollback(); return fmt.Errorf("intro video activate: %w", err)
	}
	return tx.Commit().Error
}

// ============================================================
// PortalBanner GORM Repository
// ============================================================
type GormPortalBannerRepository struct{ db *gorm.DB }

func NewGormPortalBannerRepository(db *gorm.DB) repositories.PortalBannerRepository {
	return &GormPortalBannerRepository{db: db}
}
func (r *GormPortalBannerRepository) WithDB(db *gorm.DB) repositories.PortalBannerRepository {
	return &GormPortalBannerRepository{db: db}
}
func (r *GormPortalBannerRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormPortalBannerRepository) Create(ctx context.Context, pb *models.PortalBanner) (int64, error) {
	if err := r.dbFor(ctx).Create(pb).Error; err != nil {
		return 0, fmt.Errorf("portal banner create: %w", err)
	}
	return pb.ID, nil
}
func (r *GormPortalBannerRepository) GetByID(ctx context.Context, id int64) (*models.PortalBanner, error) {
	var pb models.PortalBanner
	if err := r.dbFor(ctx).First(&pb, id).Error; err != nil {
		return nil, fmt.Errorf("portal banner get by id: %w", err)
	}
	return &pb, nil
}
func (r *GormPortalBannerRepository) List(ctx context.Context, activeOnly bool, language string) ([]*models.PortalBanner, error) {
	var items []*models.PortalBanner
	q := r.dbFor(ctx).Model(&models.PortalBanner{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	// Filter portal banners by language/portal
	if p := strings.TrimSpace(language); p != "" && !strings.EqualFold(p, "ALL") {
		q = q.Where("UPPER(portal_key) LIKE ?", "%"+p+"%")
	}
	if err := q.Order("display_order ASC, created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("portal banner list: %w", err)
	}
	return items, nil
}
func (r *GormPortalBannerRepository) Update(ctx context.Context, pb *models.PortalBanner) error {
	if err := r.dbFor(ctx).Model(pb).Updates(pb).Error; err != nil {
		return fmt.Errorf("portal banner update: %w", err)
	}
	return nil
}
func (r *GormPortalBannerRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.PortalBanner{}, id).Error; err != nil {
		return fmt.Errorf("portal banner delete: %w", err)
	}
	return nil
}
func (r *GormPortalBannerRepository) ToggleStatus(ctx context.Context, id int64, active bool) error {
	if err := r.dbFor(ctx).Model(&models.PortalBanner{}).Where("id = ?", id).
		Updates(map[string]interface{}{"is_active": active, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("portal banner toggle status: %w", err)
	}
	return nil
}

// ============================================================
// LegalPage GORM Repository
// ============================================================
type GormLegalPageRepository struct{ db *gorm.DB }

func NewGormLegalPageRepository(db *gorm.DB) repositories.LegalPageRepository {
	return &GormLegalPageRepository{db: db}
}
func (r *GormLegalPageRepository) WithDB(db *gorm.DB) repositories.LegalPageRepository {
	return &GormLegalPageRepository{db: db}
}
func (r *GormLegalPageRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormLegalPageRepository) Create(ctx context.Context, lp *models.LegalPage) (int64, error) {
	if err := r.dbFor(ctx).Create(lp).Error; err != nil {
		return 0, fmt.Errorf("legal page create: %w", err)
	}
	return lp.ID, nil
}
func (r *GormLegalPageRepository) GetByID(ctx context.Context, id int64) (*models.LegalPage, error) {
	var lp models.LegalPage
	if err := r.dbFor(ctx).First(&lp, id).Error; err != nil {
		return nil, fmt.Errorf("legal page get by id: %w", err)
	}
	return &lp, nil
}
func (r *GormLegalPageRepository) GetBySlug(ctx context.Context, slug string) (*models.LegalPage, error) {
	var lp models.LegalPage
	if err := r.dbFor(ctx).Where("slug = ?", slug).First(&lp).Error; err != nil {
		return nil, fmt.Errorf("legal page get by slug: %w", err)
	}
	return &lp, nil
}
func (r *GormLegalPageRepository) List(ctx context.Context, activeOnly bool) ([]*models.LegalPage, error) {
	var items []*models.LegalPage
	q := r.dbFor(ctx).Model(&models.LegalPage{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("legal page list: %w", err)
	}
	return items, nil
}
func (r *GormLegalPageRepository) Update(ctx context.Context, lp *models.LegalPage) error {
	if err := r.dbFor(ctx).Model(lp).Updates(lp).Error; err != nil {
		return fmt.Errorf("legal page update: %w", err)
	}
	return nil
}
func (r *GormLegalPageRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.LegalPage{}, id).Error; err != nil {
		return fmt.Errorf("legal page delete: %w", err)
	}
	return nil
}

// ============================================================
// Page GORM Repository
// ============================================================
type GormPageRepository struct{ db *gorm.DB }

func NewGormPageRepository(db *gorm.DB) repositories.PageRepository {
	return &GormPageRepository{db: db}
}
func (r *GormPageRepository) WithDB(db *gorm.DB) repositories.PageRepository {
	return &GormPageRepository{db: db}
}
func (r *GormPageRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormPageRepository) Create(ctx context.Context, p *models.Page) (int64, error) {
	if err := r.dbFor(ctx).Create(p).Error; err != nil {
		return 0, fmt.Errorf("page create: %w", err)
	}
	return p.ID, nil
}
func (r *GormPageRepository) GetByID(ctx context.Context, id int64) (*models.Page, error) {
	var p models.Page
	if err := r.dbFor(ctx).First(&p, id).Error; err != nil {
		return nil, fmt.Errorf("page get by id: %w", err)
	}
	return &p, nil
}
func (r *GormPageRepository) GetBySlug(ctx context.Context, slug string) (*models.Page, error) {
	var p models.Page
	if err := r.dbFor(ctx).Where("slug = ?", slug).First(&p).Error; err != nil {
		return nil, fmt.Errorf("page get by slug: %w", err)
	}
	return &p, nil
}
func (r *GormPageRepository) List(ctx context.Context, activeOnly bool) ([]*models.Page, error) {
	var items []*models.Page
	q := r.dbFor(ctx).Model(&models.Page{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("page list: %w", err)
	}
	return items, nil
}
func (r *GormPageRepository) Update(ctx context.Context, p *models.Page) error {
	if err := r.dbFor(ctx).Model(p).Updates(p).Error; err != nil {
		return fmt.Errorf("page update: %w", err)
	}
	return nil
}
func (r *GormPageRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Page{}, id).Error; err != nil {
		return fmt.Errorf("page delete: %w", err)
	}
	return nil
}

// ============================================================
// Section GORM Repository
// ============================================================
type GormSectionRepository struct{ db *gorm.DB }

func NewGormSectionRepository(db *gorm.DB) repositories.SectionRepository {
	return &GormSectionRepository{db: db}
}
func (r *GormSectionRepository) WithDB(db *gorm.DB) repositories.SectionRepository {
	return &GormSectionRepository{db: db}
}
func (r *GormSectionRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSectionRepository) Create(ctx context.Context, s *models.Section) (int64, error) {
	if err := r.dbFor(ctx).Create(s).Error; err != nil {
		return 0, fmt.Errorf("section create: %w", err)
	}
	return s.ID, nil
}
func (r *GormSectionRepository) GetByID(ctx context.Context, id int64) (*models.Section, error) {
	var s models.Section
	if err := r.dbFor(ctx).First(&s, id).Error; err != nil {
		return nil, fmt.Errorf("section get by id: %w", err)
	}
	return &s, nil
}
func (r *GormSectionRepository) List(ctx context.Context, activeOnly bool) ([]*models.Section, error) {
	var items []*models.Section
	q := r.dbFor(ctx).Model(&models.Section{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Order("display_order ASC, created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("section list: %w", err)
	}
	return items, nil
}
func (r *GormSectionRepository) Update(ctx context.Context, s *models.Section) error {
	if err := r.dbFor(ctx).Model(s).Updates(s).Error; err != nil {
		return fmt.Errorf("section update: %w", err)
	}
	return nil
}
func (r *GormSectionRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Section{}, id).Error; err != nil {
		return fmt.Errorf("section delete: %w", err)
	}
	return nil
}
func (r *GormSectionRepository) Reorder(ctx context.Context, id int64, order int) error {
	if err := r.dbFor(ctx).Model(&models.Section{}).Where("id = ?", id).
		Updates(map[string]interface{}{"display_order": order, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("section reorder: %w", err)
	}
	return nil
}

// ============================================================
// SystemSetting GORM Repository
// ============================================================
type GormSystemSettingRepository struct{ db *gorm.DB }

func NewGormSystemSettingRepository(db *gorm.DB) repositories.SystemSettingRepository {
	return &GormSystemSettingRepository{db: db}
}
func (r *GormSystemSettingRepository) WithDB(db *gorm.DB) repositories.SystemSettingRepository {
	return &GormSystemSettingRepository{db: db}
}
func (r *GormSystemSettingRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSystemSettingRepository) Create(ctx context.Context, ss *models.SystemSetting) (int64, error) {
	if err := r.dbFor(ctx).Create(ss).Error; err != nil {
		return 0, fmt.Errorf("system setting create: %w", err)
	}
	return ss.ID, nil
}
func (r *GormSystemSettingRepository) GetByKey(ctx context.Context, key string) (*models.SystemSetting, error) {
	var ss models.SystemSetting
	if err := r.dbFor(ctx).Where("key = ?", key).First(&ss).Error; err != nil {
		return nil, fmt.Errorf("system setting get by key: %w", err)
	}
	return &ss, nil
}
func (r *GormSystemSettingRepository) List(ctx context.Context, group *string) ([]*models.SystemSetting, error) {
	var items []*models.SystemSetting
	q := r.dbFor(ctx).Model(&models.SystemSetting{})
	if group != nil {
		q = q.Where("`group` = ?", *group)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("system setting list: %w", err)
	}
	return items, nil
}
func (r *GormSystemSettingRepository) Upsert(ctx context.Context, key, value, group string) error {
	if err := r.dbFor(ctx).Exec(`
		INSERT INTO system_settings (key, value, setting_group, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, setting_group = EXCLUDED.setting_group, updated_at = NOW()
	`, key, value, group).Error; err != nil {
		return fmt.Errorf("system setting upsert: %w", err)
	}
	return nil
}
func (r *GormSystemSettingRepository) Delete(ctx context.Context, key string) error {
	if err := r.dbFor(ctx).Where("key = ?", key).Delete(&models.SystemSetting{}).Error; err != nil {
		return fmt.Errorf("system setting delete: %w", err)
	}
	return nil
}

// ============================================================
// ContentViewEvent GORM Repository
// ============================================================
type GormContentViewEventRepository struct{ db *gorm.DB }

func NewGormContentViewEventRepository(db *gorm.DB) repositories.ContentViewEventRepository {
	return &GormContentViewEventRepository{db: db}
}
func (r *GormContentViewEventRepository) WithDB(db *gorm.DB) repositories.ContentViewEventRepository {
	return &GormContentViewEventRepository{db: db}
}
func (r *GormContentViewEventRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormContentViewEventRepository) Create(ctx context.Context, cve *models.ContentViewEvent) (int64, error) {
	if err := r.dbFor(ctx).Create(cve).Error; err != nil {
		return 0, fmt.Errorf("content view event create: %w", err)
	}
	return 0, nil
}
func (r *GormContentViewEventRepository) AggregateViewCounts(ctx context.Context) error {
	if err := r.dbFor(ctx).Exec(`
		UPDATE contents c
		SET view_count = GREATEST(COALESCE(c.view_count, 0), sub.cnt)
		FROM (
			SELECT content_id, COUNT(*)::bigint AS cnt
			FROM content_view_events
			GROUP BY content_id
		) sub
		WHERE c.id = sub.content_id
	`).Error; err != nil {
		return fmt.Errorf("content view event aggregate: %w", err)
	}
	return nil
}

// ============================================================
// AdProvider GORM Repository
// ============================================================
type GormAdProviderRepository struct{ db *gorm.DB }

func NewGormAdProviderRepository(db *gorm.DB) repositories.AdProviderRepository {
	return &GormAdProviderRepository{db: db}
}
func (r *GormAdProviderRepository) WithDB(db *gorm.DB) repositories.AdProviderRepository {
	return &GormAdProviderRepository{db: db}
}
func (r *GormAdProviderRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormAdProviderRepository) Create(ctx context.Context, a *models.AdProvider) (int64, error) {
	if err := r.dbFor(ctx).Create(a).Error; err != nil {
		return 0, fmt.Errorf("ad provider create: %w", err)
	}
	return a.ID, nil
}
func (r *GormAdProviderRepository) GetByID(ctx context.Context, id int64) (*models.AdProvider, error) {
	var a models.AdProvider
	if err := r.dbFor(ctx).First(&a, id).Error; err != nil {
		return nil, fmt.Errorf("ad provider get by id: %w", err)
	}
	return &a, nil
}
func (r *GormAdProviderRepository) List(ctx context.Context, activeOnly bool) ([]*models.AdProvider, error) {
	var items []*models.AdProvider
	q := r.dbFor(ctx).Model(&models.AdProvider{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("ad provider list: %w", err)
	}
	return items, nil
}
func (r *GormAdProviderRepository) Update(ctx context.Context, a *models.AdProvider) error {
	if err := r.dbFor(ctx).Model(a).Updates(a).Error; err != nil {
		return fmt.Errorf("ad provider update: %w", err)
	}
	return nil
}
func (r *GormAdProviderRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.AdProvider{}, id).Error; err != nil {
		return fmt.Errorf("ad provider delete: %w", err)
	}
	return nil
}

// ============================================================
// CastMember GORM Repository
// ============================================================
type GormCastMemberRepository struct{ db *gorm.DB }

func NewGormCastMemberRepository(db *gorm.DB) repositories.CastMemberRepository {
	return &GormCastMemberRepository{db: db}
}
func (r *GormCastMemberRepository) WithDB(db *gorm.DB) repositories.CastMemberRepository {
	return &GormCastMemberRepository{db: db}
}
func (r *GormCastMemberRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormCastMemberRepository) Create(ctx context.Context, c *models.CastMember) (int64, error) {
	if err := r.dbFor(ctx).Create(c).Error; err != nil {
		return 0, fmt.Errorf("cast member create: %w", err)
	}
	return c.ID, nil
}
func (r *GormCastMemberRepository) GetByID(ctx context.Context, id int64) (*models.CastMember, error) {
	var c models.CastMember
	if err := r.dbFor(ctx).First(&c, id).Error; err != nil {
		return nil, fmt.Errorf("cast member get by id: %w", err)
	}
	return &c, nil
}
func (r *GormCastMemberRepository) ListByContent(ctx context.Context, contentID int64) ([]*models.CastMember, error) {
	var items []*models.CastMember
	if err := r.dbFor(ctx).Where("content_id = ?", contentID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("cast member list by content: %w", err)
	}
	return items, nil
}
func (r *GormCastMemberRepository) Update(ctx context.Context, c *models.CastMember) error {
	if err := r.dbFor(ctx).Model(c).Updates(c).Error; err != nil {
		return fmt.Errorf("cast member update: %w", err)
	}
	return nil
}
func (r *GormCastMemberRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.CastMember{}, id).Error; err != nil {
		return fmt.Errorf("cast member delete: %w", err)
	}
	return nil
}

// ============================================================
// ContentLanguage GORM Repository
// ============================================================
type GormContentLanguageRepository struct{ db *gorm.DB }

func NewGormContentLanguageRepository(db *gorm.DB) repositories.ContentLanguageRepository {
	return &GormContentLanguageRepository{db: db}
}
func (r *GormContentLanguageRepository) WithDB(db *gorm.DB) repositories.ContentLanguageRepository {
	return &GormContentLanguageRepository{db: db}
}
func (r *GormContentLanguageRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormContentLanguageRepository) Create(ctx context.Context, cl *models.ContentLanguage) (int64, error) {
	if err := r.dbFor(ctx).Create(cl).Error; err != nil {
		return 0, fmt.Errorf("content language create: %w", err)
	}
	return cl.ContentId, nil
}
func (r *GormContentLanguageRepository) GetByContent(ctx context.Context, contentID int64) ([]*models.ContentLanguage, error) {
	var items []*models.ContentLanguage
	if err := r.dbFor(ctx).Where("content_id = ?", contentID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("content language list by content: %w", err)
	}
	return items, nil
}
func (r *GormContentLanguageRepository) DeleteByContent(ctx context.Context, contentID int64) error {
	if err := r.dbFor(ctx).Where("content_id = ?", contentID).Delete(&models.ContentLanguage{}).Error; err != nil {
		return fmt.Errorf("content language delete by content: %w", err)
	}
	return nil
}

// ============================================================
// DRMRule GORM Repository
// ============================================================
type GormDRMRuleRepository struct{ db *gorm.DB }

func NewGormDRMRuleRepository(db *gorm.DB) repositories.DRMRuleRepository {
	return &GormDRMRuleRepository{db: db}
}
func (r *GormDRMRuleRepository) WithDB(db *gorm.DB) repositories.DRMRuleRepository {
	return &GormDRMRuleRepository{db: db}
}
func (r *GormDRMRuleRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormDRMRuleRepository) Create(ctx context.Context, d *models.DRMRule) (int64, error) {
	if err := r.dbFor(ctx).Create(d).Error; err != nil {
		return 0, fmt.Errorf("drm rule create: %w", err)
	}
	return d.ID, nil
}
func (r *GormDRMRuleRepository) GetByID(ctx context.Context, id int64) (*models.DRMRule, error) {
	var d models.DRMRule
	if err := r.dbFor(ctx).First(&d, id).Error; err != nil {
		return nil, fmt.Errorf("drm rule get by id: %w", err)
	}
	return &d, nil
}
func (r *GormDRMRuleRepository) GetActive(ctx context.Context) (*models.DRMRule, error) {
	var d models.DRMRule
	if err := r.dbFor(ctx).Where("is_active = ?", true).First(&d).Error; err != nil {
		return nil, fmt.Errorf("drm rule get active: %w", err)
	}
	return &d, nil
}
func (r *GormDRMRuleRepository) List(ctx context.Context, activeOnly bool) ([]*models.DRMRule, error) {
	var items []*models.DRMRule
	q := r.dbFor(ctx).Model(&models.DRMRule{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("drm rule list: %w", err)
	}
	return items, nil
}
func (r *GormDRMRuleRepository) Update(ctx context.Context, d *models.DRMRule) error {
	if err := r.dbFor(ctx).Model(d).Updates(d).Error; err != nil {
		return fmt.Errorf("drm rule update: %w", err)
	}
	return nil
}
func (r *GormDRMRuleRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.DRMRule{}, id).Error; err != nil {
		return fmt.Errorf("drm rule delete: %w", err)
	}
	return nil
}

// ============================================================
// ProducerSubmission GORM Repository
// ============================================================
type GormProducerSubmissionRepository struct{ db *gorm.DB }

func NewGormProducerSubmissionRepository(db *gorm.DB) repositories.ProducerSubmissionRepository {
	return &GormProducerSubmissionRepository{db: db}
}
func (r *GormProducerSubmissionRepository) WithDB(db *gorm.DB) repositories.ProducerSubmissionRepository {
	return &GormProducerSubmissionRepository{db: db}
}
func (r *GormProducerSubmissionRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormProducerSubmissionRepository) Create(ctx context.Context, p *models.ProducerSubmission) (int64, error) {
	if err := r.dbFor(ctx).Create(p).Error; err != nil {
		return 0, fmt.Errorf("producer submission create: %w", err)
	}
	return p.ID, nil
}
func (r *GormProducerSubmissionRepository) GetByID(ctx context.Context, id int64) (*models.ProducerSubmission, error) {
	var p models.ProducerSubmission
	if err := r.dbFor(ctx).First(&p, id).Error; err != nil {
		return nil, fmt.Errorf("producer submission get by id: %w", err)
	}
	return &p, nil
}
func (r *GormProducerSubmissionRepository) GetByContent(ctx context.Context, contentID int64) (*models.ProducerSubmission, error) {
	var p models.ProducerSubmission
	if err := r.dbFor(ctx).Where("content_id = ?", contentID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("producer submission get by content: %w", err)
	}
	return &p, nil
}
func (r *GormProducerSubmissionRepository) List(ctx context.Context, status *string) ([]*models.ProducerSubmission, error) {
	var items []*models.ProducerSubmission
	q := r.dbFor(ctx).Model(&models.ProducerSubmission{})
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("producer submission list: %w", err)
	}
	return items, nil
}
func (r *GormProducerSubmissionRepository) Update(ctx context.Context, p *models.ProducerSubmission) error {
	if err := r.dbFor(ctx).Model(p).Updates(p).Error; err != nil {
		return fmt.Errorf("producer submission update: %w", err)
	}
	return nil
}
func (r *GormProducerSubmissionRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	if err := r.dbFor(ctx).Model(&models.ProducerSubmission{}).Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("producer submission update status: %w", err)
	}
	return nil
}
func (r *GormProducerSubmissionRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.ProducerSubmission{}, id).Error; err != nil {
		return fmt.Errorf("producer submission delete: %w", err)
	}
	return nil
}

// ============================================================
// SectionItem GORM Repository
// ============================================================
type GormSectionItemRepository struct{ db *gorm.DB }

func NewGormSectionItemRepository(db *gorm.DB) repositories.SectionItemRepository {
	return &GormSectionItemRepository{db: db}
}
func (r *GormSectionItemRepository) WithDB(db *gorm.DB) repositories.SectionItemRepository {
	return &GormSectionItemRepository{db: db}
}
func (r *GormSectionItemRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSectionItemRepository) Create(ctx context.Context, s *models.SectionItem) (int64, error) {
	if err := r.dbFor(ctx).Create(s).Error; err != nil {
		return 0, fmt.Errorf("section item create: %w", err)
	}
	return s.ID, nil
}
func (r *GormSectionItemRepository) GetBySection(ctx context.Context, sectionID int64) ([]*models.SectionItem, error) {
	var items []*models.SectionItem
	if err := r.dbFor(ctx).Where("section_id = ?", sectionID).Order("display_order ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("section item list by section: %w", err)
	}
	return items, nil
}
func (r *GormSectionItemRepository) DeleteBySection(ctx context.Context, sectionID int64) error {
	if err := r.dbFor(ctx).Where("section_id = ?", sectionID).Delete(&models.SectionItem{}).Error; err != nil {
		return fmt.Errorf("section item delete by section: %w", err)
	}
	return nil
}
func (r *GormSectionItemRepository) Update(ctx context.Context, s *models.SectionItem) error {
	if err := r.dbFor(ctx).Model(s).Updates(s).Error; err != nil {
		return fmt.Errorf("section item update: %w", err)
	}
	return nil
}
func (r *GormSectionItemRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.SectionItem{}, id).Error; err != nil {
		return fmt.Errorf("section item delete: %w", err)
	}
	return nil
}

// ============================================================
// SettingAuditLog GORM Repository
// ============================================================
type GormSettingAuditLogRepository struct{ db *gorm.DB }

func NewGormSettingAuditLogRepository(db *gorm.DB) repositories.SettingAuditLogRepository {
	return &GormSettingAuditLogRepository{db: db}
}
func (r *GormSettingAuditLogRepository) WithDB(db *gorm.DB) repositories.SettingAuditLogRepository {
	return &GormSettingAuditLogRepository{db: db}
}
func (r *GormSettingAuditLogRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormSettingAuditLogRepository) Create(ctx context.Context, s *models.SettingAuditLog) (int64, error) {
	if err := r.dbFor(ctx).Create(s).Error; err != nil {
		return 0, fmt.Errorf("setting audit log create: %w", err)
	}
	return s.ID, nil
}
func (r *GormSettingAuditLogRepository) List(ctx context.Context, limit int) ([]*models.SettingAuditLog, error) {
	var items []*models.SettingAuditLog
	q := r.dbFor(ctx).Order("created_at DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("setting audit log list: %w", err)
	}
	return items, nil
}

// ============================================================
// UserNotification GORM Repository
// ============================================================
type GormUserNotificationRepository struct{ db *gorm.DB }

func NewGormUserNotificationRepository(db *gorm.DB) repositories.UserNotificationRepository {
	return &GormUserNotificationRepository{db: db}
}
func (r *GormUserNotificationRepository) WithDB(db *gorm.DB) repositories.UserNotificationRepository {
	return &GormUserNotificationRepository{db: db}
}
func (r *GormUserNotificationRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormUserNotificationRepository) Create(ctx context.Context, u *models.UserNotification) (int64, error) {
	if err := r.dbFor(ctx).Create(u).Error; err != nil {
		return 0, fmt.Errorf("user notification create: %w", err)
	}
	return u.ID, nil
}
func (r *GormUserNotificationRepository) GetByUser(ctx context.Context, userID int64) ([]*models.UserNotification, error) {
	var items []*models.UserNotification
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("user notification list by user: %w", err)
	}
	return items, nil
}
func (r *GormUserNotificationRepository) MarkRead(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Model(&models.UserNotification{}).Where("id = ?", id).
		Updates(map[string]interface{}{"is_read": true, "read_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("user notification mark read: %w", err)
	}
	return nil
}
func (r *GormUserNotificationRepository) MarkReadAll(ctx context.Context, userID int64) error {
	if err := r.dbFor(ctx).Model(&models.UserNotification{}).Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]interface{}{"is_read": true, "read_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("user notification mark read all: %w", err)
	}
	return nil
}
func (r *GormUserNotificationRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.UserNotification{}, id).Error; err != nil {
		return fmt.Errorf("user notification delete: %w", err)
	}
	return nil
}

// ============================================================
// UserReferral GORM Repository
// ============================================================
type GormUserReferralRepository struct{ db *gorm.DB }

func NewGormUserReferralRepository(db *gorm.DB) repositories.UserReferralRepository {
	return &GormUserReferralRepository{db: db}
}
func (r *GormUserReferralRepository) WithDB(db *gorm.DB) repositories.UserReferralRepository {
	return &GormUserReferralRepository{db: db}
}
func (r *GormUserReferralRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormUserReferralRepository) Create(ctx context.Context, u *models.UserReferral) (int64, error) {
	if err := r.dbFor(ctx).Create(u).Error; err != nil {
		return 0, fmt.Errorf("user referral create: %w", err)
	}
	return u.ID, nil
}
func (r *GormUserReferralRepository) GetByReferrer(ctx context.Context, referrerID int64) ([]*models.UserReferral, error) {
	var items []*models.UserReferral
	if err := r.dbFor(ctx).Where("referrer_user_id = ?", referrerID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("user referral list by referrer: %w", err)
	}
	return items, nil
}
func (r *GormUserReferralRepository) GetByReferred(ctx context.Context, referredID int64) ([]*models.UserReferral, error) {
	var items []*models.UserReferral
	if err := r.dbFor(ctx).Where("referred_user_id = ?", referredID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("user referral list by referred: %w", err)
	}
	return items, nil
}
func (r *GormUserReferralRepository) GetByCode(ctx context.Context, code string) (*models.UserReferral, error) {
	var u models.UserReferral
	if err := r.dbFor(ctx).Where("referral_code = ?", code).First(&u).Error; err != nil {
		return nil, fmt.Errorf("user referral get by code: %w", err)
	}
	return &u, nil
}

// ============================================================
// UserRole GORM Repository
// ============================================================
type GormUserRoleRepository struct{ db *gorm.DB }

func NewGormUserRoleRepository(db *gorm.DB) repositories.UserRoleRepository {
	return &GormUserRoleRepository{db: db}
}
func (r *GormUserRoleRepository) WithDB(db *gorm.DB) repositories.UserRoleRepository {
	return &GormUserRoleRepository{db: db}
}
func (r *GormUserRoleRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormUserRoleRepository) Create(ctx context.Context, u *models.UserRole) (int64, error) {
	if err := r.dbFor(ctx).Create(u).Error; err != nil {
		return 0, fmt.Errorf("user role create: %w", err)
	}
	return u.UserId, nil
}
func (r *GormUserRoleRepository) GetRolesByUser(ctx context.Context, userID int64) ([]*models.UserRole, error) {
	var items []*models.UserRole
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("user role list by user: %w", err)
	}
	return items, nil
}
func (r *GormUserRoleRepository) GetUsersByRole(ctx context.Context, roleID int64) ([]*models.UserRole, error) {
	var items []*models.UserRole
	if err := r.dbFor(ctx).Where("role_id = ?", roleID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("user role list by role: %w", err)
	}
	return items, nil
}
func (r *GormUserRoleRepository) DeleteByUser(ctx context.Context, userID int64) error {
	if err := r.dbFor(ctx).Where("user_id = ?", userID).Delete(&models.UserRole{}).Error; err != nil {
		return fmt.Errorf("user role delete by user: %w", err)
	}
	return nil
}
func (r *GormUserRoleRepository) DeleteByRole(ctx context.Context, roleID int64) error {
	if err := r.dbFor(ctx).Where("role_id = ?", roleID).Delete(&models.UserRole{}).Error; err != nil {
		return fmt.Errorf("user role delete by role: %w", err)
	}
	return nil
}

// ============================================================
// WatchHistory GORM Repository
// ============================================================
type GormWatchHistoryRepository struct{ db *gorm.DB }

func NewGormWatchHistoryRepository(db *gorm.DB) repositories.WatchHistoryRepository {
	return &GormWatchHistoryRepository{db: db}
}
func (r *GormWatchHistoryRepository) WithDB(db *gorm.DB) repositories.WatchHistoryRepository {
	return &GormWatchHistoryRepository{db: db}
}
func (r *GormWatchHistoryRepository) dbFor(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }
func (r *GormWatchHistoryRepository) Create(ctx context.Context, w *models.WatchHistory) (int64, error) {
	if err := r.dbFor(ctx).Create(w).Error; err != nil {
		return 0, fmt.Errorf("watch history create: %w", err)
	}
	return w.ID, nil
}
func (r *GormWatchHistoryRepository) GetByID(ctx context.Context, id int64) (*models.WatchHistory, error) {
	var w models.WatchHistory
	if err := r.dbFor(ctx).First(&w, id).Error; err != nil {
		return nil, fmt.Errorf("watch history get by id: %w", err)
	}
	return &w, nil
}
func (r *GormWatchHistoryRepository) GetByUserAndContent(ctx context.Context, userID, contentID int64) (*models.WatchHistory, error) {
	var w models.WatchHistory
	if err := r.dbFor(ctx).Where("user_id = ? AND content_id = ?", userID, contentID).First(&w).Error; err != nil {
		return nil, fmt.Errorf("watch history get by user and content: %w", err)
	}
	return &w, nil
}
func (r *GormWatchHistoryRepository) ListByUser(ctx context.Context, userID int64, limit int) ([]*models.WatchHistory, error) {
	var items []*models.WatchHistory
	q := r.dbFor(ctx).Where("user_id = ?", userID).Order("last_watched_at DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("watch history list by user: %w", err)
	}
	return items, nil
}
func (r *GormWatchHistoryRepository) Update(ctx context.Context, w *models.WatchHistory) error {
	if err := r.dbFor(ctx).Model(w).Updates(w).Error; err != nil {
		return fmt.Errorf("watch history update: %w", err)
	}
	return nil
}
func (r *GormWatchHistoryRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.WatchHistory{}, id).Error; err != nil {
		return fmt.Errorf("watch history delete: %w", err)
	}
	return nil
}
