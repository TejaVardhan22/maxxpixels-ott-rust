package repositories

import (
	"context"
	"time"
)

// SubStatusRow represents an active subscription joined with its plan details.
type SubStatusRow = map[string]interface{}

// DevicePlanLimits represents plan limits for a user's device summary.
type DevicePlanLimits struct {
	Name                 string
	MaxDevices           int
	MaxConcurrentStreams int
	MaxProfiles          int
	MaxResolution        string
}

// DeviceBreakdownItem holds device/platform distribution stats.
type DeviceBreakdownItem struct {
	Platform       string  `json:"platform"`
	Device         string  `json:"device"`
	Count          int64   `json:"count"`
	Percentage     float64 `json:"percentage"`
	ActiveSessions int64   `json:"activeSessions"`
}

// TrendPoint holds a single point in a dashboard/analytics time series.
type TrendPoint struct {
	Label      string  `json:"label"`
	Revenue    float64 `json:"revenue"`
	Users      int64   `json:"users"`
	WatchHours float64 `json:"watchHours"`
	Streams    int64   `json:"streams"`
}

// TopContentItem holds top-performing content row metrics.
type TopContentItem struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	ContentType  string  `json:"contentType"`
	TotalViews   int64   `json:"totalViews"`
	WatchHours   float64 `json:"watchHours"`
	TotalRevenue float64 `json:"totalRevenue"`
	Rating       string  `json:"rating,omitempty"`
	UniqueViews  int64   `json:"uniqueViews,omitempty"`
	AdsEligible  bool    `json:"adsEligible,omitempty"`
}

// GeoStatItem holds country-level view/user aggregation.
type GeoStatItem struct {
	Country string `json:"country"`
	Users   int64  `json:"users"`
	Views   int64  `json:"views"`
}

// ProducerPerfItem holds per-title performance for a producer.
type ProducerPerfItem struct {
	ID            int64   `json:"id"`
	Title         string  `json:"title"`
	ContentType   string  `json:"contentType"`
	Status        string  `json:"status"`
	TotalViews    int64   `json:"totalViews"`
	UniqueViews   int64   `json:"uniqueViews"`
	WatchHours    float64 `json:"watchHours"`
	AdImpressions int64   `json:"adImpressions"`
	VastAdsPlayed int64   `json:"vastAdsPlayed"`
	AdsRun        int64   `json:"adsRun"`
}

// DeviceUpsertInput carries client-supplied metadata persisted when registering or updating a device.
type DeviceUpsertInput struct {
	AllowReactivate bool
	DeviceID        string
	DeviceName      string
	DeviceBrand     string
	DeviceModel     string
	DeviceType      string
	Platform        string
	OSName          string
	OSVersion       string
	BrowserName     string
	BrowserVersion  string
	AppVersion      string
	AppBuild        string
	AppSource       string
	UserAgent       string
	FCMToken        string
	IPAddress       string
	IsEmulator      *bool
	IsTablet        *bool
}

