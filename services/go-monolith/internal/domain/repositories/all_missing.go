package repositories

import (
	"context"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"gorm.io/gorm"
)

// SeriesRepository defines the data access contract for Series entities.
type SeriesRepository interface {
	Create(ctx context.Context, s *models.Series) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Series, error)
	List(ctx context.Context, page, size int) ([]*models.Series, int64, error)
	Update(ctx context.Context, s *models.Series) error
	Delete(ctx context.Context, id int64) error
}

// SeasonRepository defines the data access contract for Season entities.
type SeasonRepository interface {
	Create(ctx context.Context, s *models.Season) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Season, error)
	ListBySeries(ctx context.Context, seriesID int64) ([]*models.Season, error)
	Update(ctx context.Context, s *models.Season) error
	Delete(ctx context.Context, id int64) error
}

// EpisodeRepository defines the data access contract for Episode entities.
type EpisodeRepository interface {
	Create(ctx context.Context, e *models.Episode) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Episode, error)
	ListBySeason(ctx context.Context, seasonID int64) ([]*models.Episode, error)
	Update(ctx context.Context, e *models.Episode) error
	Delete(ctx context.Context, id int64) error
}

// DeviceRepository defines the data access contract for Device entities.
type DeviceRepository interface {
	Create(ctx context.Context, d *models.Device) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Device, error)
	GetByDeviceID(ctx context.Context, deviceID string) (*models.Device, error)
	ListByUser(ctx context.Context, userID int64) ([]*models.Device, error)
	Update(ctx context.Context, d *models.Device) error
	Delete(ctx context.Context, id int64) error
	Revoke(ctx context.Context, id int64) error
}

// ProfileRepository defines the data access contract for Profile entities.
type ProfileRepository interface {
	Create(ctx context.Context, p *models.Profile) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Profile, error)
	ListByUser(ctx context.Context, userID int64) ([]*models.Profile, error)
	Update(ctx context.Context, p *models.Profile) error
	Delete(ctx context.Context, id int64) error
}

// RefreshTokenRepository defines the data access contract for RefreshToken entities.
type RefreshTokenRepository interface {
	Create(ctx context.Context, rt *models.RefreshToken) (int64, error)
	GetByToken(ctx context.Context, token string) (*models.RefreshToken, error)
	Revoke(ctx context.Context, id int64) error
	RevokeAllForUser(ctx context.Context, userID int64) error
	DeleteExpired(ctx context.Context) error
}

// PaymentRepository defines the data access contract for Payment entities.
type PaymentRepository interface {
	Create(ctx context.Context, p *models.Payment) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Payment, error)
	GetByRazorpayOrderID(ctx context.Context, orderID string) (*models.Payment, error)
	ListByUser(ctx context.Context, userID int64, page, size int) ([]*models.Payment, int64, error)
	Update(ctx context.Context, p *models.Payment) error
}

// PaymentOrderRepository defines the data access contract for PaymentOrder entities.
type PaymentOrderRepository interface {
	Create(ctx context.Context, po *models.PaymentOrder) (int64, error)
	GetByRazorpayOrderID(ctx context.Context, orderID string) (*models.PaymentOrder, error)
	Update(ctx context.Context, po *models.PaymentOrder) error
}

// CouponRepository defines the data access contract for Coupon entities.
type CouponRepository interface {
	Create(ctx context.Context, c *models.Coupon) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Coupon, error)
	GetByCode(ctx context.Context, code string) (*models.Coupon, error)
	List(ctx context.Context, activeOnly bool) ([]*models.Coupon, error)
	Update(ctx context.Context, c *models.Coupon) error
	Delete(ctx context.Context, id int64) error
	IncrementUsage(ctx context.Context, id int64) error
}

// SubscriptionRepository defines the data access contract for Subscription entities.
type SubscriptionRepository interface {
	Create(ctx context.Context, s *models.Subscription) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Subscription, error)
	GetByUser(ctx context.Context, userID int64) (*models.Subscription, error)
	ListByUser(ctx context.Context, userID int64) ([]*models.Subscription, error)
	Update(ctx context.Context, s *models.Subscription) error
	ExpireEnded(ctx context.Context) error
}

