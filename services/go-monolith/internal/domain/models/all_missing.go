package models

import "time"

// Series is the domain entity for TV/web series (parent of seasons/episodes).
// Existing series table has no created_at/updated_at columns.
type Series struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ContentID    *int64 `gorm:"column:content_id" json:"content_id"`
	TotalSeasons int    `gorm:"column:total_seasons;default:1" json:"total_seasons"`
	TotalEpisodes int   `gorm:"column:total_episodes;default:1" json:"total_episodes"`
	IsOngoing    bool   `gorm:"column:is_ongoing;default:false" json:"is_ongoing"`
}

func (Series) TableName() string { return "series" }

// Season is the domain entity for a season within a series.
type Season struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SeriesID    int64     `gorm:"column:series_id;not null;index" json:"series_id"`
	SeasonNo    int       `gorm:"column:season_no;default:1" json:"season_no"`
	Title       *string   `gorm:"column:title;type:varchar(500)" json:"title"`
	Description *string   `gorm:"column:description;type:text" json:"description"`
	TotalEpisodes int     `gorm:"column:total_episodes;default:0" json:"total_episodes"`
	ReleaseYear *int      `gorm:"column:release_year" json:"release_year"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Season) TableName() string { return "seasons" }

// Episode is the domain entity for a single episode within a season.
type Episode struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SeasonID     int64     `gorm:"column:season_id;not null;index" json:"season_id"`
	EpisodeNo    int       `gorm:"column:episode_no;default:1" json:"episode_no"`
	Title        *string   `gorm:"column:title;type:varchar(500)" json:"title"`
	Description  *string   `gorm:"column:description;type:text" json:"description"`
	VideoURL     *string   `gorm:"column:video_url;type:varchar(1000)" json:"video_url"`
	DurationSec  int       `gorm:"column:duration_seconds;default:0" json:"duration_seconds"`
	ReleaseYear  *int      `gorm:"column:release_year" json:"release_year"`
	IsPublished  bool      `gorm:"column:is_published;default:true" json:"is_published"`
	CreatedAt    time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Episode) TableName() string { return "episodes" }

// Device is the domain entity for user devices (FCM tokens, etc.).
// Matches existing DB schema: last_active_at, last_seen, device_name, etc.
type Device struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	DeviceID    string    `gorm:"column:device_id;type:varchar(255);not null;index" json:"device_id"`
	DeviceName  *string   `gorm:"column:device_name;type:varchar(255)" json:"device_name"`
	DeviceType  *string   `gorm:"column:device_type;type:varchar(50)" json:"device_type"`
	FcmToken    *string   `gorm:"column:fcm_token;type:varchar(1000)" json:"fcm_token"`
	IPAddress   *string   `gorm:"column:ip_address;type:varchar(100)" json:"ip_address"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	LastActiveAt *time.Time `gorm:"column:last_active_at" json:"last_active_at"`
	DeviceModel *string   `gorm:"column:device_model;type:text" json:"device_model"`
	Platform    *string   `gorm:"column:platform;type:text" json:"platform"`
	OsVersion   *string   `gorm:"column:os_version;type:text" json:"os_version"`
	AppVersion  *string   `gorm:"column:app_version;type:text" json:"app_version"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Device) TableName() string { return "devices" }

// Profile is the domain entity for user sub-profiles (kids, family, etc.).
type Profile struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	Name       string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	AvatarURL  *string   `gorm:"column:avatar_url;type:varchar(1000)" json:"avatar_url"`
	IsKids     bool      `gorm:"column:is_kids;default:false" json:"is_kids"`
	IsDefault  bool      `gorm:"column:is_default;default:false" json:"is_default"`
	CreatedAt  time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Profile) TableName() string { return "profiles" }

// RefreshToken is the domain entity for JWT refresh tokens.
type RefreshToken struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	Token     string    `gorm:"column:token;type:text;not null;uniqueIndex" json:"-"`
	ExpiresAt time.Time `gorm:"column:expires_at;not null" json:"expires_at"`
	IsRevoked bool      `gorm:"column:is_revoked;default:false" json:"is_revoked"`
	CreatedAt time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
}

func (RefreshToken) TableName() string { return "refresh_tokens" }

// Role is the domain entity for RBAC roles.
type Role struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"column:name;type:varchar(100);not null;uniqueIndex" json:"name"`
	Description *string   `gorm:"column:description;type:text" json:"description"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Role) TableName() string { return "roles" }

// Payment is the domain entity for payment transactions.
type Payment struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID         int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	PlanID         *int64    `gorm:"column:plan_id" json:"plan_id"`
	Amount         float64   `gorm:"column:amount;type:numeric(10,2);default:0" json:"amount"`
	Currency       string    `gorm:"column:currency;type:varchar(10);default:'INR'" json:"currency"`
	Status         string    `gorm:"column:status;type:varchar(50);default:'PENDING'" json:"status"`
	RazorpayOrderID *string  `gorm:"column:razorpay_order_id;type:varchar(255)" json:"razorpay_order_id"`
	RazorpayPaymentID *string `gorm:"column:razorpay_payment_id;type:varchar(255)" json:"razorpay_payment_id"`
	RazorpaySignature *string `gorm:"column:razorpay_signature;type:varchar(255)" json:"razorpay_signature"`
	CreatedAt      time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Payment) TableName() string { return "payments" }

// PaymentOrder is the domain entity for Razorpay order creation.
type PaymentOrder struct {
	ID              int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID          int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	Amount          float64   `gorm:"column:amount;type:numeric(10,2);default:0" json:"amount"`
	Currency        string    `gorm:"column:currency;type:varchar(10);default:'INR'" json:"currency"`
	RazorpayOrderID string    `gorm:"column:razorpay_order_id;type:varchar(255);not null;uniqueIndex" json:"razorpay_order_id"`
	Status          string    `gorm:"column:status;type:varchar(50);default:'CREATED'" json:"status"`
	CreatedAt       time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (PaymentOrder) TableName() string { return "payment_orders" }

// Coupon is the domain entity for discount coupons.
type Coupon struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Code           string    `gorm:"column:code;type:varchar(100);not null;uniqueIndex" json:"code"`
	DiscountType   string    `gorm:"column:discount_type;type:varchar(32);default:'PERCENT'" json:"discount_type"`
	DiscountValue  float64   `gorm:"column:discount_value;type:numeric(12,2);default:0" json:"discount_value"`
	DiscountPercent float64  `gorm:"column:discount_percent;type:numeric(5,2);default:0" json:"discount_percent"`
	DiscountAmount float64   `gorm:"column:discount_amount;type:numeric(10,2);default:0" json:"discount_amount"`
	MinimumAmount  float64   `gorm:"column:minimum_amount;type:numeric(10,2);default:0" json:"minimum_amount"`
	MaxDiscount    float64   `gorm:"column:max_discount;type:numeric(12,2);default:0" json:"max_discount"`
	MaxDiscountAmount float64 `gorm:"column:max_discount_amount;type:numeric(12,2);default:0" json:"max_discount_amount"`
	UsageLimit     *int      `gorm:"column:usage_limit" json:"usage_limit"`
	UsedCount      int       `gorm:"column:used_count;default:0" json:"used_count"`
	ValidFrom      *time.Time `gorm:"column:valid_from" json:"valid_from"`
	ValidUntil     *time.Time `gorm:"column:valid_until" json:"valid_until"`
	IsActive       bool      `gorm:"column:is_active;default:true" json:"is_active"`
	ApplicableTo   string    `gorm:"column:applicable_to;type:varchar(32);default:'ALL'" json:"applicable_to"`
	ApplicablePlanID *int64  `gorm:"column:applicable_plan_id" json:"applicable_plan_id"`
	CreatedAt      time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Coupon) TableName() string { return "coupons" }

// Subscription is the domain entity for user subscriptions.
type Subscription struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID           int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	PlanID           int64     `gorm:"column:plan_id;not null;index" json:"plan_id"`
	Status           string    `gorm:"column:status;type:varchar(50);default:'ACTIVE'" json:"status"`
	RazorpaySubID    *string   `gorm:"column:razorpay_sub_id;type:varchar(255)" json:"razorpay_sub_id"`
	CurrentStartAt   *time.Time `gorm:"column:current_start_at" json:"current_start_at"`
	CurrentEndAt     *time.Time `gorm:"column:current_end_at" json:"current_end_at"`
	AutoRenew        bool      `gorm:"column:auto_renew;default:true" json:"auto_renew"`
	CreatedAt        time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Subscription) TableName() string { return "subscriptions" }

// TVODProduct is the domain entity for transactional VOD products.
type TVODProduct struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ContentID    int64     `gorm:"column:content_id;not null;index" json:"content_id"`
	Title        string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	Price        float64   `gorm:"column:price;type:numeric(10,2);default:0" json:"price"`
	Currency     string    `gorm:"column:currency;type:varchar(10);default:'INR'" json:"currency"`
	ValidityHours int      `gorm:"column:validity_hours;default:48" json:"validity_hours"`
	IsActive     bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (TVODProduct) TableName() string { return "tvod_products" }

// ContentPurchase is the domain entity for TVOD purchases.
type ContentPurchase struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	ContentID  int64     `gorm:"column:content_id;not null;index" json:"content_id"`
	TVDProductID *int64  `gorm:"column:tvod_product_id" json:"tvod_product_id"`
	Amount     float64   `gorm:"column:amount;type:numeric(10,2);default:0" json:"amount"`
	Currency   string    `gorm:"column:currency;type:varchar(10);default:'INR'" json:"currency"`
	Status     string    `gorm:"column:status;type:varchar(50);default:'COMPLETED'" json:"status"`
	CreatedAt  time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
}

func (ContentPurchase) TableName() string { return "content_purchases" }

// PlaybackSession is the domain entity for playback sessions.
type PlaybackSession struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID         int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	ContentID      int64     `gorm:"column:content_id;not null;index" json:"content_id"`
	SessionID      string    `gorm:"column:session_id;type:varchar(255);not null;uniqueIndex" json:"session_id"`
	PositionSec    int       `gorm:"column:position_seconds;default:0" json:"position_seconds"`
	DurationSec    int       `gorm:"column:duration_seconds;default:0" json:"duration_seconds"`
	Completed      bool      `gorm:"column:completed;default:false" json:"completed"`
	CreatedAt      time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (PlaybackSession) TableName() string { return "playback_sessions" }

// UserInteraction is the domain entity for user content interactions (like, watch, etc.).
type UserInteraction struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	ContentID  int64     `gorm:"column:content_id;not null;index" json:"content_id"`
	ActionType string    `gorm:"column:action_type;type:varchar(50)" json:"action_type"`
	CreatedAt  time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
}

func (UserInteraction) TableName() string { return "user_interactions" }

// Watchlist is the domain entity for user watchlist items.
type Watchlist struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	ContentID  int64     `gorm:"column:content_id;not null;index" json:"content_id"`
	CreatedAt  time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
}

func (Watchlist) TableName() string { return "watchlist" }

// LiveChannel is the domain entity for live TV channels.
type LiveChannel struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Slug        string    `gorm:"column:slug;type:varchar(255);not null;uniqueIndex" json:"slug"`
	StreamURL   *string   `gorm:"column:stream_url;type:varchar(1000)" json:"stream_url"`
	Status      string    `gorm:"column:status;type:varchar(50);default:'OFFLINE'" json:"status"`
	LogoURL     *string   `gorm:"column:logo_url;type:varchar(1000)" json:"logo_url"`
	Category    *string   `gorm:"column:category;type:varchar(100)" json:"category"`
	Language    *string   `gorm:"column:language;type:varchar(10)" json:"language"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (LiveChannel) TableName() string { return "live_channels" }

