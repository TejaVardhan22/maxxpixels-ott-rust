package wire

import (
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/handler"
	"github.com/maxxpixels/go-monolith/internal/media-streamer"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/internal/worker"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"github.com/maxxpixels/go-monolith/pkg/kafka"
	"gorm.io/gorm"
)

// Container holds all wired services, handlers, and background workers.
// It enforces dependency direction: handlers -> services -> repositories -> DB.
type Container struct {
	// --- Config ---
	Cfg          *config.AppConfig
	DB           *gorm.DB
	TokenManager *auth.TokenManager

	// --- Repositories (GORM implementations) ---
	ContentRepo         repositories.ContentRepository
	BannerRepo          repositories.BannerRepository
	UserRepo            repositories.UserRepository
	TaxRepo             repositories.TaxonomyRepository
	SeriesRepo          repositories.SeriesRepository
	SeasonRepo          repositories.SeasonRepository
	EpisodeRepo         repositories.EpisodeRepository
	DeviceRepo          repositories.DeviceRepository
	ProfileRepo         repositories.ProfileRepository
	RefreshTokenRepo    repositories.RefreshTokenRepository
	PaymentRepo         repositories.PaymentRepository
	PaymentOrderRepo    repositories.PaymentOrderRepository
	CouponRepo          repositories.CouponRepository
	SubscriptionRepo    repositories.SubscriptionRepository
	TVODProductRepo     repositories.TVODProductRepository
	ContentPurchaseRepo repositories.ContentPurchaseRepository
	PlaybackSessionRepo repositories.PlaybackSessionRepository
	UserInteractionRepo repositories.UserInteractionRepository
	WatchlistRepo       repositories.WatchlistRepository
	LiveChannelRepo     repositories.LiveChannelRepository
	LiveEventRepo       repositories.LiveEventRepository
	AdCampaignRepo      repositories.AdCampaignRepository
	AdPlacementRepo     repositories.AdPlacementRepository
	AdEventRepo         repositories.AdEventRepository
	ProducerProfileRepo repositories.ProducerProfileRepository
	MarketingAgentRepo  repositories.MarketingAgentRepository
	IntroVideoRepo      repositories.IntroVideoRepository
	PortalBannerRepo    repositories.PortalBannerRepository
	LegalPageRepo       repositories.LegalPageRepository
	PageRepo            repositories.PageRepository
	SectionRepo         repositories.SectionRepository
	SystemSettingRepo   repositories.SystemSettingRepository
	ContentViewEventRepo repositories.ContentViewEventRepository
	AdProviderRepo       repositories.AdProviderRepository
	CastMemberRepo       repositories.CastMemberRepository
	ContentLanguageRepo  repositories.ContentLanguageRepository
	DRMRuleRepo          repositories.DRMRuleRepository
	ProducerSubmissionRepo repositories.ProducerSubmissionRepository
	SectionItemRepo      repositories.SectionItemRepository
	SettingAuditLogRepo  repositories.SettingAuditLogRepository
	UserNotificationRepo repositories.UserNotificationRepository
	UserReferralRepo     repositories.UserReferralRepository
	UserRoleRepo         repositories.UserRoleRepository
	WatchHistoryRepo     repositories.WatchHistoryRepository

	// --- Services (business logic + transactions) ---
	ContentService      *service.ContentService
	BannerService       *service.BannerService
	UserService         *service.UserService
	SeriesService       *service.SeriesService
	DeviceService       *service.DeviceService
	ProfileService      *service.ProfileService
	RefreshTokenService *service.RefreshTokenService
	SubscriptionService *service.SubscriptionService
	CouponService       *service.CouponService
	TVODService         *service.TVODService
	ContentPurchaseService *service.ContentPurchaseService
	PlaybackSessionService *service.PlaybackSessionService
	WatchlistService    *service.WatchlistService
	LiveChannelService  *service.LiveChannelService
	LiveEventService    *service.LiveEventService
	AdService           *service.AdService
	ProducerService     *service.ProducerService
	MarketingService    *service.MarketingService
	IntroVideoService   *service.IntroVideoService
	PortalBannerService *service.PortalBannerService
	SystemSettingService *service.SystemSettingService
	AnalyticsService    *service.AnalyticsService

	// --- Handlers (thin HTTP layer) ---
	ContentHandler      *handler.ContentHandler
	BannerHandler       *handler.BannerHandler
	UserHandler         *handler.UserHandler
	SeriesHandler       *handler.SeriesHandler
	DeviceHandler       *handler.DeviceHandler
	ProfileV2Handler    *handler.ProfileV2Handler
	SubscriptionV2Handler *handler.SubscriptionV2Handler
	CouponV2Handler     *handler.CouponV2Handler
	TVODHandler         *handler.TVODHandler
	ContentPurchaseHandler *handler.ContentPurchaseHandler
	PlaybackSessionHandler *handler.PlaybackSessionHandler
	WatchlistV2Handler  *handler.WatchlistV2Handler
	LiveChannelHandler  *handler.LiveChannelHandler
	LiveEventHandler    *handler.LiveEventHandler
	AdHandler           *handler.AdHandler
	ProducerV2Handler   *handler.ProducerV2Handler
	MarketingV2Handler  *handler.MarketingV2Handler
	IntroVideoHandler   *handler.IntroVideoHandler
	PortalBannerHandler *handler.PortalBannerHandler
	SystemSettingHandler *handler.SystemSettingHandler
	AnalyticsV2Handler  *handler.AnalyticsV2Handler

	// --- Background workers (goroutine-based) ---
	NotificationWorker      *worker.NotificationWorker
	AnalyticsWorker         *worker.AnalyticsWorker
	BillingWorker           *worker.BillingWorker
	EventWorker             *worker.EventWorker
	ScheduledPublishWorker  *worker.ScheduledPublishWorker
	BackupWorker            *worker.BackupWorker

	// --- Media Streamer (Google Drive to Bunny.net Stream) ---
	StreamPipeline *mediastreamer.StreamPipeline
	BunnyClient    *mediastreamer.BunnyStreamClient

	// --- Notifications ---
	FCM *notification.FCMClient
	Email *notification.EmailSender
	Kafka *kafka.Publisher
	Redis *cache.Store

	// --- Storage Handler (file uploads to local disk) ---
	StorageHandler *handler.StorageHandler
}