// TVODProductRepository defines the data access contract for TVODProduct entities.
type TVODProductRepository interface {
	Create(ctx context.Context, p *models.TVODProduct) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.TVODProduct, error)
	GetByContentID(ctx context.Context, contentID int64) (*models.TVODProduct, error)
	List(ctx context.Context, activeOnly bool) ([]*models.TVODProduct, error)
	Update(ctx context.Context, p *models.TVODProduct) error
	Delete(ctx context.Context, id int64) error
}

// ContentPurchaseRepository defines the data access contract for ContentPurchase entities.
type ContentPurchaseRepository interface {
	Create(ctx context.Context, cp *models.ContentPurchase) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.ContentPurchase, error)
	ListByUser(ctx context.Context, userID int64) ([]*models.ContentPurchase, error)
}

// PlaybackSessionRepository defines the data access contract for PlaybackSession entities.
type PlaybackSessionRepository interface {
	Create(ctx context.Context, ps *models.PlaybackSession) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.PlaybackSession, error)
	GetBySessionID(ctx context.Context, sessionID string) (*models.PlaybackSession, error)
	Update(ctx context.Context, ps *models.PlaybackSession) error
	Stop(ctx context.Context, sessionID string) error
}

// UserInteractionRepository defines the data access contract for UserInteraction entities.
type UserInteractionRepository interface {
	Create(ctx context.Context, ui *models.UserInteraction) (int64, error)
	ListByUser(ctx context.Context, userID int64, limit int) ([]*models.UserInteraction, error)
}

// WatchlistRepository defines the data access contract for Watchlist entities.
type WatchlistRepository interface {
	Create(ctx context.Context, wl *models.Watchlist) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Watchlist, error)
	GetByUserAndContent(ctx context.Context, userID, contentID int64) (*models.Watchlist, error)
	ListByUser(ctx context.Context, userID int64) ([]*models.Watchlist, error)
	Delete(ctx context.Context, id int64) error
	DeleteByUserAndContent(ctx context.Context, userID, contentID int64) error
}

// LiveChannelRepository defines the data access contract for LiveChannel entities.
type LiveChannelRepository interface {
	Create(ctx context.Context, lc *models.LiveChannel) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.LiveChannel, error)
	GetBySlug(ctx context.Context, slug string) (*models.LiveChannel, error)
	List(ctx context.Context, activeOnly bool) ([]*models.LiveChannel, error)
	Update(ctx context.Context, lc *models.LiveChannel) error
	Delete(ctx context.Context, id int64) error
}

// LiveEventRepository defines the data access contract for LiveEvent entities.
type LiveEventRepository interface {
	Create(ctx context.Context, le *models.LiveEvent) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.LiveEvent, error)
	GetBySlug(ctx context.Context, slug string) (*models.LiveEvent, error)
	List(ctx context.Context, activeOnly bool) ([]*models.LiveEvent, error)
	Update(ctx context.Context, le *models.LiveEvent) error
	Delete(ctx context.Context, id int64) error
}

// AdCampaignRepository defines the data access contract for AdCampaign entities.
type AdCampaignRepository interface {
	Create(ctx context.Context, ac *models.AdCampaign) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.AdCampaign, error)
	List(ctx context.Context, activeOnly bool) ([]*models.AdCampaign, error)
	Update(ctx context.Context, ac *models.AdCampaign) error
	Delete(ctx context.Context, id int64) error
}

// AdPlacementRepository defines the data access contract for AdPlacement entities.
type AdPlacementRepository interface {
	Create(ctx context.Context, ap *models.AdPlacement) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.AdPlacement, error)
	List(ctx context.Context, activeOnly bool) ([]*models.AdPlacement, error)
	Update(ctx context.Context, ap *models.AdPlacement) error
	Delete(ctx context.Context, id int64) error
}

// AdEventRepository defines the data access contract for AdEvent entities.
type AdEventRepository interface {
	Create(ctx context.Context, ae *models.AdEvent) (int64, error)
	List(ctx context.Context, placementID *int64, limit int) ([]*models.AdEvent, error)
}

// ProducerProfileRepository defines the data access contract for ProducerProfile entities.
type ProducerProfileRepository interface {
	WithDB(db *gorm.DB) ProducerProfileRepository
	Create(ctx context.Context, pp *models.ProducerProfile) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.ProducerProfile, error)
	GetByUserID(ctx context.Context, userID int64) (*models.ProducerProfile, error)
	List(ctx context.Context, activeOnly bool) ([]*models.ProducerProfile, error)
	Update(ctx context.Context, pp *models.ProducerProfile) error
	UpdateKYCStatus(ctx context.Context, id int64, status string) error
	ToggleStatus(ctx context.Context, id int64, active bool) error
}