// LiveEvent is the domain entity for live events.
// Matches existing DB schema: start_time, end_time, is_premium, hls_stream_url, etc.
type LiveEvent struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title            string    `gorm:"column:title;type:text;not null" json:"title"`
	Slug             string    `gorm:"column:slug;type:text;not null;uniqueIndex" json:"slug"`
	StreamURL        *string   `gorm:"column:stream_url;type:text;not null" json:"stream_url"`
	HlsStreamURL     *string   `gorm:"column:hls_stream_url;type:text" json:"hls_stream_url"`
	Description      *string   `gorm:"column:description;type:text" json:"description"`
	PosterURL        *string   `gorm:"column:poster_url;type:text" json:"poster_url"`
	Status           string    `gorm:"column:status;type:text;not null;default:'SCHEDULED'" json:"status"`
	StartTime        *time.Time `gorm:"column:start_time" json:"start_time"`
	EndTime          *time.Time `gorm:"column:end_time" json:"end_time"`
	IsPremium        bool      `gorm:"column:is_premium;default:false" json:"is_premium"`
	IsDRMProtected   bool      `gorm:"column:is_drm_protected;default:false" json:"is_drm_protected"`
	IsPPV            bool      `gorm:"column:is_ppv;default:false" json:"is_ppv"`
	PpvPrice         *float64  `gorm:"column:ppv_price;type:numeric(12,2)" json:"ppv_price"`
	ChannelID        *int64    `gorm:"column:channel_id" json:"channel_id"`
	ScheduledStart   *time.Time `gorm:"column:scheduled_start" json:"scheduled_start"`
	CreatedAt        time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (LiveEvent) TableName() string { return "live_events" }

