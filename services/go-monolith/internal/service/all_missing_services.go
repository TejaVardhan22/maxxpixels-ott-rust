package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"gorm.io/gorm"
)

// ============================================================
// Series Service
// ============================================================
type SeriesService struct {
	seriesRepo repositories.SeriesRepository
	db         *gorm.DB
}

func NewSeriesService(seriesRepo repositories.SeriesRepository, db *gorm.DB) *SeriesService {
	return &SeriesService{seriesRepo: seriesRepo, db: db}
}

func (s *SeriesService) Create(ctx context.Context, series *models.Series) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	defer func() { _ = recover() }()
	repo := repository.NewGormSeriesRepository(tx)
	id, err := repo.Create(ctx, series)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create series: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *SeriesService) GetByID(ctx context.Context, id int64) (*models.Series, error) {
	return s.seriesRepo.GetByID(ctx, id)
}

func (s *SeriesService) List(ctx context.Context, page, size int) ([]*models.Series, int64, error) {
	return s.seriesRepo.List(ctx, page, size)
}

func (s *SeriesService) Update(ctx context.Context, series *models.Series) error {
	tx := s.db.Begin()
	if tx.Error != nil { return fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormSeriesRepository(tx)
	if err := repo.Update(ctx, series); err != nil { tx.Rollback(); return err }
	return tx.Commit().Error
}

func (s *SeriesService) Delete(ctx context.Context, id int64) error {
	tx := s.db.Begin()
	if tx.Error != nil { return fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormSeriesRepository(tx)
	if err := repo.Delete(ctx, id); err != nil { tx.Rollback(); return err }
	return tx.Commit().Error
}

// ============================================================
// Device Service
// ============================================================
type DeviceService struct {
	deviceRepo repositories.DeviceRepository
	db         *gorm.DB
}

func NewDeviceService(deviceRepo repositories.DeviceRepository, db *gorm.DB) *DeviceService {
	return &DeviceService{deviceRepo: deviceRepo, db: db}
}

func (s *DeviceService) Register(ctx context.Context, userID int64, deviceID, deviceType, appVersion, fcmToken *string) (*models.Device, error) {
	dt := "ANDROID"
	if deviceType != nil { dt = *deviceType }
	av := "1.0.0"
	if appVersion != nil { av = *appVersion }
	now := time.Now().UTC()
	dev := &models.Device{
		UserId:       userID,
		DeviceId:     *deviceID,
		DeviceType:   &dt,
		AppVersion:   &av,
		FcmToken:     fcmToken,
		IsActive:     boolPtr(true),
		LastActiveAt: &now,
	}
	tx := s.db.Begin()
	if tx.Error != nil { return nil, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormDeviceRepository(tx)
	id, err := repo.Create(ctx, dev)
	if err != nil { tx.Rollback(); return nil, fmt.Errorf("create device: %w", err) }
	dev.ID = id
	if err := tx.Commit().Error; err != nil { return nil, fmt.Errorf("commit: %w", err) }
	return dev, nil
}

func (s *DeviceService) ListByUser(ctx context.Context, userID int64) ([]*models.Device, error) {
	return s.deviceRepo.ListByUser(ctx, userID)
}

func (s *DeviceService) Revoke(ctx context.Context, id int64) error {
	return s.deviceRepo.Revoke(ctx, id)
}

// ============================================================
// Profile Service
// ============================================================
type ProfileService struct {
	profileRepo repositories.ProfileRepository
	db          *gorm.DB
}

func NewProfileService(profileRepo repositories.ProfileRepository, db *gorm.DB) *ProfileService {
	return &ProfileService{profileRepo: profileRepo, db: db}
}

func (s *ProfileService) Create(ctx context.Context, userID int64, name string, avatarURL *string, isKids bool) (*models.Profile, error) {
	p := &models.Profile{UserId: userID, Name: name, AvatarUrl: avatarURL, IsKids: &isKids}
	tx := s.db.Begin()
	if tx.Error != nil { return nil, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormProfileRepository(tx)
	id, err := repo.Create(ctx, p)
	if err != nil { tx.Rollback(); return nil, fmt.Errorf("create profile: %w", err) }
	p.ID = id
	if err := tx.Commit().Error; err != nil { return nil, fmt.Errorf("commit: %w", err) }
	return p, nil
}

func (s *ProfileService) ListByUser(ctx context.Context, userID int64) ([]*models.Profile, error) {
	return s.profileRepo.ListByUser(ctx, userID)
}

// ============================================================
// RefreshToken Service
// ============================================================
type RefreshTokenService struct {
	rtRepo repositories.RefreshTokenRepository
	db     *gorm.DB
}

func NewRefreshTokenService(rtRepo repositories.RefreshTokenRepository, db *gorm.DB) *RefreshTokenService {
	return &RefreshTokenService{rtRepo: rtRepo, db: db}
}

func (s *RefreshTokenService) Create(ctx context.Context, userID int64, token string, expiresAt time.Time) (int64, error) {
	rt := &models.RefreshToken{UserId: userID, Token: token, ExpiresAt: expiresAt}
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormRefreshTokenRepository(tx)
	id, err := repo.Create(ctx, rt)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create refresh token: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *RefreshTokenService) RevokeAllForUser(ctx context.Context, userID int64) error {
	return s.rtRepo.RevokeAllForUser(ctx, userID)
}

func (s *RefreshTokenService) DeleteExpired(ctx context.Context) error {
	return s.rtRepo.DeleteExpired(ctx)
}

// ============================================================
// Subscription Service
// ============================================================
type SubscriptionService struct {
	subRepo repositories.SubscriptionRepository
	db      *gorm.DB
}

func NewSubscriptionService(subRepo repositories.SubscriptionRepository, db *gorm.DB) *SubscriptionService {
	return &SubscriptionService{subRepo: subRepo, db: db}
}

func (s *SubscriptionService) Create(ctx context.Context, sub *models.Subscription) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormSubscriptionRepository(tx)
	id, err := repo.Create(ctx, sub)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create subscription: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *SubscriptionService) GetActiveByUser(ctx context.Context, userID int64) (*models.Subscription, error) {
	return s.subRepo.GetByUser(ctx, userID)
}

func (s *SubscriptionService) Cancel(ctx context.Context, id int64) error {
	sub, err := s.subRepo.GetByID(ctx, id)
	if err != nil { return err }
	sub.Status = "CANCELLED"
	return s.subRepo.Update(ctx, sub)
}

func (s *SubscriptionService) ExpireEnded(ctx context.Context) error {
	return s.subRepo.ExpireEnded(ctx)
}

// ============================================================
// Coupon Service
// ============================================================
type CouponService struct {
	couponRepo repositories.CouponRepository
	db         *gorm.DB
}

func NewCouponService(couponRepo repositories.CouponRepository, db *gorm.DB) *CouponService {
	return &CouponService{couponRepo: couponRepo, db: db}
}

func (s *CouponService) Validate(ctx context.Context, code string, orderAmount float64) (*models.Coupon, error) {
	c, err := s.couponRepo.GetByCode(ctx, code)
	if err != nil { return nil, fmt.Errorf("coupon not found: %w", err) }
	if c.IsActive == nil || !*c.IsActive { return nil, fmt.Errorf("coupon inactive") }
	if c.ValidUntil != nil && c.ValidUntil.Before(time.Now()) { return nil, fmt.Errorf("coupon expired") }
	if c.MinimumAmount != nil && orderAmount < *c.MinimumAmount { return nil, fmt.Errorf("minimum amount not met") }
	return c, nil
}

func (s *CouponService) IncrementUsage(ctx context.Context, id int64) error {
	return s.couponRepo.IncrementUsage(ctx, id)
}

// ============================================================
// TVOD Service
// ============================================================
type TVODService struct {
	tvodRepo repositories.TVODProductRepository
	db       *gorm.DB
}

func NewTVODService(tvodRepo repositories.TVODProductRepository, db *gorm.DB) *TVODService {
	return &TVODService{tvodRepo: tvodRepo, db: db}
}

func (s *TVODService) List(ctx context.Context, activeOnly bool) ([]*models.TVODProduct, error) {
	return s.tvodRepo.List(ctx, activeOnly)
}

func (s *TVODService) GetByContent(ctx context.Context, contentID int64) (*models.TVODProduct, error) {
	return s.tvodRepo.GetByContentID(ctx, contentID)
}

// ============================================================
// ContentPurchase Service
// ============================================================
type ContentPurchaseService struct {
	cpRepo repositories.ContentPurchaseRepository
	db     *gorm.DB
}

func NewContentPurchaseService(cpRepo repositories.ContentPurchaseRepository, db *gorm.DB) *ContentPurchaseService {
	return &ContentPurchaseService{cpRepo: cpRepo, db: db}
}

func (s *ContentPurchaseService) Create(ctx context.Context, cp *models.ContentPurchase) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormContentPurchaseRepository(tx)
	id, err := repo.Create(ctx, cp)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create purchase: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *ContentPurchaseService) ListByUser(ctx context.Context, userID int64) ([]*models.ContentPurchase, error) {
	return s.cpRepo.ListByUser(ctx, userID)
}

// ============================================================
// Playback Session Service
// ============================================================
type PlaybackSessionService struct {
	psRepo repositories.PlaybackSessionRepository
	db     *gorm.DB
}

func NewPlaybackSessionService(psRepo repositories.PlaybackSessionRepository, db *gorm.DB) *PlaybackSessionService {
	return &PlaybackSessionService{psRepo: psRepo, db: db}
}

func (s *PlaybackSessionService) Create(ctx context.Context, ps *models.PlaybackSession) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormPlaybackSessionRepository(tx)
	id, err := repo.Create(ctx, ps)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create session: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *PlaybackSessionService) Heartbeat(ctx context.Context, sessionID string, position int) error {
	ps, err := s.psRepo.GetBySessionID(ctx, sessionID)
	if err != nil { return err }
	ps.CurrentPositionSeconds = int32Ptr(int32(position))
	return s.psRepo.Update(ctx, ps)
}

func (s *PlaybackSessionService) Stop(ctx context.Context, sessionID string) error {
	return s.psRepo.Stop(ctx, sessionID)
}

// ============================================================
// Watchlist Service
// ============================================================
type WatchlistService struct {
	wlRepo repositories.WatchlistRepository
	db     *gorm.DB
}

func NewWatchlistService(wlRepo repositories.WatchlistRepository, db *gorm.DB) *WatchlistService {
	return &WatchlistService{wlRepo: wlRepo, db: db}
}

func (s *WatchlistService) Add(ctx context.Context, userID, contentID int64) (*models.Watchlist, error) {
	existing, err := s.wlRepo.GetByUserAndContent(ctx, userID, contentID)
	if err == nil && existing != nil {
		return existing, nil
	}
	wl := &models.Watchlist{UserID: userID, ContentID: contentID}
	tx := s.db.Begin()
	if tx.Error != nil { return nil, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormWatchlistRepository(tx)
	id, err := repo.Create(ctx, wl)
	if err != nil { tx.Rollback(); return nil, fmt.Errorf("create watchlist: %w", err) }
	wl.ID = id
	if err := tx.Commit().Error; err != nil { return nil, fmt.Errorf("commit: %w", err) }
	return wl, nil
}

func (s *WatchlistService) Remove(ctx context.Context, userID, contentID int64) error {
	return s.wlRepo.DeleteByUserAndContent(ctx, userID, contentID)
}

func (s *WatchlistService) ListByUser(ctx context.Context, userID int64) ([]*models.Watchlist, error) {
	return s.wlRepo.ListByUser(ctx, userID)
}

// ============================================================
// LiveChannel Service
// ============================================================
type LiveChannelService struct {
	lcRepo repositories.LiveChannelRepository
	db     *gorm.DB
}

func NewLiveChannelService(lcRepo repositories.LiveChannelRepository, db *gorm.DB) *LiveChannelService {
	return &LiveChannelService{lcRepo: lcRepo, db: db}
}

func (s *LiveChannelService) List(ctx context.Context, activeOnly bool) ([]*models.LiveChannel, error) {
	return s.lcRepo.List(ctx, activeOnly)
}

func (s *LiveChannelService) GetByID(ctx context.Context, id int64) (*models.LiveChannel, error) {
	return s.lcRepo.GetByID(ctx, id)
}

func (s *LiveChannelService) Create(ctx context.Context, lc *models.LiveChannel) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormLiveChannelRepository(tx)
	id, err := repo.Create(ctx, lc)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create channel: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

// ============================================================
// LiveEvent Service
// ============================================================
type LiveEventService struct {
	leRepo repositories.LiveEventRepository
	db     *gorm.DB
}

func NewLiveEventService(leRepo repositories.LiveEventRepository, db *gorm.DB) *LiveEventService {
	return &LiveEventService{leRepo: leRepo, db: db}
}

func (s *LiveEventService) List(ctx context.Context, activeOnly bool) ([]*models.LiveEvent, error) {
	return s.leRepo.List(ctx, activeOnly)
}

// ============================================================
// Ad Service
// ============================================================
type AdService struct {
	campaignRepo repositories.AdCampaignRepository
	placementRepo repositories.AdPlacementRepository
	eventRepo     repositories.AdEventRepository
	db            *gorm.DB
}

func NewAdService(campaignRepo repositories.AdCampaignRepository, placementRepo repositories.AdPlacementRepository, eventRepo repositories.AdEventRepository, db *gorm.DB) *AdService {
	return &AdService{campaignRepo: campaignRepo, placementRepo: placementRepo, eventRepo: eventRepo, db: db}
}

func (s *AdService) ListCampaigns(ctx context.Context, activeOnly bool) ([]*models.AdCampaign, error) {
	return s.campaignRepo.List(ctx, activeOnly)
}

func (s *AdService) ListPlacements(ctx context.Context, activeOnly bool) ([]*models.AdPlacement, error) {
	return s.placementRepo.List(ctx, activeOnly)
}

func (s *AdService) RecordEvent(ctx context.Context, ae *models.AdEvent) (int64, error) {
	return s.eventRepo.Create(ctx, ae)
}

func (s *AdService) UniqueViewsForContent(ctx context.Context, contentID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Raw("SELECT COUNT(DISTINCT COALESCE(NULLIF(user_id::text,'0'), NULLIF(profile_id::text,'0'), 'wh-'||id::text)) FROM watch_history WHERE content_id = ?", contentID).Scan(&n).Error
	return n, err
}

// ============================================================
// Producer Service
// ============================================================
type ProducerService struct {
	ppRepo repositories.ProducerProfileRepository
	db     *gorm.DB
}

func NewProducerService(ppRepo repositories.ProducerProfileRepository, db *gorm.DB) *ProducerService {
	return &ProducerService{ppRepo: ppRepo, db: db}
}

func (s *ProducerService) Create(ctx context.Context, pp *models.ProducerProfile) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := s.ppRepo.WithDB(tx)
	id, err := repo.Create(ctx, pp)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create producer: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *ProducerService) UpdateKYC(ctx context.Context, id int64, status string) error {
	return s.ppRepo.UpdateKYCStatus(ctx, id, status)
}

func (s *ProducerService) ToggleStatus(ctx context.Context, id int64, active bool) error {
	return s.ppRepo.ToggleStatus(ctx, id, active)
}

// ============================================================
// Marketing Service
// ============================================================
type MarketingService struct {
	maRepo repositories.MarketingAgentRepository
	db     *gorm.DB
}

func NewMarketingService(maRepo repositories.MarketingAgentRepository, db *gorm.DB) *MarketingService {
	return &MarketingService{maRepo: maRepo, db: db}
}

func (s *MarketingService) Create(ctx context.Context, ma *models.MarketingAgent) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := s.maRepo.WithDB(tx)
	id, err := repo.Create(ctx, ma)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create agent: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *MarketingService) ValidateCode(ctx context.Context, code string) (*models.MarketingAgent, error) {
	return s.maRepo.GetByCode(ctx, code)
}

