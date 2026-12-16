package wire

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/controller"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/handler"
	mediastreamer "github.com/maxxpixels/go-monolith/internal/media-streamer"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/internal/worker"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"github.com/maxxpixels/go-monolith/pkg/dashboardevents"
	"gorm.io/gorm"
)

// Container holds all wired repositories, services, controllers, handlers, and background workers.
// Dependency direction: routes -> controller -> service -> repository -> GORM DB / external clients.
type Container struct {
	// --- Config & Core Infra ---
	Cfg             *config.AppConfig
	DB              *gorm.DB
	TokenManager    *auth.TokenManager
	AsyncDispatcher *async.Dispatcher
	SchemaHelper    *repository.SchemaHelper

	// --- Domain Repositories (GORM ORM) ---
	AuthAccountRepo    repositories.AuthAccountRepository
	CatalogAdminRepo   repositories.CatalogAdminRepository
	PlaybackAdminRepo  repositories.PlaybackAdminRepository
	CommerceAdminRepo  repositories.CommerceAdminRepository
	AdsAdminRepo       repositories.AdsAdminRepository
	ProducerAdminRepo  repositories.ProducerAdminRepository
	AnalyticsAdminRepo repositories.AnalyticsAdminRepository
	SettingsAdminRepo  repositories.SettingsAdminRepository
	AdminOpsRepo       repositories.AdminOpsRepository

	// --- Existing Repositories (GORM implementations) ---
	ContentRepo            repositories.ContentRepository
	BannerRepo             repositories.BannerRepository
	UserRepo               repositories.UserRepository
	TaxRepo                repositories.TaxonomyRepository
	SeriesRepo             repositories.SeriesRepository
	SeasonRepo             repositories.SeasonRepository
	EpisodeRepo            repositories.EpisodeRepository
	DeviceRepo             repositories.DeviceRepository
	ProfileRepo            repositories.ProfileRepository
	RefreshTokenRepo       repositories.RefreshTokenRepository
	PaymentRepo            repositories.PaymentRepository
	PaymentOrderRepo       repositories.PaymentOrderRepository
	CouponRepo             repositories.CouponRepository
	SubscriptionRepo       repositories.SubscriptionRepository
	TVODProductRepo        repositories.TVODProductRepository
	ContentPurchaseRepo    repositories.ContentPurchaseRepository
	PlaybackSessionRepo    repositories.PlaybackSessionRepository
	UserInteractionRepo    repositories.UserInteractionRepository
	WatchlistRepo          repositories.WatchlistRepository
	LiveChannelRepo        repositories.LiveChannelRepository
	LiveEventRepo          repositories.LiveEventRepository
	AdCampaignRepo         repositories.AdCampaignRepository
	AdPlacementRepo        repositories.AdPlacementRepository
	AdEventRepo            repositories.AdEventRepository
	ProducerProfileRepo    repositories.ProducerProfileRepository
	MarketingAgentRepo     repositories.MarketingAgentRepository
	IntroVideoRepo         repositories.IntroVideoRepository
	PortalBannerRepo       repositories.PortalBannerRepository
	LegalPageRepo          repositories.LegalPageRepository
	PageRepo               repositories.PageRepository
	SectionRepo            repositories.SectionRepository
	SystemSettingRepo      repositories.SystemSettingRepository
	ContentViewEventRepo   repositories.ContentViewEventRepository
	AdProviderRepo         repositories.AdProviderRepository
	CastMemberRepo         repositories.CastMemberRepository
	ContentLanguageRepo    repositories.ContentLanguageRepository
	DRMRuleRepo            repositories.DRMRuleRepository
	ProducerSubmissionRepo repositories.ProducerSubmissionRepository
	SectionItemRepo        repositories.SectionItemRepository
	SettingAuditLogRepo    repositories.SettingAuditLogRepository
	UserNotificationRepo   repositories.UserNotificationRepository
	UserReferralRepo       repositories.UserReferralRepository
	UserRoleRepo           repositories.UserRoleRepository
	WatchHistoryRepo       repositories.WatchHistoryRepository

	// --- Domain Services (pure business logic + errgroup concurrency) ---
	AuthDomainService      *service.AuthDomainService
	CatalogDomainService   *service.CatalogDomainService
	PlaybackDomainService  *service.PlaybackDomainService
	CommerceDomainService  *service.CommerceDomainService
	AdsDomainService       *service.AdsDomainService
	ProducerDomainService  *service.ProducerDomainService
	AnalyticsDomainService *service.AnalyticsDomainService
	SettingsDomainService  *service.SettingsDomainService
	AdminOpsDomainService  *service.AdminOpsDomainService

	// --- Existing Modular Services ---
	ContentService         *service.ContentService
	BannerService          *service.BannerService
	UserService            *service.UserService
	SeriesService          *service.SeriesService
	DeviceService          *service.DeviceService
	ProfileService         *service.ProfileService
	RefreshTokenService    *service.RefreshTokenService
	SubscriptionService    *service.SubscriptionService
	CouponService          *service.CouponService
	TVODService            *service.TVODService
	ContentPurchaseService *service.ContentPurchaseService
	PlaybackSessionService *service.PlaybackSessionService
	WatchlistService       *service.WatchlistService
	LiveChannelService     *service.LiveChannelService
	LiveEventService       *service.LiveEventService
	AdService              *service.AdService
	ProducerService        *service.ProducerService
	MarketingService       *service.MarketingService
	IntroVideoService      *service.IntroVideoService
	PortalBannerService    *service.PortalBannerService
	SystemSettingService   *service.SystemSettingService
	AnalyticsService       *service.AnalyticsService

	// --- Controllers (thin HTTP layer) ---
	AuthController      *controller.AuthController
	CatalogController   *controller.CatalogController
	PlaybackController  *controller.PlaybackController
	CommerceController  *controller.CommerceController
	AdsController       *controller.AdsController
	ProducerController  *controller.ProducerController
	AnalyticsController *controller.AnalyticsController
	SettingsController  *controller.SettingsController
	AdminOpsController  *controller.AdminOpsController
	MediaController     *controller.MediaController

	// --- Existing Modular Handlers ---
	ContentHandler         *handler.ContentHandler
	BannerHandler          *handler.BannerHandler
	UserHandler            *handler.UserHandler
	SeriesHandler          *handler.SeriesHandler
	DeviceHandler          *handler.DeviceHandler
	ProfileV2Handler       *handler.ProfileV2Handler
	SubscriptionV2Handler  *handler.SubscriptionV2Handler
	CouponV2Handler        *handler.CouponV2Handler
	TVODHandler            *handler.TVODHandler
	ContentPurchaseHandler *handler.ContentPurchaseHandler
	PlaybackSessionHandler *handler.PlaybackSessionHandler
	WatchlistV2Handler     *handler.WatchlistV2Handler
	LiveChannelHandler     *handler.LiveChannelHandler
	LiveEventHandler       *handler.LiveEventHandler
	AdHandler              *handler.AdHandler
	ProducerV2Handler      *handler.ProducerV2Handler
	MarketingV2Handler     *handler.MarketingV2Handler
	IntroVideoHandler      *handler.IntroVideoHandler
	PortalBannerHandler    *handler.PortalBannerHandler
	SystemSettingHandler   *handler.SystemSettingHandler
	AnalyticsV2Handler     *handler.AnalyticsV2Handler

	// --- Background workers (goroutine-based) ---
	NotificationWorker     *worker.NotificationWorker
	AnalyticsWorker        *worker.AnalyticsWorker
	BillingWorker          *worker.BillingWorker
	EventWorker            *worker.EventWorker
	ScheduledPublishWorker *worker.ScheduledPublishWorker
	BackupWorker           *worker.BackupWorker
	ViewCountWorker        *worker.ViewCountWorker
	DashboardEventsWorker  *dashboardevents.Worker

	// --- Media Streamer & Notifications ---
	StreamPipeline *mediastreamer.StreamPipeline
	BunnyClient    *mediastreamer.BunnyStreamClient
	FCM            *notification.FCMClient
	Email          *notification.EmailSender
	Redis          *cache.Store

	// --- Storage Handler ---
	StorageHandler *handler.StorageHandler
}