// AdCampaign is the domain entity for advertising campaigns.
type AdCampaign struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Status       string    `gorm:"column:status;type:varchar(50);default:'ACTIVE'" json:"status"`
	StartDate    *time.Time `gorm:"column:start_date" json:"start_date"`
	EndDate      *time.Time `gorm:"column:end_date" json:"end_date"`
	Budget       float64   `gorm:"column:budget;type:numeric(12,2);default:0" json:"budget"`
	CreatedAt    time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (AdCampaign) TableName() string { return "ad_campaigns" }

// AdPlacement is the domain entity for ad placements.
type AdPlacement struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CampaignID  int64     `gorm:"column:campaign_id;not null;index" json:"campaign_id"`
	Name        string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	PlacementType string  `gorm:"column:placement_type;type:varchar(50)" json:"placement_type"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (AdPlacement) TableName() string { return "ad_placements" }

// AdEvent is the domain entity for ad events/impressions.
// Matches the existing DB schema: session_token, campaign_id, dedup_key, etc.
type AdEvent struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SessionToken string   `gorm:"column:session_token;type:varchar(150);not null" json:"session_token"`
	CampaignID   *int64   `gorm:"column:campaign_id" json:"campaign_id"`
	ProviderCode string   `gorm:"column:provider_code;type:varchar(50);default:'GAM'" json:"provider_code"`
	DedupKey     string   `gorm:"column:dedup_key;type:varchar(120);not null;uniqueIndex" json:"dedup_key"`
	ContentID    *int64   `gorm:"column:content_id" json:"content_id"`
	ProducerID   *int64   `gorm:"column:producer_id" json:"producer_id"`
	RevenuePaise int      `gorm:"column:revenue_paise;default:0" json:"revenue_paise"`
	EventType    string   `gorm:"column:event_type;type:varchar(50);not null" json:"event_type"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}

