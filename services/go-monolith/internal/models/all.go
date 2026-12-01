package models

import "time"

// ============================================================
// Content Entities
// ============================================================

type Content struct {
	ID                   int64     `json:"id" db:"id"`
	Title                string    `json:"title" db:"title"`
	Slug                 string    `json:"slug" db:"slug"`
	Description          *string   `json:"description" db:"description"`
	ShortDescription     *string   `json:"short_description" db:"short_description"`
	ContentType          *string   `json:"content_type" db:"content_type"`
	Type                 *string   `json:"type" db:"type"`
	Status               string    `json:"status" db:"status"`
	AccessType           *string   `json:"access_type" db:"access_type"`
	Monetization         *string   `json:"monetization" db:"monetization"`
	RentPrice            *float64  `json:"rent_price" db:"rent_price"`
	ValidityHours        *int      `json:"validity_hours" db:"validity_hours"`
	ReleaseYear          *int      `json:"release_year" db:"release_year"`
	ReleaseDate          *string   `json:"release_date" db:"release_date"`
	AgeRating            *string   `json:"age_rating" db:"age_rating"`
	PosterURL            *string   `json:"poster_url" db:"poster_url"`
	Poster2URL           *string   `json:"poster_2_url" db:"poster_2_url"`
	BackdropURL          *string   `json:"backdrop_url" db:"backdrop_url"`
	LandscapeImageURL    *string   `json:"landscape_image_url" db:"landscape_image_url"`
	LogoImageURL         *string   `json:"logo_image_url" db:"logo_image_url"`
	BannerImageURL       *string   `json:"banner_image_url" db:"banner_image_url"`
	TrailerURL           *string   `json:"trailer_url" db:"trailer_url"`
	StreamURL            *string   `json:"stream_url" db:"stream_url"`
	HLSURL               *string   `json:"hls_url" db:"hls_url"`
	VideoURL             *string   `json:"video_url" db:"video_url"`
	MasterPlaylistURL    *string   `json:"master_playlist_url" db:"master_playlist_url"`
	VideoAssetID         *string   `json:"video_asset_id" db:"video_asset_id"`
	BunnyVideoGUID       *string   `json:"bunny_video_guid" db:"bunny_video_guid"`
	SubtitlesJSON        *string   `json:"subtitles_json" db:"subtitles_json"`
	AudioTracksJSON      *string   `json:"audio_tracks_json" db:"audio_tracks_json"`
	CastJSON             *string   `json:"cast_json" db:"cast_json"`
	ContentWarnings      *string   `json:"content_warnings" db:"content_warnings"`
	QualityBadges        *string   `json:"quality_badges" db:"quality_badges"`
	SkipIntroStart       *int      `json:"skip_intro_start" db:"skip_intro_start"`
	SkipIntroEnd         *int      `json:"skip_intro_end" db:"skip_intro_end"`
	SkipOutroStart       *int      `json:"skip_outro_start" db:"skip_outro_start"`
	ScheduledPublishAt   *time.Time `json:"scheduled_publish_at" db:"scheduled_publish_at"`
	ExpiresAt            *time.Time `json:"expires_at" db:"expires_at"`
	DurationSeconds      *int      `json:"duration_seconds" db:"duration_seconds"`
	OriginalLanguageCode *string   `json:"original_language_code" db:"original_language_code"`
	IsPremium            *bool     `json:"is_premium" db:"is_premium"`
	IsFeatured           *bool     `json:"is_featured" db:"is_featured"`
	IsTrending           *bool     `json:"is_trending" db:"is_trending"`
	IsOriginal           *bool     `json:"is_original" db:"is_original"`
	ViewCount            *int64    `json:"view_count" db:"view_count"`
	ProducerID           *int64    `json:"producer_id" db:"producer_id"`
	ContentTypeID        *int64    `json:"content_type_id" db:"content_type_id"`
	ProductionName       *string   `json:"production_name" db:"production_name"`
	ProducerContactPhone *string   `json:"producer_contact_phone" db:"producer_contact_phone"`
	ProducerEmail        *string   `json:"producer_email" db:"producer_email"`
	GoogleDriveLink      *string   `json:"google_drive_link" db:"google_drive_link"`
	OneLineBrief         *string   `json:"one_line_brief" db:"one_line_brief"`
	SubmissionSource     *string   `json:"submission_source" db:"submission_source"`
	AgreementURL         *string   `json:"agreement_url" db:"agreement_url"`
	AgreementStatus      *string   `json:"agreement_status" db:"agreement_status"`
	DRMRuleID            *int64    `json:"drm_rule_id" db:"drm_rule_id"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`
	PublishedAt          *time.Time `json:"published_at" db:"published_at"`
}