// MarketingAgentRepository defines the data access contract for MarketingAgent entities.
type MarketingAgentRepository interface {
	WithDB(db *gorm.DB) MarketingAgentRepository
	Create(ctx context.Context, ma *models.MarketingAgent) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.MarketingAgent, error)
	GetByCode(ctx context.Context, code string) (*models.MarketingAgent, error)
	List(ctx context.Context, activeOnly bool) ([]*models.MarketingAgent, error)
	Update(ctx context.Context, ma *models.MarketingAgent) error
	ToggleStatus(ctx context.Context, id int64, active bool) error
}

// IntroVideoRepository defines the data access contract for IntroVideo entities.
type IntroVideoRepository interface {
	Create(ctx context.Context, iv *models.IntroVideo) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.IntroVideo, error)
	GetActive(ctx context.Context) (*models.IntroVideo, error)
	List(ctx context.Context) ([]*models.IntroVideo, error)
	Update(ctx context.Context, iv *models.IntroVideo) error
	Delete(ctx context.Context, id int64) error
	Activate(ctx context.Context, id int64) error
}

// PortalBannerRepository defines the data access contract for PortalBanner entities.
type PortalBannerRepository interface {
	Create(ctx context.Context, pb *models.PortalBanner) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.PortalBanner, error)
	List(ctx context.Context, activeOnly bool, language string) ([]*models.PortalBanner, error)
	Update(ctx context.Context, pb *models.PortalBanner) error
	Delete(ctx context.Context, id int64) error
	ToggleStatus(ctx context.Context, id int64, active bool) error
}

// LegalPageRepository defines the data access contract for LegalPage entities.
type LegalPageRepository interface {
	Create(ctx context.Context, lp *models.LegalPage) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.LegalPage, error)
	GetBySlug(ctx context.Context, slug string) (*models.LegalPage, error)
	List(ctx context.Context, activeOnly bool) ([]*models.LegalPage, error)
	Update(ctx context.Context, lp *models.LegalPage) error
	Delete(ctx context.Context, id int64) error
}

// PageRepository defines the data access contract for Page entities.
type PageRepository interface {
	Create(ctx context.Context, p *models.Page) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Page, error)
	GetBySlug(ctx context.Context, slug string) (*models.Page, error)
	List(ctx context.Context, activeOnly bool) ([]*models.Page, error)
	Update(ctx context.Context, p *models.Page) error
	Delete(ctx context.Context, id int64) error
}

// SectionRepository defines the data access contract for Section entities.
type SectionRepository interface {
	Create(ctx context.Context, s *models.Section) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Section, error)
	List(ctx context.Context, activeOnly bool) ([]*models.Section, error)
	Update(ctx context.Context, s *models.Section) error
	Delete(ctx context.Context, id int64) error
	Reorder(ctx context.Context, id int64, order int) error
}

// SystemSettingRepository defines the data access contract for SystemSetting entities.
type SystemSettingRepository interface {
	Create(ctx context.Context, ss *models.SystemSetting) (int64, error)
	GetByKey(ctx context.Context, key string) (*models.SystemSetting, error)
	List(ctx context.Context, group *string) ([]*models.SystemSetting, error)
	Upsert(ctx context.Context, key, value, group string) error
	Delete(ctx context.Context, key string) error
}

// ContentViewEventRepository defines the data access contract for ContentViewEvent entities.
type ContentViewEventRepository interface {
	Create(ctx context.Context, cve *models.ContentViewEvent) (int64, error)
	AggregateViewCounts(ctx context.Context) error
}

// AdProviderRepository defines the data access contract for AdProvider entities.
type AdProviderRepository interface {
	Create(ctx context.Context, a *models.AdProvider) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.AdProvider, error)
	List(ctx context.Context, activeOnly bool) ([]*models.AdProvider, error)
	Update(ctx context.Context, a *models.AdProvider) error
	Delete(ctx context.Context, id int64) error
}