func (AdEvent) TableName() string { return "ad_events" }

// ProducerProfile is the domain entity for content producer onboarding.
type ProducerProfile struct {
	ID                int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID            int64     `gorm:"column:user_id;not null;index" json:"user_id"`
	CompanyName       *string   `gorm:"column:company_name;type:varchar(255)" json:"company_name"`
	ContactPerson     *string   `gorm:"column:contact_person;type:varchar(500)" json:"contact_person"`
	Email             *string   `gorm:"column:email;type:varchar(500)" json:"email"`
	Phone             *string   `gorm:"column:phone;type:varchar(500)" json:"phone"`
	RevenueSharePercent *float64 `gorm:"column:revenue_share_percent;type:numeric(5,2);default:60" json:"revenue_share_percent"`
	KYCStatus         string    `gorm:"column:kyc_status;type:varchar(500);default:'PENDING'" json:"kyc_status"`
	BankIFSC          *string   `gorm:"column:bank_ifsc;type:varchar(500)" json:"bank_ifsc"`
	AgreementURL      *string   `gorm:"column:agreement_url;type:varchar(1000)" json:"agreement_url"`
	IsActive          bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt         time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (ProducerProfile) TableName() string { return "producer_profiles" }

// MarketingAgent is the domain entity for marketing/referral agents.
type MarketingAgent struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	AgentCode   string    `gorm:"column:agent_code;type:varchar(32);not null;uniqueIndex" json:"agent_code"`
	FullName    string    `gorm:"column:full_name;type:varchar(255);not null" json:"full_name"`
	MobileNumber string   `gorm:"column:mobile_number;type:varchar(32);not null" json:"mobile_number"`
	Email       string    `gorm:"column:email;type:varchar(255);not null" json:"email"`
	AadhaarNumber *string  `gorm:"column:aadhaar_number;type:varchar(32)" json:"aadhaar_number"`
	PanNumber   *string   `gorm:"column:pan_number;type:varchar(32)" json:"pan_number"`
	Status      string    `gorm:"column:status;type:varchar(32);not null;default:'ACTIVE'" json:"status"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (MarketingAgent) TableName() string { return "marketing_agents" }

// IntroVideo is the domain entity for portal intro videos.
type IntroVideo struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title       string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	VideoURL    *string   `gorm:"column:video_url;type:varchar(1000)" json:"video_url"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	IsDefault   bool      `gorm:"column:is_default;default:false" json:"is_default"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (IntroVideo) TableName() string { return "intro_videos" }

// PortalBanner is the domain entity for CMS portal banners.
type PortalBanner struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title       string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	ImageURL    *string   `gorm:"column:image_url;type:varchar(1000)" json:"image_url"`
	MobileImageURL *string `gorm:"column:mobile_image_url;type:varchar(1000)" json:"mobile_image_url"`
	TargetURL   *string   `gorm:"column:target_url;type:varchar(1000)" json:"target_url"`
	Placement   *string   `gorm:"column:placement;type:varchar(50)" json:"placement"`
	DisplayOrder int      `gorm:"column:display_order;default:0" json:"display_order"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (PortalBanner) TableName() string { return "portal_banners" }

// LegalPage is the domain entity for legal pages (terms, privacy, etc.).
type LegalPage struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title     string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	Slug      string    `gorm:"column:slug;type:varchar(255);not null;uniqueIndex" json:"slug"`
	Content   *string   `gorm:"column:content;type:text" json:"content"`
	IsActive  bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (LegalPage) TableName() string { return "legal_pages" }

// Page is the domain entity for CMS pages.
type Page struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title     string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	Slug      string    `gorm:"column:slug;type:varchar(255);not null;uniqueIndex" json:"slug"`
	Content   *string   `gorm:"column:content;type:text" json:"content"`
	IsActive  bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Page) TableName() string { return "pages" }