func (Content) TableName() string { return "contents" }

// ============================================================
// Banner Entities
// ============================================================

type Banner struct {
	ID          int64     `json:"id" db:"id"`
	ImageURL    string    `json:"image_url" db:"image_url"`
	MobileURL   string    `json:"mobile_image_url" db:"mobile_image_url"`
	Title       string    `json:"title" db:"title"`
	Subtitle    *string   `json:"subtitle" db:"subtitle"`
	TargetURL   *string   `json:"target_url" db:"target_url"`
	Placement   *string   `json:"placement" db:"placement"`
	DisplayOrder int      `json:"display_order" db:"display_order"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (Banner) TableName() string { return "banners" }

// ============================================================
// Movie Entities
// ============================================================

type Movie struct {
	ID                   int64     `json:"id" db:"id"`
	Title                string    `json:"title" db:"title"`
	Slug                 string    `json:"slug" db:"slug"`
	ContentType          string    `json:"content_type" db:"content_type"`
	Type                 string    `json:"type" db:"type"`
	Status               string    `json:"status" db:"status"`
	PosterURL            string    `json:"poster_url" db:"poster_url"`
	LandscapeImageURL    string    `json:"landscape_image_url" db:"landscape_image_url"`
	BannerImageURL       string    `json:"banner_image_url" db:"banner_image_url"`
	TrailerURL           string    `json:"trailer_url" db:"trailer_url"`
	Description          string    `json:"description" db:"description"`
	AgeRating            string    `json:"age_rating" db:"age_rating"`
	DurationSeconds      int       `json:"duration_seconds" db:"duration_seconds"`
	ReleaseYear          int       `json:"release_year" db:"release_year"`
	IsPremium            bool      `json:"is_premium" db:"is_premium"`
	IsFeatured           bool      `json:"is_featured" db:"is_featured"`
	IsTrending           bool      `json:"is_trending" db:"is_trending"`
	IsOriginal           bool      `json:"is_original" db:"is_original"`
	ViewCount            int64     `json:"view_count" db:"view_count"`
	RentPrice            int       `json:"rent_price" db:"rent_price"`
	ValidityHours        int       `json:"validity_hours" db:"validity_hours"`
	Language             string    `json:"language" db:"language"`
	Genres               string    `json:"genres" db:"genres"`
	ProductionHouse      string    `json:"production_house" db:"production_house"`
	ContentCategories    string    `json:"content_categories" db:"content_categories"`
	ContentGenres        string    `json:"content_genres" db:"content_genres"`
	ProducerEmail        string    `json:"producer_email" db:"producer_email"`
	ProducerContactPhone string    `json:"producer_contact_phone" db:"producer_contact_phone"`
	AgreementUrl         string    `json:"agreement_url" db:"agreement_url"`
	AgreementStatus      string    `json:"agreement_status" db:"agreement_status"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`
}

func (Movie) TableName() string { return "movies" }

// ============================================================
// MovieResponse (API response)
// ============================================================

type MovieResponse struct {
	ID                   int64     `json:"id"`
	Title                string    `json:"title"`
	Slug                 string    `json:"slug"`
	ContentType          string    `json:"content_type"`
	Type                 string    `json:"type"`
	Status               string    `json:"status"`
	PosterURL            string    `json:"poster_url"`
	LandscapeImageURL    string    `json:"landscape_image_url"`
	BannerImageURL       string    `json:"banner_image_url"`
	TrailerURL           string    `json:"trailer_url"`
	Description          string    `json:"description"`
	AgeRating            string    `json:"age_rating"`
	DurationSeconds      int       `json:"duration_seconds"`
	ReleaseYear          int       `json:"release_year"`
	IsPremium            bool      `json:"is_premium"`
	IsFeatured           bool      `json:"is_featured"`
	IsTrending           bool      `json:"is_trending"`
	IsOriginal           bool      `json:"is_original"`
	ViewCount            int64     `json:"view_count"`
	RentPrice            int       `json:"rent_price"`
	ValidityHours        int       `json:"validity_hours"`
	Language             string    `json:"language"`
	Genres               string    `json:"genres"`
	ProductionHouse      string    `json:"production_house"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// ============================================================
// Series Entities
// ============================================================

type Series struct {
	ID             int64     `json:"id" db:"id"`
	Title          string    `json:"title" db:"title"`
	Slug           string    `json:"slug" db:"slug"`
	ContentType    string    `json:"content_type" db:"content_type"`
	Status         string    `json:"status" db:"status"`
	PosterURL      string    `json:"poster_url" db:"poster_url"`
	LandscapeImage string    `json:"landscape_image_url" db:"landscape_image_url"`
	BannerImageURL string    `json:"banner_image_url" db:"banner_image_url"`
	Description    string    `json:"description" db:"description"`
	AgeRating      string    `json:"age_rating" db:"age_rating"`
	IsPremium      bool      `json:"is_premium" db:"is_premium"`
	IsFeatured     bool      `json:"is_featured" db:"is_featured"`
	IsTrending     bool      `json:"is_trending" db:"is_trending"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

func (Series) TableName() string { return "series" }

// ============================================================
// Season Entities
// ============================================================

type Season struct {
	ID        int64     `json:"id" db:"id"`
	SeriesID  int64     `json:"series_id" db:"series_id"`
	SeasonNo  int       `json:"season_no" db:"season_no"`
	Title     string    `json:"title" db:"title"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Season) TableName() string { return "seasons" }

// ============================================================
// Episode Entities
// ============================================================

type Episode struct {
	ID          int64     `json:"id" db:"id"`
	SeriesID    int64     `json:"series_id" db:"series_id"`
	SeasonID    int64     `json:"season_id" db:"season_id"`
	EpisodeNo   int       `json:"episode_no" db:"episode_no"`
	Title       string    `json:"title" db:"title"`
	Slug        string    `json:"slug" db:"slug"`
	PosterURL   string    `json:"poster_url" db:"poster_url"`
	Duration    int       `json:"duration_seconds" db:"duration_seconds"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (Episode) TableName() string { return "episodes" }

// ============================================================
// Category Entities
// ============================================================

type Category struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Image     *string   `json:"image" db:"image"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Category) TableName() string { return "categories" }

type CategoryResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Image *string `json:"image"`
}