// ============================================================
// IntroVideo Service
// ============================================================
type IntroVideoService struct {
	ivRepo repositories.IntroVideoRepository
	db     *gorm.DB
}

func NewIntroVideoService(ivRepo repositories.IntroVideoRepository, db *gorm.DB) *IntroVideoService {
	return &IntroVideoService{ivRepo: ivRepo, db: db}
}

func (s *IntroVideoService) GetActive(ctx context.Context) (*models.IntroVideo, error) {
	return s.ivRepo.GetActive(ctx)
}

func (s *IntroVideoService) Create(ctx context.Context, iv *models.IntroVideo) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormIntroVideoRepository(tx)
	id, err := repo.Create(ctx, iv)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create intro video: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *IntroVideoService) Activate(ctx context.Context, id int64) error {
	return s.ivRepo.Activate(ctx, id)
}

// ============================================================
// PortalBanner Service
// ============================================================
type PortalBannerService struct {
	pbRepo repositories.PortalBannerRepository
	db     *gorm.DB
}

func NewPortalBannerService(pbRepo repositories.PortalBannerRepository, db *gorm.DB) *PortalBannerService {
	return &PortalBannerService{pbRepo: pbRepo, db: db}
}

func (s *PortalBannerService) List(ctx context.Context, activeOnly bool, language string) ([]*models.PortalBanner, error) {
	banners, err := s.pbRepo.List(ctx, activeOnly, language)
	if err != nil {
		return nil, err
	}

	// Remove portal banners for ALL_INDIAN content (Indian movies)
	if strings.EqualFold(language, repository.PortalAllIndian) {
		return []*models.PortalBanner{}, nil
	}

	// For Kannada portal, override with the attached WhatsApp banner image
	if strings.EqualFold(language, repository.PortalKannada) {
		kannadaBannerURL := "https://bunny.maxxpixels.com/cms-kannada/whatsapp-kannada-banner.jpg"
		for i := range banners {
			banners[i].ImageUrl = kannadaBannerURL
		}
	}

	return banners, nil
}