// Section is the domain entity for CMS home sections.
type Section struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title       string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	Subtitle    *string   `gorm:"column:subtitle;type:varchar(500)" json:"subtitle"`
	Layout      string    `gorm:"column:layout;type:varchar(50);default:'GRID'" json:"layout"`
	ScreenLayout *string  `gorm:"column:screen_layout;type:varchar(50)" json:"screen_layout"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	DisplayOrder int      `gorm:"column:display_order;default:0" json:"display_order"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Section) TableName() string { return "sections" }

// SystemSetting is the domain entity for system settings (key-value).
// Matches existing DB schema: setting_group, category, is_public, etc.
type SystemSetting struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Key        string    `gorm:"column:key;type:varchar(255);uniqueIndex" json:"key"`
	Value      string    `gorm:"column:value;type:text;default:''" json:"value"`
	Description *string   `gorm:"column:description;type:text" json:"description"`
	IsSecret    bool      `gorm:"column:is_secret;default:false" json:"is_secret"`
	SettingGroup *string  `gorm:"column:setting_group;type:text" json:"setting_group"`
	Category    *string   `gorm:"column:category;type:text" json:"category"`
	IsPublic    bool      `gorm:"column:is_public" json:"is_public"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SystemSetting) TableName() string { return "system_settings" }

// ContentViewEvent is the domain entity for content view analytics events.
// Matches existing DB schema: event_id (text PK), viewer_key, session_id, event_type.
type ContentViewEvent struct {
	EventID   string    `gorm:"column:event_id;primaryKey;type:text" json:"event_id"`
	ContentID int64     `gorm:"column:content_id;not null;index" json:"content_id"`
	UserID    *int64    `gorm:"column:user_id" json:"user_id"`
	ViewerKey string    `gorm:"column:viewer_key;type:text;not null" json:"viewer_key"`
	SessionID *string   `gorm:"column:session_id;type:text" json:"session_id"`
	EventType string    `gorm:"column:event_type;type:varchar(32);default:'start'" json:"event_type"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (ContentViewEvent) TableName() string { return "content_view_events" }