// AuthAccountRepository handles user auth accounts, OTP logins, profiles, user devices, and referrals.
type AuthAccountRepository interface {
	EnsureDevicesSchema()
	FindUserByPhones(ctx context.Context, phones []string) (map[string]interface{}, error)
	FindUserByEmail(ctx context.Context, email string) (map[string]interface{}, error)
	IsProducerOnlyUser(ctx context.Context, userID int64) bool
	GrantUserRoleAndProfile(ctx context.Context, userID int64, fullName, email, plusPhone string, now time.Time) error
	CreateOTPUser(ctx context.Context, uuid, email, plusPhone, fullName string, now time.Time) (int64, error)
	UpdateUserLogin(ctx context.Context, userID int64, email string, now time.Time) error
	WithUserDeviceLock(ctx context.Context, userID int64, run func(AuthAccountRepository) error) error
	GetUserDeviceByDeviceID(ctx context.Context, userID int64, deviceID string) (exists bool, isActive bool, err error)
	DeviceAllowsCredential(ctx context.Context, userID int64, deviceID string, authenticatedAt time.Time) (bool, error)
	CountActiveUserDevices(ctx context.Context, userID int64) (int64, error)
	IsAdminOrProducerUser(ctx context.Context, userID int64) bool
	ListActiveStreamingDeviceIDs(ctx context.Context, userID int64, staleWindow time.Duration) ([]string, int64, error)
	UpsertUserDevice(ctx context.Context, userID int64, input DeviceUpsertInput, now time.Time) error
	GetUserRoleNames(ctx context.Context, userID int64) ([]string, error)
	GetUserSummaryByID(ctx context.Context, userID int64) (map[string]interface{}, error)
	GetUserAuthSecrets(ctx context.Context, userID int64) (passwordHash, parentalPIN string, err error)
	GetDefaultProfileAvatar(ctx context.Context, userID int64) string
	UpdateUserProfileFields(ctx context.Context, userID int64, updates map[string]interface{}) error
	SetVerifiedUserEmail(ctx context.Context, userID int64, previous, next string) (bool, error)
	UpdateDefaultProfileFields(ctx context.Context, userID int64, updates map[string]interface{}) error
	HasActiveSubscription(ctx context.Context, userID int64) (bool, map[string]interface{})
	ListUserDevices(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	CountUserProfiles(ctx context.Context, userID int64) int64
	GetUserActivePlanLimits(ctx context.Context, userID int64) DevicePlanLimits
	LogoutOtherDevices(ctx context.Context, userID int64, currentDeviceID string) error
	RevokeUserDevice(ctx context.Context, userID int64, deviceID string) error
	GetReferralStats(ctx context.Context, userID int64) (totalInvited, pendingCount, rewardedCount, totalRewardDays int64, err error)
	ListReferralHistory(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	GetAppliedReferral(ctx context.Context, userID int64) (map[string]interface{}, error)
	CountUserReferralsAsReferred(ctx context.Context, userID int64) (int64, error)
	CreateReferral(ctx context.Context, referrerID, referredID int64, code string, now time.Time) error
}

type MovieListFilter struct {
	Status      string
	Type        string
	ContentType string
	Language    string
	Title       string
}

// CatalogAdminRepository manages public catalog views and admin movies/series/taxonomies/CMS CRUD.
type CatalogAdminRepository interface {
	ListPublicTaxonomies(ctx context.Context, table string, activeOnly bool) ([]map[string]interface{}, error)
	ListPublicSectionsWithItems(ctx context.Context) ([]map[string]interface{}, error)
	ListPublicSectionItems(ctx context.Context, sectionID int64, language string) ([]map[string]interface{}, error)
	ReorderSections(ctx context.Context, ids []int64) error
	ListPublishedByLanguage(ctx context.Context, where string, args []interface{}) ([]map[string]interface{}, error)
	GetActiveIntroVideo(ctx context.Context) (map[string]interface{}, error)
	ListActivePortalBanners(ctx context.Context, portalKey string, language string) ([]map[string]interface{}, error)
	ListLegalPages(ctx context.Context) ([]map[string]interface{}, error)
	GetLegalPageBySlug(ctx context.Context, slug string) (map[string]interface{}, error)
	ListPublicBanners(ctx context.Context, activeOnly bool, platform string) ([]map[string]interface{}, error)
	GetPublicCatalogDetail(ctx context.Context, idOrSlug string, bunnyCDNHost string) (map[string]interface{}, error)
	ListPublicCategoryContent(ctx context.Context, categoryIDOrSlug string) ([]map[string]interface{}, error)

	ListMovies(ctx context.Context, filter MovieListFilter, size, offset int, publishedOnly bool) ([]map[string]interface{}, int64, error)
	GetAdminMovie(ctx context.Context, id int64, bunnyCDNHost string) (map[string]interface{}, error)
	CreateAdminMovie(ctx context.Context, normalizedBody, rawBody map[string]interface{}) (map[string]interface{}, int64, error)
	UpdateAdminMovie(ctx context.Context, id int64, normalizedBody, rawBody map[string]interface{}) error
	DeleteContent(ctx context.Context, id int64) error
	ResolveProducerIDByName(ctx context.Context, name string) int64
	GetPublishedContentNotificationTarget(ctx context.Context, contentID int64) (title string, producerID int64, producerEmail string)
	RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string)

	ListSeries(ctx context.Context) ([]map[string]interface{}, error)
	CreateSeries(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	GetSeries(ctx context.Context, id int64) (map[string]interface{}, error)
	UpdateSeries(ctx context.Context, id int64, body map[string]interface{}) error
	DeleteSeriesCascade(ctx context.Context, id int64) error
	ListSeasons(ctx context.Context, seriesID int64) ([]map[string]interface{}, error)
	CreateSeason(ctx context.Context, seriesID int64, body map[string]interface{}) (map[string]interface{}, error)
	UpdateSeason(ctx context.Context, seriesID, seasonID int64, body map[string]interface{}) error
	DeleteSeasonCascade(ctx context.Context, seriesID, seasonID int64) error
	ListPublicEpisodes(ctx context.Context, seasonID int64) ([]map[string]interface{}, error)
	ListEpisodes(ctx context.Context, seasonID int64) ([]map[string]interface{}, error)
	CreateEpisode(ctx context.Context, seasonID int64, body map[string]interface{}) (map[string]interface{}, error)
	UpdateEpisode(ctx context.Context, seasonID, episodeID int64, body map[string]interface{}) error
	DeleteEpisode(ctx context.Context, seasonID, episodeID int64) error

	ListTaxonomy(ctx context.Context, table string) ([]map[string]interface{}, error)
	GetTaxonomyItem(ctx context.Context, table, idField, idStr string) (map[string]interface{}, error)
	CreateTaxonomy(ctx context.Context, table string, body map[string]interface{}) (map[string]interface{}, error)
	UpdateTaxonomy(ctx context.Context, table, idField, idStr string, body map[string]interface{}) (interface{}, error)
	DeleteTaxonomy(ctx context.Context, table, idField, idStr string) (interface{}, error)

	ListCastMembers(ctx context.Context) ([]map[string]interface{}, error)
	CreateCastMember(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	UpdateCastMember(ctx context.Context, id int64, body map[string]interface{}) error
	DeleteCastMember(ctx context.Context, id int64) error

	ListTableRows(ctx context.Context, table, orderBy string) ([]map[string]interface{}, error)
	CreateTableRow(ctx context.Context, table string, body map[string]interface{}) (map[string]interface{}, error)
	UpdateTableRow(ctx context.Context, table string, id int64, body map[string]interface{}) error
	DeleteTableRow(ctx context.Context, table string, id int64) error

	ListSectionItems(ctx context.Context, sectionID int64) ([]map[string]interface{}, error)
	AddSectionItem(ctx context.Context, sectionID int64, body map[string]interface{}) (map[string]interface{}, error)
	RemoveSectionItem(ctx context.Context, sectionID, itemID int64) error
	ActivateIntroVideo(ctx context.Context, id int64) error
	UpdateLegalPage(ctx context.Context, key string, body map[string]interface{}) error
	DeleteLegalPage(ctx context.Context, key string) error
}

// PlaybackAdminRepository handles video play authorization lookups, watch history, sessions, and view counts.
type PlaybackAdminRepository interface {
	GetContentForPlayback(ctx context.Context, contentID int64) (map[string]interface{}, error)
	GetContentBySlug(ctx context.Context, slug string) (map[string]interface{}, error)
	GetEpisodeForPlayback(ctx context.Context, contentID, episodeID int64) (map[string]interface{}, error)
	GetMoviePlaybackRow(ctx context.Context, contentID int64) (map[string]interface{}, error)
	IsAdminUser(ctx context.Context, userID int64) bool
	HasActiveTVODPurchase(ctx context.Context, userID, contentID int64) (bool, error)
	HasActiveEpisodeTVODPurchase(ctx context.Context, userID, contentID, episodeID int64) (bool, error)
	LookupActiveSubscription(ctx context.Context, userID int64) (map[string]interface{}, error)
	ResolveDefaultProfileID(ctx context.Context, userID int64) int64
	CreatePlaybackSession(ctx context.Context, row map[string]interface{}) error
	ReservePlaybackSession(ctx context.Context, userID int64, deviceID string, maxStreams int, row map[string]interface{}, now time.Time) (int64, string, error)
	UpdatePlaybackSession(ctx context.Context, userID int64, sessionTok string, updates map[string]interface{}) (int64, error)
	GetUserActivePlanLimits(ctx context.Context, userID int64) DevicePlanLimits
	IsUserDeviceRevoked(ctx context.Context, userID int64, deviceID string) bool
	GetPlaybackSessionMeta(ctx context.Context, sessionTok string) (userID int64, deviceID string, isActive bool, episodeID int64, durationSeconds int64)
	PlaybackMediaAllowed(ctx context.Context, sessionID string, userID int64) (bool, error)
	PlaybackEntitlementDenial(ctx context.Context, sessionID string, userID int64) (string, error)
	GetWatchHistoryResumePosition(ctx context.Context, userID, contentID, episodeID int64) int64
	UpsertWatchHistory(ctx context.Context, uid, pid, contentID, episodeID, posSecs, durSecs int64, pct float64, completed bool, now time.Time) error
	DeleteWatchHistory(ctx context.Context, userID, contentID int64) error
	ListContinueWatching(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	ListWatchlist(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	AddToWatchlist(ctx context.Context, userID, profileID, contentID int64, now time.Time) error
	RemoveFromWatchlist(ctx context.Context, userID, contentID int64) error
	DirectIncrementViewCount(ctx context.Context, contentID int64) error
}

type RazorpaySubscriptionCharge struct {
	SubscriptionID string
	PaymentID      string
	OrderID        string
	AmountPaise    int64
	Currency       string
	Method         string
	PaidAt         time.Time
	PeriodEnd      time.Time
	Initial        bool
	Failed         bool
}

type RazorpayChargeResult struct {
	Recorded bool
	UserID   int64
	PlanID   int64
}

type RazorpaySubscriptionTarget struct {
	ID             int64
	SubscriptionID string
}

type TVODPurchaseFilter struct {
	Search, Title                 string
	ProductionHouse, ProducerName string
	From, Before                  time.Time
}

type TVODPurchaseExportRow struct {
	ID, ContentID, UserID                               int64
	ContentTitle, UserName, UserEmail, Currency, Status string
	ProductionHouse, ProducerName                       string
	PurchasedAt, ExpiresAt                              *time.Time
	AmountPaid                                          *float64
}

// CommerceAdminRepository handles plans, subscriptions, payment orders, payments, TVOD, coupons, and Razorpay sync.
type CommerceAdminRepository interface {
	HasActiveSubscription(ctx context.Context, userID int64) (bool, map[string]interface{})
	LookupActiveSubscription(ctx context.Context, userID int64) (map[string]interface{}, error)
	UserExists(ctx context.Context, userID int64) bool
	IsProducerOnlyUser(ctx context.Context, userID int64) bool
	ListActivePlans(ctx context.Context) ([]map[string]interface{}, error)
	ListSubscriptionsForUser(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	ListPaymentsForUser(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	ListTVODProducts(ctx context.Context) ([]map[string]interface{}, error)
	ListActiveUserTVODPurchases(ctx context.Context, userID int64) ([]map[string]interface{}, error)
	GetActiveTVODRental(ctx context.Context, userID, contentID int64) (bool, *time.Time, error)
	GetContentByID(ctx context.Context, contentID int64) (map[string]interface{}, error)
	GetTVODOffer(ctx context.Context, contentID int64) (map[string]interface{}, error)
	GetEpisodeTVODOffer(ctx context.Context, contentID, episodeID int64) (map[string]interface{}, error)
	GetActiveEpisodeTVODRental(ctx context.Context, userID, contentID, episodeID int64) (bool, *time.Time, error)
	CreateContentPurchase(ctx context.Context, row map[string]interface{}) (int64, error)
	GetPlanByID(ctx context.Context, planID int64) (map[string]interface{}, error)
	HasUserUsedSingleUsePlan(ctx context.Context, userID, planID int64) bool
	GetActiveCouponByCode(ctx context.Context, code string) (map[string]interface{}, error)
	CountUserCouponRedemptions(ctx context.Context, userID int64, code string) int64
	CreatePaymentOrder(ctx context.Context, row map[string]interface{}) (int64, error)
	FindPaymentOrderByIdentifiers(ctx context.Context, ids []string) (map[string]interface{}, error)
	GetPaymentOrderByID(ctx context.Context, dbOrderID int64) (map[string]interface{}, error)
	FulfillPaymentOrder(ctx context.Context, dbOrderID, userID int64, providerPaymentID, signature string, body map[string]interface{}) (map[string]interface{}, error)

	AdminListPlans(ctx context.Context) ([]map[string]interface{}, error)
	AdminCreatePlan(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	AdminTogglePlanStatus(ctx context.Context, id int64) (bool, error)
	AdminUpdatePlan(ctx context.Context, id int64, body map[string]interface{}) error
	AdminDeletePlan(ctx context.Context, id int64) error

	AdminGetPaymentAnalytics(ctx context.Context) (totalRevenue float64, activeSubs, txCount int64)
	AdminListPayments(ctx context.Context, search, billingType string) ([]map[string]interface{}, error)
	AdminListTVODPurchases(ctx context.Context, filter TVODPurchaseFilter, offset, limit int) ([]map[string]interface{}, int64, error)
	VisitAdminTVODPurchases(ctx context.Context, filter TVODPurchaseFilter, visit func(TVODPurchaseExportRow) error) error
	AdminGetPaymentByID(ctx context.Context, id int64) (map[string]interface{}, error)
	AdminMarkPaymentRefunded(ctx context.Context, id int64, paymentOrderID int64, reason string, now time.Time) error

	AdminListCoupons(ctx context.Context) ([]map[string]interface{}, error)
	AdminCreateCoupon(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	AdminUpdateCoupon(ctx context.Context, id int64, body map[string]interface{}) error
	AdminDeleteCoupon(ctx context.Context, id int64) error

	EnsureWebhookEventsTable()
	ClaimWebhookEvent(ctx context.Context, provider, eventID, eventType string) (claimed bool, err error)
	UpdateWebhookStatus(provider, eventID, status, errMsg string)
	UpsertRazorpayPayment(ctx context.Context, payment, order map[string]interface{}, status string, now time.Time) (isNewCaptured bool, userID, planID int64, amount float64, currency, providerPaymentID string, err error)
	GetUserAndPlanForEmail(ctx context.Context, userID, planID int64) (email, fullName, planName string)
	ApplyRazorpaySubscriptionCharge(ctx context.Context, charge RazorpaySubscriptionCharge) (RazorpayChargeResult, error)
	ListRazorpaySubscriptionTargets(ctx context.Context, afterID int64, subscriptionID string, limit int) ([]RazorpaySubscriptionTarget, error)
	UpsertRazorpaySubscription(ctx context.Context, subEnt map[string]interface{}, status string, now time.Time) error
	RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string)
}

// AdsAdminRepository handles ad campaigns, providers, events, and performance metrics.
type AdsAdminRepository interface {
	ListActiveCampaigns(ctx context.Context) ([]map[string]interface{}, error)
	GetContentTargetingMeta(ctx context.Context, contentID int64) (langCode, contentType, monetization string)
	GetContentVASTTag(ctx context.Context, contentID int64) (string, error)
	ListCampaigns(ctx context.Context) ([]map[string]interface{}, error)
	ListProviders(ctx context.Context) ([]map[string]interface{}, error)
	CreateProvider(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	UpdateProvider(ctx context.Context, id int64, body map[string]interface{}) error
	GetAdPerformance(ctx context.Context) (totalEvents, impressions, clicks, revenuePaise int64)
	ListAdEvents(ctx context.Context) ([]map[string]interface{}, error)
	CreateAdEvent(ctx context.Context, body map[string]interface{}) error
	IncrementCampaignImpressions(ctx context.Context, campaignID int64) error
}

// ProducerAdminRepository manages producer onboarding, editing, password resets, and producer portal queries.
type ProducerAdminRepository interface {
	ListProducers(ctx context.Context) ([]map[string]interface{}, error)
	GetProducerByID(ctx context.Context, id int64) (map[string]interface{}, error)
	ListProducerContent(ctx context.Context, producerID int64) ([]map[string]interface{}, error)
	UpdateProducerStatus(ctx context.Context, id int64, status string, now time.Time) error
	UpdateProducerStatusWithReason(ctx context.Context, id int64, status, reason string, now time.Time) error
	ListContentSubmissions(ctx context.Context, status string) ([]map[string]interface{}, error)
	CountPendingSubmissions(ctx context.Context) (int64, error)
	ReviewContentSubmission(ctx context.Context, id int64, approve bool, reason string, now time.Time) error
	ResetProducerPassword(ctx context.Context, id int64, passwordHash string) (email string, err error)
	OnboardProducer(ctx context.Context, email, studioName, producerName, phone, passwordHash string, profile map[string]interface{}, now time.Time) (producerID, userID int64, err error)
	UpdateProducerProfile(ctx context.Context, id int64, hasProfile bool, userID int64, updates, userUpdates map[string]interface{}, now time.Time) (map[string]interface{}, error)
	CheckProducerUpdateTarget(ctx context.Context, id int64, newEmail string) (hasProfile bool, userID int64, conflict bool, err error)
	EmailExists(ctx context.Context, email string) bool
	GetProducerByRequestUser(ctx context.Context, userID int64) (map[string]interface{}, int64, error)
	ListProducerAnalyticsContent(ctx context.Context, producerID int64) ([]ProducerPerfItem, error)
	GetProducerMonthlyViews(ctx context.Context, producerID int64, start, end time.Time) int64
	GetProducerDailySeriesPoint(ctx context.Context, contentID int64, start, end time.Time) (views, uniq, ads int64, watchHours float64)
	GetProducerContentPerformance(ctx context.Context, contentID int64) (totalViews, uniqueViews, adImpressions, adsRun int64, watchHours float64)
	IsContentOwnedByProducer(ctx context.Context, producerID, contentID int64) bool
	CreateCollectSubmission(ctx context.Context, row map[string]interface{}) (int64, error)
	GetCollectSubmissionByToken(ctx context.Context, token string) (map[string]interface{}, error)
	UpdateCollectSubmissionKYC(ctx context.Context, token string, updates map[string]interface{}) error
	RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string)
}

// AnalyticsAdminRepository runs admin dashboard KPIs, trends, device breakdowns, and analytics event inserts.
type AnalyticsAdminRepository interface {
	CountTable(ctx context.Context, table string) int64
	CountActiveSubscriptions(ctx context.Context) int64
	SumMonthlyPaidRevenue(ctx context.Context, paidStatuses []string) float64
	CountActiveUsersSince(ctx context.Context, interval string) int64
	SumContentViewCounts(ctx context.Context) int64
	SumMonthlyContentViewCounts(ctx context.Context, start, end time.Time) int64
	GetDailyTrends(ctx context.Context, paidStatuses []string, start, end time.Time) (map[string]TrendPoint, error)
	GetDeviceBreakdown(ctx context.Context) []DeviceBreakdownItem
	GetDashboardTopContent(ctx context.Context) []TopContentItem
	GetAnalyticsTopContent(ctx context.Context) []TopContentItem
	GetPaymentWindowStats(ctx context.Context, paidStatuses []string) (totalPayments, successPayments, failedPayments int64, totalCollected float64)
	CountSubscriptionsByStatus(ctx context.Context, status string) int64
	CountReturningUsers30d(ctx context.Context) int64
	CountPendingContentApprovals(ctx context.Context) int64
	CountConcurrentStreams(ctx context.Context) int64
	CountUniqueViews24h(ctx context.Context) int64
	SumWatchHours24h(ctx context.Context) float64
	AvgWatchCompletion(ctx context.Context) float64
	GetWeeklyWatchDay(ctx context.Context, dayStart, dayEnd time.Time) (hours float64, streams int64)
	ListLiveStreams(ctx context.Context, limit int) ([]map[string]interface{}, error)
	ListGeoRows(ctx context.Context, withUserFallback bool) []GeoStatItem
	GetDatabaseSizeBytes(ctx context.Context) int64
	CheckDBHealth(ctx context.Context) bool
	SumTVODMonthlyRevenue(ctx context.Context) float64
	SumAdsMonthlyRevenue(ctx context.Context) float64
	CountDistinctPayingUsers(ctx context.Context, paidStatuses []string) int64
	ListClientPlatformViews(ctx context.Context) ([]map[string]interface{}, error)
	ReadDashboardLive(ctx context.Context) (DashboardLiveMetrics, error)
	InsertAnalyticsEvent(ctx context.Context, contentID int64, title, eventType string, now time.Time) error
	GetInvestorDashboard(ctx context.Context) (map[string]interface{}, error)
	GetExtraAnalyticsStats(ctx context.Context) (refunded int64, refundAmount float64, pendingPayments int64, failureReasons []map[string]interface{}, avgSessionMinutes float64, byContentType []map[string]interface{})
}

// DashboardTopView contains only the fields read by the live view-count query.
type DashboardTopView struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	ContentType string `json:"contentType"`
	TotalViews  int64  `json:"totalViews"`
	Rating      string `json:"rating,omitempty"`
}

type DashboardLiveMetrics struct {
	TotalViews        int64              `json:"totalViews"`
	UniqueViews24h    int64              `json:"uniqueViews24h"`
	ConcurrentStreams int64              `json:"concurrentStreams"`
	MonthlyRevenue    float64            `json:"monthlyRevenue"`
	PaymentCount      int64              `json:"paymentCount"`
	Successful        int64              `json:"successful"`
	Failed            int64              `json:"failed"`
	AutopayRenewals   int64              `json:"autopayRenewals"`
	LastPaymentChange *time.Time         `json:"lastPaymentChange"`
	TopViews          []DashboardTopView `json:"topViews" gorm:"-"`
}

// SettingsAdminRepository manages system_settings reads, writes, and audit logs.
type SettingsAdminRepository interface {
	ListPublicSettingsRaw(ctx context.Context) ([]map[string]interface{}, error)
	GetCurrentSettings(ctx context.Context) map[string]interface{}
	GetSettingValue(ctx context.Context, key string) (string, error)
	UpsertSettings(ctx context.Context, payload map[string]interface{}) (int, error)
	DeleteSettingByKey(ctx context.Context, key string) error
	ListSettingsAuditHistory(ctx context.Context) ([]map[string]interface{}, error)
	GetSettingsAuditRecord(ctx context.Context, id int64) (beforeSnap, afterSnap string, err error)
	LogSettingsAudit(ctx context.Context, action, details, before, after string)
}

// AdminOpsRepository manages admin users, devices, marketing, notifications, backups, security RBAC, ops chat, and platform overview.
type AdminOpsRepository interface {
	ListAdminUsers(ctx context.Context, search string) ([]map[string]interface{}, error)
	UpdateAdminUserStatus(ctx context.Context, id int64, status string, now time.Time) error
	RevokeAdminUserDevices(ctx context.Context, userID int64) error
	ResetAdminUserPassword(ctx context.Context, userID int64, passwordHash string, now time.Time) (string, error)
	ListAdminDevices(ctx context.Context, userID string) ([]map[string]interface{}, error)
	RevokeDeviceByID(ctx context.Context, id int64) error
	ListMarketingAgents(ctx context.Context) ([]map[string]interface{}, error)
	ListMarketingAgentMembers(ctx context.Context, agentID int64) ([]map[string]interface{}, error)
	CreateMarketingAgent(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	ToggleMarketingAgentStatus(ctx context.Context, id int64) (string, error)

	EnsureNotificationTables()
	ListUserNotifications(ctx context.Context, userID int64) ([]map[string]interface{}, int64, error)
	MarkUserNotificationRead(ctx context.Context, userID, notifID int64) error
	MarkAllUserNotificationsRead(ctx context.Context, userID int64) error
	ClearUserNotifications(ctx context.Context, userID int64) error
	ListNotificationTemplates(ctx context.Context) ([]map[string]interface{}, error)
	CreateNotificationTemplate(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	UpdateNotificationTemplate(ctx context.Context, id int64, body map[string]interface{}) error
	DeleteNotificationTemplate(ctx context.Context, id int64) error
	ListNotificationHistory(ctx context.Context) ([]map[string]interface{}, error)
	GetUserDeviceFCMTokens(ctx context.Context, userID int64) ([]string, error)
	ListExpiringSubscriptions(ctx context.Context) ([]map[string]interface{}, error)
	RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string)

	ListActivityLogs(ctx context.Context, limit int, action, module, q string) ([]map[string]interface{}, error)
	ListServiceLogs(ctx context.Context, limit int, level, service, q string) ([]map[string]interface{}, error)
	EnsureAppErrorLogsTable()
	InsertAppErrorLog(ctx context.Context, row map[string]interface{}) error
	ListAppErrorLogs(ctx context.Context, limit int, app, level, q string, summary bool, id int64) ([]map[string]interface{}, error)
	ListOutboxEvents(ctx context.Context, status string, limit int) ([]map[string]interface{}, error)
	RetryFailedOutboxEvents(ctx context.Context) (int64, error)
	ListDRMRules(ctx context.Context) ([]map[string]interface{}, error)
	CreateDRMRule(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	UpdateDRMRule(ctx context.Context, id int64, body map[string]interface{}) error
	DeleteDRMRule(ctx context.Context, id int64) error
	EnsureBackupTable()
	ListBackups(ctx context.Context) ([]map[string]interface{}, error)
	ListMigrations(ctx context.Context) ([]map[string]interface{}, error)
	GetBackupLocation(ctx context.Context, filename string) (storage, path string)
	DeleteBackupRecord(ctx context.Context, filename string)

	EnsureSecurityTables()
	ListSecurityRoles(ctx context.Context) ([]map[string]interface{}, error)
	CreateSecurityRole(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error)
	UpdateSecurityRole(ctx context.Context, id int64, body map[string]interface{}) error
	DeleteSecurityRole(ctx context.Context, id int64) error
	LogSecurityAudit(action, details string)
	GetSecurityMatrixJSON(ctx context.Context) string
	SaveSecurityMatrixJSON(dataJSON string)
	GetSecuritySettingsJSON(ctx context.Context) string
	SaveSecuritySettingsJSON(dataJSON string)
	ListSecurityAuditLogs(ctx context.Context) ([]map[string]interface{}, error)

	EnsureOpsChatTable()
	ListOpsChatMessages(ctx context.Context, room string) ([]map[string]interface{}, error)
	CreateOpsChatMessage(ctx context.Context, room, sender, msg string) (map[string]interface{}, error)

	GetPlatformStats(ctx context.Context) (dbOK bool, dbLatencyMs, openConns, inUse, adminCount, backupsCount, migrationsCount, outboxPending, outboxFailed, errors1h, errors24h int64, maintOn bool)
	ListPlatformAdmins(ctx context.Context) ([]map[string]interface{}, error)
	CreatePlatformAdmin(ctx context.Context, email, passwordHash, fullName, phone, role string, now time.Time) (int64, error)
	AssignPlatformAdminRole(ctx context.Context, id int64, role string) error
	UpdatePlatformAdminStatus(ctx context.Context, id int64, status string) error
	UpdatePlatformAdminPassword(ctx context.Context, id int64, passwordHash string) error
	SetMaintenanceMode(ctx context.Context, enabled bool) error
}