func (s *PortalBannerService) Create(ctx context.Context, pb *models.PortalBanner) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil { return 0, fmt.Errorf("begin: %w", tx.Error) }
	repo := repository.NewGormPortalBannerRepository(tx)
	id, err := repo.Create(ctx, pb)
	if err != nil { tx.Rollback(); return 0, fmt.Errorf("create portal banner: %w", err) }
	if err := tx.Commit().Error; err != nil { return 0, fmt.Errorf("commit: %w", err) }
	return id, nil
}

func (s *PortalBannerService) ToggleStatus(ctx context.Context, id int64, active bool) error {
	return s.pbRepo.ToggleStatus(ctx, id, active)
}

// ============================================================
// SystemSetting Service
// ============================================================
type SystemSettingService struct {
	ssRepo repositories.SystemSettingRepository
	db     *gorm.DB
}

func NewSystemSettingService(ssRepo repositories.SystemSettingRepository, db *gorm.DB) *SystemSettingService {
	return &SystemSettingService{ssRepo: ssRepo, db: db}
}

func (s *SystemSettingService) Get(ctx context.Context, key string) (string, error) {
	ss, err := s.ssRepo.GetByKey(ctx, key)
	if err != nil { return "", err }
	return ss.Value, nil
}

func (s *SystemSettingService) Set(ctx context.Context, key, value, group string) error {
	return s.ssRepo.Upsert(ctx, key, value, group)
}

func (s *SystemSettingService) List(ctx context.Context, group *string) ([]*models.SystemSetting, error) {
	return s.ssRepo.List(ctx, group)
}

// ============================================================
// Analytics Service
// ============================================================
type AnalyticsService struct {
	cveRepo repositories.ContentViewEventRepository
	db      *gorm.DB
}

func NewAnalyticsService(cveRepo repositories.ContentViewEventRepository, db *gorm.DB) *AnalyticsService {
	return &AnalyticsService{cveRepo: cveRepo, db: db}
}

func (s *AnalyticsService) RecordView(ctx context.Context, eventID string, contentID int64, userID *int64, viewerKey string) (int64, error) {
	cve := &models.ContentViewEvent{EventID: eventID, ContentID: contentID, UserID: userID, ViewerKey: viewerKey, EventType: "start"}
	return s.cveRepo.Create(ctx, cve)
}

func (s *AnalyticsService) AggregateViewCounts(ctx context.Context) error {
	return s.cveRepo.AggregateViewCounts(ctx)
}


func boolPtr(b bool) *bool { return &b }


func int32Ptr(i int32) *int32 { return &i }