// NewContainer builds the full dependency graph from a GORM DB and configuration.
func NewContainer(db *gorm.DB, cfg *config.AppConfig, redisStore *cache.Store) *Container {
	if cfg == nil {
		cfg = &config.AppConfig{}
	}
	asyncDispatcher := async.NewDispatcher(32)
	schemaHelper := repository.NewSchemaHelper(db)

	// --- Domain Repositories ---
	authAccountRepo := repository.NewAuthAccountGormRepository(db, schemaHelper)
	catalogAdminRepo := repository.NewCatalogAdminGormRepository(db, schemaHelper)
	playbackAdminRepo := repository.NewPlaybackAdminGormRepository(db, schemaHelper)
	commerceAdminRepo := repository.NewCommerceAdminGormRepository(db, schemaHelper)
	adsAdminRepo := repository.NewAdsAdminGormRepository(db)
	producerAdminRepo := repository.NewProducerAdminGormRepository(db, schemaHelper, cfg.DataFieldKeys)
	analyticsAdminRepo := repository.NewAnalyticsAdminGormRepository(db, schemaHelper)
	settingsAdminRepo := repository.NewSettingsAdminGormRepository(db, schemaHelper)
	adminOpsRepo := repository.NewAdminOpsGormRepository(db, schemaHelper, cfg.DataFieldKeys)

	// --- Existing Modular Repositories ---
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
	producerProfileRepo := repository.NewGormProducerProfileRepository(db, cfg.DataFieldKeys)
	marketingAgentRepo := repository.NewGormMarketingAgentRepository(db, cfg.DataFieldKeys)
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

	// --- Auth, Media & Notification Clients ---
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, 24*time.Hour, 30*24*time.Hour)
	tokenManager.SetRefreshSessions(refreshTokenRepo)
	tokenManager.SetAccessRevocations(redisStore)
	bunnyClient := mediastreamer.NewBunnyStreamClient(cfg)
	streamPipeline := mediastreamer.NewStreamPipeline(bunnyClient)
	storageHandler := handler.NewStorageHandler(cfg, bunnyClient)
	fcmClient := notification.NewFCMClient(cfg.FirebaseCredentialsPath)
	emailSender := notification.NewEmailSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom, cfg.SMTPFromName)

	// --- Domain Services ---
	adsDomainSvc := service.NewAdsDomainService(adsAdminRepo)
	adsDomainSvc.SetVASTSettings(settingsAdminRepo)
	authDomainSvc := service.NewAuthDomainService(authAccountRepo, tokenManager, redisStore, storageHandler, asyncDispatcher)
	authDomainSvc.SetPortalEmail(emailSender)
	if !authDomainSvc.ConfigurePortalAuthenticator(repository.NewPortalAuthenticatorStore(db), cfg.PortalTOTPEncryptionKey) {
		slog.Warn("portal sign-in requires a valid PORTAL_TOTP_ENCRYPTION_KEY and database")
	}
	catalogDomainSvc := service.NewCatalogDomainService(catalogAdminRepo, emailSender, asyncDispatcher)
	playbackDomainSvc := service.NewPlaybackDomainService(playbackAdminRepo, adsDomainSvc, redisStore)
	playbackDomainSvc.ConfigureBunnySigning(cfg.BunnyStreamCDNHostname, cfg.BunnyStreamTokenAuthKey, cfg.PublicBaseURL)
	playbackDomainSvc.ConfigureAVODSSAI(os.Getenv("AVOD_SSAI_HLS_PREFIX"))
	commerceDomainSvc := service.NewCommerceDomainService(commerceAdminRepo, cfg, emailSender, asyncDispatcher)
	commerceDomainSvc.SetRefundOTPStore(redisStore)
	producerDomainSvc := service.NewProducerDomainService(producerAdminRepo, emailSender, asyncDispatcher, cfg.JWTSecret, redisStore)
	analyticsDomainSvc := service.NewAnalyticsDomainService(analyticsAdminRepo, asyncDispatcher, redisStore)
	settingsDomainSvc := service.NewSettingsDomainService(settingsAdminRepo, redisStore, asyncDispatcher)
	adminOpsDomainSvc := service.NewAdminOpsDomainService(adminOpsRepo, db, cfg, fcmClient, emailSender, asyncDispatcher, redisStore)

	// --- Existing Modular Services ---
	contentService := service.NewContentService(contentRepo, db)
	bannerService := service.NewBannerService(bannerRepo, db)
	userService := service.NewUserService(userRepo, db)
	authDomainSvc.SetPortalPolicy(userService.GetProducerSecurityPolicy)
	playbackDomainSvc.SetPortalPolicy(userService.GetSecurityPolicy)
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

	// --- Controllers ---
	authCtrl := controller.NewAuthController(authDomainSvc, cfg.JWTSecret)
	catalogCtrl := controller.NewCatalogController(catalogDomainSvc)
	catalogCtrl.SetRentalStatus(commerceDomainSvc, cfg.JWTSecret)
	playbackCtrl := controller.NewPlaybackController(playbackDomainSvc, cfg.JWTSecret)
	commerceCtrl := controller.NewCommerceController(commerceDomainSvc, cfg.JWTSecret)
	adsCtrl := controller.NewAdsController(adsDomainSvc)
	producerCtrl := controller.NewProducerController(producerDomainSvc, cfg.JWTSecret)
	analyticsCtrl := controller.NewAnalyticsController(analyticsDomainSvc)
	settingsCtrl := controller.NewSettingsController(settingsDomainSvc)
	adminOpsCtrl := controller.NewAdminOpsController(adminOpsDomainSvc, cfg.JWTSecret)
	mediaCtrl := controller.NewMediaController(streamPipeline, asyncDispatcher)

	// --- Existing Modular Handlers ---
	contentHandler := handler.NewContentHandler(contentService)
	bannerHandler := handler.NewBannerHandler(bannerService)
	userHandler := handler.NewUserHandler(userService, tokenManager, authDomainSvc)
	seriesHandler := handler.NewSeriesHandler(seriesService)
	deviceHandler := handler.NewDeviceHandler(deviceService)
	profileV2Handler := handler.NewProfileV2Handler(profileService)
	subscriptionV2Handler := handler.NewSubscriptionV2Handler(subscriptionService)
	couponV2Handler := handler.NewCouponV2Handler(couponService)
	tvodHandler := handler.NewTVODHandler(tvodService)
	contentPurchaseHandler := handler.NewContentPurchaseHandler(contentPurchaseService)
	playbackSessionHandler := handler.NewPlaybackSessionHandler(playbackSessionService)
	watchlistV2Handler := handler.NewWatchlistV2Handler(watchlistService)
	liveChannelHandler := handler.NewLiveChannelHandler(liveChannelService, tokenManager, commerceAdminRepo)
	liveEventHandler := handler.NewLiveEventHandler(liveEventService)
	adHandler := handler.NewAdHandler(adService)
	producerV2Handler := handler.NewProducerV2Handler(producerService)
	marketingV2Handler := handler.NewMarketingV2Handler(marketingService)
	introVideoHandler := handler.NewIntroVideoHandler(introVideoService)
	portalBannerHandler := handler.NewPortalBannerHandler(portalBannerService)
	systemSettingHandler := handler.NewSystemSettingHandler(systemSettingService)
	analyticsV2Handler := handler.NewAnalyticsV2Handler(analyticsService)

	// --- Workers ---
	notificationWorker := worker.NewNotificationWorker(adminOpsDomainSvc.RunPushCampaigns)
	analyticsWorker := worker.NewAnalyticsWorker()
	billingWorker := worker.NewBillingWorker(commerceDomainSvc.ReconcileRazorpaySubscriptionBatch)
	eventWorker := worker.NewEventWorker()
	scheduledPublishWorker := worker.NewScheduledPublishWorker(db)
	backupWorker := worker.NewBackupWorker(db, cfg)
	viewCountWorker := worker.NewViewCountWorker(db, redisStore)
	var dashboardEventsWorker *dashboardevents.Worker
	dashboardCtx, cancelDashboard := context.WithTimeout(context.Background(), 5*time.Second)
	dashboardStore, dashboardErr := dashboardevents.Open(dashboardCtx, db, strings.EqualFold(cfg.Env, "development"))
	cancelDashboard()
	if dashboardErr != nil {
		slog.Warn("dashboard events unavailable; using existing view counters", "error", dashboardErr)
	} else {
		if redisStore != nil {
			dashboardStore.UseRedis(redisStore.Client())
		}
		playbackDomainSvc.SetViewEvents(dashboardStore, cfg.JWTSecret)
		dashboardEventsWorker = dashboardevents.NewWorker(dashboardStore)
	}

	return &Container{
		Cfg:             cfg,
		DB:              db,
		TokenManager:    tokenManager,
		AsyncDispatcher: asyncDispatcher,
		SchemaHelper:    schemaHelper,

		AuthAccountRepo:    authAccountRepo,
		CatalogAdminRepo:   catalogAdminRepo,
		PlaybackAdminRepo:  playbackAdminRepo,
		CommerceAdminRepo:  commerceAdminRepo,
		AdsAdminRepo:       adsAdminRepo,
		ProducerAdminRepo:  producerAdminRepo,
		AnalyticsAdminRepo: analyticsAdminRepo,
		SettingsAdminRepo:  settingsAdminRepo,
		AdminOpsRepo:       adminOpsRepo,

		ContentRepo:            contentRepo,
		BannerRepo:             bannerRepo,
		UserRepo:               userRepo,
		TaxRepo:                taxRepo,
		SeriesRepo:             seriesRepo,
		SeasonRepo:             seasonRepo,
		EpisodeRepo:            episodeRepo,
		DeviceRepo:             deviceRepo,
		ProfileRepo:            profileRepo,
		RefreshTokenRepo:       refreshTokenRepo,
		PaymentRepo:            paymentRepo,
		PaymentOrderRepo:       paymentOrderRepo,
		CouponRepo:             couponRepo,
		SubscriptionRepo:       subscriptionRepo,
		TVODProductRepo:        tvodProductRepo,
		ContentPurchaseRepo:    contentPurchaseRepo,
		PlaybackSessionRepo:    playbackSessionRepo,
		UserInteractionRepo:    userInteractionRepo,
		WatchlistRepo:          watchlistRepo,
		LiveChannelRepo:        liveChannelRepo,
		LiveEventRepo:          liveEventRepo,
		AdCampaignRepo:         adCampaignRepo,
		AdPlacementRepo:        adPlacementRepo,
		AdEventRepo:            adEventRepo,
		ProducerProfileRepo:    producerProfileRepo,
		MarketingAgentRepo:     marketingAgentRepo,
		IntroVideoRepo:         introVideoRepo,
		PortalBannerRepo:       portalBannerRepo,
		LegalPageRepo:          legalPageRepo,
		PageRepo:               pageRepo,
		SectionRepo:            sectionRepo,
		SystemSettingRepo:      systemSettingRepo,
		ContentViewEventRepo:   contentViewEventRepo,
		AdProviderRepo:         adProviderRepo,
		CastMemberRepo:         castMemberRepo,
		ContentLanguageRepo:    contentLanguageRepo,
		DRMRuleRepo:            drmRuleRepo,
		ProducerSubmissionRepo: producerSubmissionRepo,
		SectionItemRepo:        sectionItemRepo,
		SettingAuditLogRepo:    settingAuditLogRepo,
		UserNotificationRepo:   userNotificationRepo,
		UserReferralRepo:       userReferralRepo,
		UserRoleRepo:           userRoleRepo,
		WatchHistoryRepo:       watchHistoryRepo,

		AuthDomainService:      authDomainSvc,
		CatalogDomainService:   catalogDomainSvc,
		PlaybackDomainService:  playbackDomainSvc,
		CommerceDomainService:  commerceDomainSvc,
		AdsDomainService:       adsDomainSvc,
		ProducerDomainService:  producerDomainSvc,
		AnalyticsDomainService: analyticsDomainSvc,
		SettingsDomainService:  settingsDomainSvc,
		AdminOpsDomainService:  adminOpsDomainSvc,

		ContentService:         contentService,
		BannerService:          bannerService,
		UserService:            userService,
		SeriesService:          seriesService,
		DeviceService:          deviceService,
		ProfileService:         profileService,
		RefreshTokenService:    refreshTokenService,
		SubscriptionService:    subscriptionService,
		CouponService:          couponService,
		TVODService:            tvodService,
		ContentPurchaseService: contentPurchaseService,
		PlaybackSessionService: playbackSessionService,
		WatchlistService:       watchlistService,
		LiveChannelService:     liveChannelService,
		LiveEventService:       liveEventService,
		AdService:              adService,
		ProducerService:        producerService,
		MarketingService:       marketingService,
		IntroVideoService:      introVideoService,
		PortalBannerService:    portalBannerService,
		SystemSettingService:   systemSettingService,
		AnalyticsService:       analyticsService,

		AuthController:      authCtrl,
		CatalogController:   catalogCtrl,
		PlaybackController:  playbackCtrl,
		CommerceController:  commerceCtrl,
		AdsController:       adsCtrl,
		ProducerController:  producerCtrl,
		AnalyticsController: analyticsCtrl,
		SettingsController:  settingsCtrl,
		AdminOpsController:  adminOpsCtrl,
		MediaController:     mediaCtrl,

		ContentHandler:         contentHandler,
		BannerHandler:          bannerHandler,
		UserHandler:            userHandler,
		SeriesHandler:          seriesHandler,
		DeviceHandler:          deviceHandler,
		ProfileV2Handler:       profileV2Handler,
		SubscriptionV2Handler:  subscriptionV2Handler,
		CouponV2Handler:        couponV2Handler,
		TVODHandler:            tvodHandler,
		ContentPurchaseHandler: contentPurchaseHandler,
		PlaybackSessionHandler: playbackSessionHandler,
		WatchlistV2Handler:     watchlistV2Handler,
		LiveChannelHandler:     liveChannelHandler,
		LiveEventHandler:       liveEventHandler,
		AdHandler:              adHandler,
		ProducerV2Handler:      producerV2Handler,
		MarketingV2Handler:     marketingV2Handler,
		IntroVideoHandler:      introVideoHandler,
		PortalBannerHandler:    portalBannerHandler,
		SystemSettingHandler:   systemSettingHandler,
		AnalyticsV2Handler:     analyticsV2Handler,

		NotificationWorker:     notificationWorker,
		AnalyticsWorker:        analyticsWorker,
		BillingWorker:          billingWorker,
		EventWorker:            eventWorker,
		ScheduledPublishWorker: scheduledPublishWorker,
		BackupWorker:           backupWorker,
		ViewCountWorker:        viewCountWorker,
		DashboardEventsWorker:  dashboardEventsWorker,

		StreamPipeline: streamPipeline,
		BunnyClient:    bunnyClient,
		FCM:            fcmClient,
		Email:          emailSender,
		Redis:          redisStore,
		StorageHandler: storageHandler,
	}
}

// StartWorkers launches all background goroutine workers.
func (c *Container) StartWorkers() {
	c.NotificationWorker.Start()
	c.AnalyticsWorker.Start()
	c.BillingWorker.Start()
	c.EventWorker.Start()
	c.ScheduledPublishWorker.Start()
	if c.BackupWorker != nil {
		c.BackupWorker.Start()
	}
	if c.ViewCountWorker != nil {
		c.ViewCountWorker.Start()
	}
	if c.DashboardEventsWorker != nil {
		c.DashboardEventsWorker.Start()
	}
}

// StopWorkers gracefully shuts down all background workers and drains in-flight async tasks.
func (c *Container) StopWorkers() {
	if c.DashboardEventsWorker != nil {
		c.DashboardEventsWorker.Stop()
	}
	if c.ViewCountWorker != nil {
		c.ViewCountWorker.Stop()
	}
	c.NotificationWorker.Stop()
	c.AnalyticsWorker.Stop()
	c.BillingWorker.Stop()
	c.EventWorker.Stop()
	c.ScheduledPublishWorker.Stop()
	if c.BackupWorker != nil {
		c.BackupWorker.Stop()
	}
	if c.AsyncDispatcher != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = c.AsyncDispatcher.Shutdown(ctx)
	}
}