// CastMemberRepository defines the data access contract for CastMember entities.
type CastMemberRepository interface {
	Create(ctx context.Context, c *models.CastMember) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.CastMember, error)
	ListByContent(ctx context.Context, contentID int64) ([]*models.CastMember, error)
	Update(ctx context.Context, c *models.CastMember) error
	Delete(ctx context.Context, id int64) error
}

// ContentLanguageRepository defines the data access contract for ContentLanguage entities.
type ContentLanguageRepository interface {
	Create(ctx context.Context, cl *models.ContentLanguage) (int64, error)
	GetByContent(ctx context.Context, contentID int64) ([]*models.ContentLanguage, error)
	DeleteByContent(ctx context.Context, contentID int64) error
}

// DRMRuleRepository defines the data access contract for DRMRule entities.
type DRMRuleRepository interface {
	Create(ctx context.Context, d *models.DRMRule) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.DRMRule, error)
	GetActive(ctx context.Context) (*models.DRMRule, error)
	List(ctx context.Context, activeOnly bool) ([]*models.DRMRule, error)
	Update(ctx context.Context, d *models.DRMRule) error
	Delete(ctx context.Context, id int64) error
}

// ProducerSubmissionRepository defines the data access contract for ProducerSubmission entities.
type ProducerSubmissionRepository interface {
	Create(ctx context.Context, p *models.ProducerSubmission) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.ProducerSubmission, error)
	GetByContent(ctx context.Context, contentID int64) (*models.ProducerSubmission, error)
	List(ctx context.Context, status *string) ([]*models.ProducerSubmission, error)
	Update(ctx context.Context, p *models.ProducerSubmission) error
	UpdateStatus(ctx context.Context, id int64, status string) error
	Delete(ctx context.Context, id int64) error
}

// SectionItemRepository defines the data access contract for SectionItem entities.
type SectionItemRepository interface {
	Create(ctx context.Context, s *models.SectionItem) (int64, error)
	GetBySection(ctx context.Context, sectionID int64) ([]*models.SectionItem, error)
	DeleteBySection(ctx context.Context, sectionID int64) error
	Update(ctx context.Context, s *models.SectionItem) error
	Delete(ctx context.Context, id int64) error
}

// SettingAuditLogRepository defines the data access contract for SettingAuditLog entities.
type SettingAuditLogRepository interface {
	Create(ctx context.Context, s *models.SettingAuditLog) (int64, error)
	List(ctx context.Context, limit int) ([]*models.SettingAuditLog, error)
}

// UserNotificationRepository defines the data access contract for UserNotification entities.
type UserNotificationRepository interface {
	Create(ctx context.Context, u *models.UserNotification) (int64, error)
	GetByUser(ctx context.Context, userID int64) ([]*models.UserNotification, error)
	MarkRead(ctx context.Context, id int64) error
	MarkReadAll(ctx context.Context, userID int64) error
	Delete(ctx context.Context, id int64) error
}

// UserReferralRepository defines the data access contract for UserReferral entities.
type UserReferralRepository interface {
	Create(ctx context.Context, u *models.UserReferral) (int64, error)
	GetByReferrer(ctx context.Context, referrerID int64) ([]*models.UserReferral, error)
	GetByReferred(ctx context.Context, referredID int64) ([]*models.UserReferral, error)
	GetByCode(ctx context.Context, code string) (*models.UserReferral, error)
}

// UserRoleRepository defines the data access contract for UserRole entities.
type UserRoleRepository interface {
	Create(ctx context.Context, u *models.UserRole) (int64, error)
	GetRolesByUser(ctx context.Context, userID int64) ([]*models.UserRole, error)
	GetUsersByRole(ctx context.Context, roleID int64) ([]*models.UserRole, error)
	DeleteByUser(ctx context.Context, userID int64) error
	DeleteByRole(ctx context.Context, roleID int64) error
}

// WatchHistoryRepository defines the data access contract for WatchHistory entities.
type WatchHistoryRepository interface {
	Create(ctx context.Context, w *models.WatchHistory) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.WatchHistory, error)
	GetByUserAndContent(ctx context.Context, userID, contentID int64) (*models.WatchHistory, error)
	ListByUser(ctx context.Context, userID int64, limit int) ([]*models.WatchHistory, error)
	Update(ctx context.Context, w *models.WatchHistory) error
	Delete(ctx context.Context, id int64) error
}

var _ = time.Second