// ============================================================
// Genre Entities
// ============================================================

type Genre struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Genre) TableName() string { return "genres" }

type GenreResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ============================================================
// Language Entities
// ============================================================

type Language struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Code      *string   `json:"code" db:"code"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Language) TableName() string { return "languages" }

// ============================================================
// ContentType Entities
// ============================================================

type ContentType struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (ContentType) TableName() string { return "content_types" }

// ============================================================
// User Entities
// ============================================================

type User struct {
	ID           int64     `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

func (User) TableName() string { return "users" }

// ============================================================
// Plan Entities
// ============================================================

type Plan struct {
	ID                   int64     `json:"id" db:"id"`
	Name                 string    `json:"name" db:"name"`
	Description          *string   `json:"description" db:"description"`
	PriceInPaise         int       `json:"price_in_paise" db:"price_in_paise"`
	Currency             string    `json:"currency" db:"currency"`
	BillingCycle         string    `json:"billing_cycle" db:"billing_cycle"`
	MaxScreens           int       `json:"max_screens" db:"max_screens"`
	MaxResolution        string    `json:"max_resolution" db:"max_resolution"`
	OfflineDownloads     bool      `json:"offline_downloads" db:"offline_downloads"`
	AutoplayEnabled      bool      `json:"autoplay_enabled" db:"autoplay_enabled"`
	IsAutoplayEligible   bool      `json:"is_autoplay_eligible" db:"is_autoplay_eligible"`
	RazorpayPlanID       *string   `json:"razorpay_plan_id" db:"razorpay_plan_id"`
	IsActive             bool      `json:"is_active" db:"is_active"`
	SortOrder            int       `json:"sort_order" db:"sort_order"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

func (Plan) TableName() string { return "plans" }

// ============================================================
// Subscription Entities
// ============================================================

type Subscription struct {
	ID             int64     `json:"id" db:"id"`
	UserID         int64     `json:"user_id" db:"user_id"`
	PlanID         int64     `json:"plan_id" db:"plan_id"`
	Status         string    `json:"status" db:"status"`
	RazorpaySubID  *string   `json:"razorpay_sub_id" db:"razorpay_sub_id"`
	CurrentStartAt *time.Time `json:"current_start_at" db:"current_start_at"`
	CurrentEndAt   *time.Time `json:"current_end_at" db:"current_end_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

func (Subscription) TableName() string { return "subscriptions" }

// ============================================================
// Coupon Entities
// ============================================================

type Coupon struct {
	ID             int64     `json:"id" db:"id"`
	Code           string    `json:"code" db:"code"`
	DiscountType   string    `json:"discount_type" db:"discount_type"`
	DiscountValue  int       `json:"discount_value" db:"discount_value"`
	MinOrderValue  *int      `json:"min_order_value" db:"min_order_value"`
	MaxDiscount    *int      `json:"max_discount" db:"max_discount"`
	UsageLimit     *int      `json:"usage_limit" db:"usage_limit"`
	UsageCount     int       `json:"usage_count" db:"usage_count"`
	ExpiresAt      *time.Time `json:"expires_at" db:"expires_at"`
	IsActive       bool      `json:"is_active" db:"is_active"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

func (Coupon) TableName() string { return "coupons" }

// ============================================================
// TVOD Product Entities
// ============================================================

type TVODProduct struct {
	ID              int64     `json:"id" db:"id"`
	ContentID       int64     `json:"content_id" db:"content_id"`
	PriceInPaise    int       `json:"price_in_paise" db:"price_in_paise"`
	Currency        string    `json:"currency" db:"currency"`
	RentPeriodHours int       `json:"rent_period_hours" db:"rent_period_hours"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

func (TVODProduct) TableName() string { return "tvod_products" }

// ============================================================
// Producer Profile Entities
// ============================================================

type ProducerProfile struct {
	ID                int64     `json:"id" db:"id"`
	UserID            int64     `json:"user_id" db:"user_id"`
	Email             string    `json:"email" db:"email"`
	Phone             string    `json:"phone" db:"phone"`
	ProductionName    string    `json:"production_name" db:"production_name"`
	AgreementURL      *string   `json:"agreement_url" db:"agreement_url"`
	AgreementStatus   string    `json:"agreement_status" db:"agreement_status"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

func (ProducerProfile) TableName() string { return "producer_profiles" }

// ============================================================
// Content Category Mapping
// ============================================================

type ContentCategory struct {
	ID          int64     `json:"id" db:"id"`
	ContentID   int64     `json:"content_id" db:"content_id"`
	CategoryID  int64     `json:"category_id" db:"category_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (ContentCategory) TableName() string { return "content_categories" }

// ============================================================
// Content Genre Mapping
// ============================================================

type ContentGenre struct {
	ID        int64     `json:"id" db:"id"`
	ContentID int64     `json:"content_id" db:"content_id"`
	GenreID   int64     `json:"genre_id" db:"genre_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (ContentGenre) TableName() string { return "content_genres" }

// ============================================================
// Section Entities
// ============================================================

type Section struct {
	ID        int64     `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Subtitle  *string   `json:"subtitle" db:"subtitle"`
	Layout    *string   `json:"layout" db:"layout"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Section) TableName() string { return "sections" }

// ============================================================
// System Setting Entities
// ============================================================

type SystemSetting struct {
	Key   string `json:"key" db:"key"`
	Value string `json:"value" db:"value"`
}

func (SystemSetting) TableName() string { return "system_settings" }

// ============================================================
// Role Entities
// ============================================================

type Role struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Role) TableName() string { return "roles" }

// ============================================================
// Live Channel Entities
// ============================================================

type LiveChannel struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Slug        string    `json:"slug" db:"slug"`
	StreamURL   string    `json:"stream_url" db:"stream_url"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (LiveChannel) TableName() string { return "live_channels" }

// ============================================================
// Ad Campaign Entities
// ============================================================

type AdCampaign struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description" db:"description"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	StartDate   *time.Time `json:"start_date" db:"start_date"`
	EndDate     *time.Time `json:"end_date" db:"end_date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (AdCampaign) TableName() string { return "ad_campaigns" }

// ============================================================
// User Interaction Entities
// ============================================================

type UserInteraction struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ContentID int64     `json:"content_id" db:"content_id"`
	Type      string    `json:"type" db:"type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (UserInteraction) TableName() string { return "user_interactions" }

// ============================================================
// Watch History Entities
// ============================================================

type WatchHistory struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ContentID int64     `json:"content_id" db:"content_id"`
	Position  int       `json:"position" db:"position"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

func (WatchHistory) TableName() string { return "watch_history" }

// ============================================================
// Watchlist Entities
// ============================================================

type Watchlist struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ContentID int64     `json:"content_id" db:"content_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Watchlist) TableName() string { return "watchlist" }

// ============================================================
// Device Entities
// ============================================================

type Device struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	DeviceType string    `json:"device_type" db:"device_type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Device) TableName() string { return "devices" }

// ============================================================
// Payment Entities
// ============================================================

type Payment struct {
	ID             int64     `json:"id" db:"id"`
	UserID         int64     `json:"user_id" db:"user_id"`
	OrderID        string    `json:"order_id" db:"order_id"`
	Amount         int       `json:"amount" db:"amount"`
	Currency       string    `json:"currency" db:"currency"`
	Status         string    `json:"status" db:"status"`
	RazorpayID     *string   `json:"razorpay_id" db:"razorpay_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

func (Payment) TableName() string { return "payments" }

// ============================================================
// Payment Order Entities
// ============================================================

type PaymentOrder struct {
	ID             int64     `json:"id" db:"id"`
	UserID         int64     `json:"user_id" db:"user_id"`
	OrderID        string    `json:"order_id" db:"order_id"`
	Amount         int       `json:"amount" db:"amount"`
	Currency       string    `json:"currency" db:"currency"`
	Receipt        string    `json:"receipt" db:"receipt"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

func (PaymentOrder) TableName() string { return "payment_orders" }

// ============================================================
// Profile Entities
// ============================================================

type Profile struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Name      string    `json:"name" db:"name"`
	AvatarURL *string   `json:"avatar_url" db:"avatar_url"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Profile) TableName() string { return "profiles" }

// ============================================================
// Notification Entities
// ============================================================

type Notification struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Title     string    `json:"title" db:"title"`
	Body      string    `json:"body" db:"body"`
	IsRead    bool      `json:"is_read" db:"is_read"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (Notification) TableName() string { return "notifications" }

// ============================================================
// Refresh Token Entities
// ============================================================

type RefreshToken struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Token     string    `json:"token" db:"token"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (RefreshToken) TableName() string { return "refresh_tokens" }

// ============================================================
// Series Entities (complete)
// ============================================================

type SeriesFull struct {
	ID             int64     `json:"id" db:"id"`
	Title          string    `json:"title" db:"title"`
	Slug           string    `json:"slug" db:"slug"`
	ContentType    string    `json:"content_type" db:"content_type"`
	Status         string    `json:"status" db:"status"`
	PosterURL      string    `json:"poster_url" db:"poster_url"`
	LandscapeImage string    `json:"landscape_image_url" db:"landscape_image_url"`
	BannerImageURL string    `json:"banner_image_url" db:"banner_image_url"`
	Description    string    `json:"description" db:"description"`
	AgeRating      string    `json:"age_rating" db:"age_rating"`
	IsPremium      bool      `json:"is_premium" db:"is_premium"`
	IsFeatured     bool      `json:"is_featured" db:"is_featured"`
	IsTrending     bool      `json:"is_trending" db:"is_trending"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

func (SeriesFull) TableName() string { return "series" }

// ============================================================
// Season Entities (complete)
// ============================================================

type SeasonFull struct {
	ID        int64     `json:"id" db:"id"`
	SeriesID  int64     `json:"series_id" db:"series_id"`
	SeasonNo  int       `json:"season_no" db:"season_no"`
	Title     string    `json:"title" db:"title"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (SeasonFull) TableName() string { return "seasons" }

// ============================================================
// Episode Entities (complete)
// ============================================================

type EpisodeFull struct {
	ID          int64     `json:"id" db:"id"`
	SeriesID    int64     `json:"series_id" db:"series_id"`
	SeasonID    int64     `json:"season_id" db:"season_id"`
	EpisodeNo   int       `json:"episode_no" db:"episode_no"`
	Title       string    `json:"title" db:"title"`
	Slug        string    `json:"slug" db:"slug"`
	PosterURL   string    `json:"poster_url" db:"poster_url"`
	Duration    int       `json:"duration_seconds" db:"duration_seconds"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (EpisodeFull) TableName() string { return "episodes" }

// ============================================================
// Playback Session Entities
// ============================================================

type PlaybackSession struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ContentID int64     `json:"content_id" db:"content_id"`
	Position  int       `json:"position" db:"position"`
	Duration  int       `json:"duration" db:"duration"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

func (PlaybackSession) TableName() string { return "playback_sessions" }

// ============================================================
// Content Purchase Entities
// ============================================================

type ContentPurchase struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ContentID int64     `json:"content_id" db:"content_id"`
	Amount    int       `json:"amount" db:"amount"`
	Currency  string    `json:"currency" db:"currency"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (ContentPurchase) TableName() string { return "content_purchases" }

// ============================================================
// Advertising Entities
// ============================================================

type AdCampaignFull struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description" db:"description"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	StartDate   *time.Time `json:"start_date" db:"start_date"`
	EndDate     *time.Time `json:"end_date" db:"end_date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (AdCampaignFull) TableName() string { return "ad_campaigns" }

type AdPlacement struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Code        string    `json:"code" db:"code"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (AdPlacement) TableName() string { return "ad_placements" }

// ============================================================
// Marketing Entities
// ============================================================

type MarketingAgent struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Phone     *string   `json:"phone" db:"phone"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (MarketingAgent) TableName() string { return "marketing_agents" }

// ============================================================
// Home Content Entities (Intro Video, Portal Banners)
// ============================================================

type IntroVideo struct {
	ID        int64     `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	VideoURL  string    `json:"video_url" db:"video_url"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

func (IntroVideo) TableName() string { return "intro_videos" }

type PortalBanner struct {
	ID          int64     `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	ImageURL    string    `json:"image_url" db:"image_url"`
	MobileURL   *string   `json:"mobile_image_url" db:"mobile_image_url"`
	Placement   *string   `json:"placement" db:"placement"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (PortalBanner) TableName() string { return "portal_banners" }

// ============================================================
// Legal Page Entities
// ============================================================

type LegalPage struct {
	ID        int64     `json:"id" db:"id"`
	Slug      string    `json:"slug" db:"slug"`
	Title     string    `json:"title" db:"title"`
	Content   string    `json:"content" db:"content"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

func (LegalPage) TableName() string { return "legal_pages" }

// ============================================================
// System Setting (alternative name)
// ============================================================

type SystemSettingFull struct {
	Key   string `json:"key" db:"key"`
	Value string `json:"value" db:"value"`
}

func (SystemSettingFull) TableName() string { return "system_settings" }