// NewContainer builds the full dependency graph from a GORM DB.
func NewContainer(db *gorm.DB, cfg *config.AppConfig, kafkaPublisher *kafka.Publisher, redisStore *cache.Store) *Container {
	// --- Repositories ---
	contentRepo := repository.NewGormContentRepository(db)
	bannerRepo := repository.NewGormBannerRepository(db)
	userRepo := repository.NewGormUserRepository(db)
	taxRepo := repository.NewGormTaxonomyRepository(db)
	seriesRepo := repository.NewGormSeriesRepository(db)
	seasonRepo := repository.NewGormSeasonRepository(db)
	episodeRepo := repository.NewGormEpisodeRepository(db)
	deviceRepo := repository.NewGormDeviceRepository(db)
	profileRepo := repository.NewGormProfileRepository(db)
	refreshTokenRepo := repository.NewGormRefreshTokenRepository(db)
	paymentRepo := repository.NewGormPaymentRepository(db)
	paymentOrderRepo := repository.NewGormPaymentOrderRepository(db)
	couponRepo := repository.NewGormCouponRepository(db)
	subscriptionRepo := repository.NewGormSubscriptionRepository(db)
	tvodProductRepo := repository.NewGormTVODProductRepository(db)
	contentPurchaseRepo := repository.NewGormContentPurchaseRepository(db)
	playbackSessionRepo := repository.NewGormPlaybackSessionRepository(db)
	userInteractionRepo := repository.NewGormUserInteractionRepository(db)
	watchlistRepo := repository.NewGormWatchlistRepository(db)
	liveChannelRepo := repository.NewGormLiveChannelRepository(db)
	liveEventRepo := repository.NewGormLiveEventRepository(db)
	adCampaignRepo := repository.NewGormAdCampaignRepository(db)
	adPlacementRepo := repository.NewGormAdPlacementRepository(db)
	adEventRepo := repository.NewGormAdEventRepository(db)
	producerProfileRepo := repository.NewGormProducerProfileRepository(db)
	marketingAgentRepo := repository.NewGormMarketingAgentRepository(db)
	introVideoRepo := repository.NewGormIntroVideoRepository(db)
	portalBannerRepo := repository.NewGormPortalBannerRepository(db)
	legalPageRepo := repository.NewGormLegalPageRepository(db)
	pageRepo := repository.NewGormPageRepository(db)
	sectionRepo := repository.NewGormSectionRepository(db)
	systemSettingRepo := repository.NewGormSystemSettingRepository(db)
	contentViewEventRepo := repository.NewGormContentViewEventRepository(db)
	adProviderRepo := repository.NewGormAdProviderRepository(db)
	castMemberRepo := repository.NewGormCastMemberRepository(db)
	contentLanguageRepo := repository.NewGormContentLanguageRepository(db)
	drmRuleRepo := repository.NewGormDRMRuleRepository(db)
	producerSubmissionRepo := repository.NewGormProducerSubmissionRepository(db)
	sectionItemRepo := repository.NewGormSectionItemRepository(db)
	settingAuditLogRepo := repository.NewGormSettingAuditLogRepository(db)
	userNotificationRepo := repository.NewGormUserNotificationRepository(db)
	userReferralRepo := repository.NewGormUserReferralRepository(db)
	userRoleRepo := repository.NewGormUserRoleRepository(db)
	watchHistoryRepo := repository.NewGormWatchHistoryRepository(db)

	// --- Services ---
	contentService := service.NewContentService(contentRepo, db)
	bannerService := service.NewBannerService(bannerRepo, db)
	userService := service.NewUserService(userRepo, db)
	seriesService := service.NewSeriesService(seriesRepo, db)
	deviceService := service.NewDeviceService(deviceRepo, db)
	profileService := service.NewProfileService(profileRepo, db)
	refreshTokenService := service.NewRefreshTokenService(refreshTokenRepo, db)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo, db)
	couponService := service.NewCouponService(couponRepo, db)
	tvodService := service.NewTVODService(tvodProductRepo, db)
	contentPurchaseService := service.NewContentPurchaseService(contentPurchaseRepo, db)
	playbackSessionService := service.NewPlaybackSessionService(playbackSessionRepo, db)
	watchlistService := service.NewWatchlistService(watchlistRepo, db)
	liveChannelService := service.NewLiveChannelService(liveChannelRepo, db)
	liveEventService := service.NewLiveEventService(liveEventRepo, db)
	adService := service.NewAdService(adCampaignRepo, adPlacementRepo, adEventRepo, db)
	producerService := service.NewProducerService(producerProfileRepo, db)
	marketingService := service.NewMarketingService(marketingAgentRepo, db)
	introVideoService := service.NewIntroVideoService(introVideoRepo, db)
	portalBannerService := service.NewPortalBannerService(portalBannerRepo, db)
	systemSettingService := service.NewSystemSettingService(systemSettingRepo, db)
	analyticsService := service.NewAnalyticsService(contentViewEventRepo, db)

	// --- Auth ---
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, 24*time.Hour, 30*24*time.Hour)

	// --- Handlers ---
	contentHandler := handler.NewContentHandler(contentService)
	bannerHandler := handler.NewBannerHandler(bannerService)
	userHandler := handler.NewUserHandler(userService, tokenManager)
	seriesHandler := handler.NewSeriesHandler(seriesService)
	deviceHandler := handler.NewDeviceHandler(deviceService)
	profileV2Handler := handler.NewProfileV2Handler(profileService)
	subscriptionV2Handler := handler.NewSubscriptionV2Handler(subscriptionService)
	couponV2Handler := handler.NewCouponV2Handler(couponService)
	tvodHandler := handler.NewTVODHandler(tvodService)
	contentPurchaseHandler := handler.NewContentPurchaseHandler(contentPurchaseService)
	playbackSessionHandler := handler.NewPlaybackSessionHandler(playbackSessionService)
	watchlistV2Handler := handler.NewWatchlistV2Handler(watchlistService)
	liveChannelHandler := handler.NewLiveChannelHandler(liveChannelService)
	liveEventHandler := handler.NewLiveEventHandler(liveEventService)
	adHandler := handler.NewAdHandler(adService)
	producerV2Handler := handler.NewProducerV2Handler(producerService)
	marketingV2Handler := handler.NewMarketingV2Handler(marketingService)
	introVideoHandler := handler.NewIntroVideoHandler(introVideoService)
	portalBannerHandler := handler.NewPortalBannerHandler(portalBannerService)
	systemSettingHandler := handler.NewSystemSettingHandler(systemSettingService)
	analyticsV2Handler := handler.NewAnalyticsV2Handler(analyticsService)

	// --- Workers ---
	notificationWorker := worker.NewNotificationWorker()
	analyticsWorker := worker.NewAnalyticsWorker()
	billingWorker := worker.NewBillingWorker()
	eventWorker := worker.NewEventWorker()
	scheduledPublishWorker := worker.NewScheduledPublishWorker(db)

	// --- Media Streamer ---
	bunnyClient := mediastreamer.NewBunnyStreamClient(cfg)
	streamPipeline := mediastreamer.NewStreamPipeline(bunnyClient)

	// --- Storage Handler ---
	storageHandler := handler.NewStorageHandler(cfg, bunnyClient)

	fcmClient := notification.NewFCMClient(cfg.FirebaseCredentialsPath)
	emailSender := notification.NewEmailSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom, cfg.SMTPFromName)

	c := &Container{
		Cfg:          cfg,
		DB:           db,
		TokenManager: tokenManager,

		ContentRepo:         contentRepo,
		BannerRepo:          bannerRepo,
		UserRepo:            userRepo,
		TaxRepo:             taxRepo,
		SeriesRepo:          seriesRepo,
		SeasonRepo:          seasonRepo,
		EpisodeRepo:         episodeRepo,
		DeviceRepo:          deviceRepo,
		ProfileRepo:         profileRepo,
		RefreshTokenRepo:    refreshTokenRepo,
		PaymentRepo:         paymentRepo,
		PaymentOrderRepo:    paymentOrderRepo,
		CouponRepo:          couponRepo,
		SubscriptionRepo:    subscriptionRepo,
		TVODProductRepo:     tvodProductRepo,
		ContentPurchaseRepo: contentPurchaseRepo,
		PlaybackSessionRepo: playbackSessionRepo,
		UserInteractionRepo: userInteractionRepo,
		WatchlistRepo:       watchlistRepo,
		LiveChannelRepo:     liveChannelRepo,
		LiveEventRepo:       liveEventRepo,
		AdCampaignRepo:      adCampaignRepo,
		AdPlacementRepo:     adPlacementRepo,
		AdEventRepo:         adEventRepo,
		ProducerProfileRepo: producerProfileRepo,
		MarketingAgentRepo:  marketingAgentRepo,
		IntroVideoRepo:      introVideoRepo,
		PortalBannerRepo:    portalBannerRepo,
		LegalPageRepo:       legalPageRepo,
		PageRepo:            pageRepo,
		SectionRepo:         sectionRepo,
		SystemSettingRepo:   systemSettingRepo,
		ContentViewEventRepo: contentViewEventRepo,
		AdProviderRepo:       adProviderRepo,
		CastMemberRepo:       castMemberRepo,
		ContentLanguageRepo:  contentLanguageRepo,
		DRMRuleRepo:          drmRuleRepo,
		ProducerSubmissionRepo: producerSubmissionRepo,
		SectionItemRepo:      sectionItemRepo,
		SettingAuditLogRepo:  settingAuditLogRepo,
		UserNotificationRepo: userNotificationRepo,
		UserReferralRepo:     userReferralRepo,
		UserRoleRepo:         userRoleRepo,
		WatchHistoryRepo:     watchHistoryRepo,

		ContentService:      contentService,
		BannerService:       bannerService,
		UserService:         userService,
		SeriesService:       seriesService,
		DeviceService:       deviceService,
		ProfileService:      profileService,
		RefreshTokenService: refreshTokenService,
		SubscriptionService: subscriptionService,
		CouponService:       couponService,
		TVODService:         tvodService,
		ContentPurchaseService: contentPurchaseService,
		PlaybackSessionService: playbackSessionService,
		WatchlistService:    watchlistService,
		LiveChannelService:  liveChannelService,
		LiveEventService:    liveEventService,
		AdService:           adService,
		ProducerService:     producerService,
		MarketingService:    marketingService,
		IntroVideoService:   introVideoService,
		PortalBannerService: portalBannerService,
		SystemSettingService: systemSettingService,
		AnalyticsService:    analyticsService,

		ContentHandler:      contentHandler,
		BannerHandler:       bannerHandler,
		UserHandler:         userHandler,
		SeriesHandler:       seriesHandler,
		DeviceHandler:       deviceHandler,
		ProfileV2Handler:    profileV2Handler,
		SubscriptionV2Handler: subscriptionV2Handler,
		CouponV2Handler:     couponV2Handler,
		TVODHandler:         tvodHandler,
		ContentPurchaseHandler: contentPurchaseHandler,
		PlaybackSessionHandler: playbackSessionHandler,
		WatchlistV2Handler:  watchlistV2Handler,
		LiveChannelHandler:  liveChannelHandler,
		LiveEventHandler:    liveEventHandler,
		AdHandler:           adHandler,
		ProducerV2Handler:   producerV2Handler,
		MarketingV2Handler:  marketingV2Handler,
		IntroVideoHandler:   introVideoHandler,
		PortalBannerHandler: portalBannerHandler,
		SystemSettingHandler: systemSettingHandler,
		AnalyticsV2Handler:  analyticsV2Handler,

		NotificationWorker:     notificationWorker,
		AnalyticsWorker:        analyticsWorker,
		BillingWorker:          billingWorker,
		EventWorker:            eventWorker,
		ScheduledPublishWorker: scheduledPublishWorker,

		StreamPipeline: streamPipeline,
		BunnyClient:    bunnyClient,
		FCM:            fcmClient,
		Email:          emailSender,
		Kafka:          kafkaPublisher,
		Redis:          redisStore,
		StorageHandler: storageHandler,
	}
	c.BackupWorker = worker.NewBackupWorker(db, cfg)
	return c
}

// StartWorkers launches all background goroutine workers.
func (c *Container) StartWorkers() {
	c.NotificationWorker.Start()
	c.AnalyticsWorker.Start()
	c.BillingWorker.Start()
	c.EventWorker.Start()
	c.ScheduledPublishWorker.Start()
	if c.BackupWorker != nil { c.BackupWorker.Start() }
}

// StopWorkers gracefully shuts down all background workers.
func (c *Container) StopWorkers() {
	c.NotificationWorker.Stop()
	c.AnalyticsWorker.Stop()
	c.BillingWorker.Stop()
	c.EventWorker.Stop()
	c.ScheduledPublishWorker.Stop()
	if c.BackupWorker != nil { c.BackupWorker.Stop() }
}
