package repository

import (
	"time"

	"adsserver-go/pkg/money"
)

type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type User struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Advertiser struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Name         string    `json:"name"`
	LegalName    string    `json:"legal_name"`
	Status       string    `json:"status"`
	Industry     string    `json:"industry"`
	Website      string    `json:"website"`
	BillingEmail string    `json:"billing_email"`
	Timezone     string    `json:"timezone"`
	Currency     string    `json:"currency"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Publisher struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	Website      string    `json:"website"`
	BillingEmail string    `json:"billing_email"`
	Timezone     string    `json:"timezone"`
	Currency     string    `json:"currency"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Property struct {
	ID                 string    `json:"id"`
	PublisherID        string    `json:"publisher_id"`
	TenantID           string    `json:"tenant_id"`
	Name               string    `json:"name"`
	Type               string    `json:"type"` // WEBSITE, MOBILE_APP, OTT, SMART_TV, SIGNAGE
	Status             string    `json:"status"`
	DomainOrBundle     string    `json:"domain_or_bundle"`
	VerificationStatus string    `json:"verification_status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Placement struct {
	ID                string        `json:"id"`
	PropertyID        string        `json:"property_id"`
	TenantID          string        `json:"tenant_id"`
	Name              string        `json:"name"`
	Type              string        `json:"type"` // BANNER, NATIVE, VIDEO, AUDIO, INTERSTITIAL, REWARDED
	Width             *int          `json:"width,omitempty"`
	Height            *int          `json:"height,omitempty"`
	MinimumDuration   int           `json:"minimum_duration"`
	MaximumDuration   int           `json:"maximum_duration"`
	FloorPrice        money.Decimal `json:"floor_price"`
	Currency          string        `json:"currency"`
	Status            string        `json:"status"`
	AllowedCategories []string      `json:"allowed_categories"`
	BlockedCategories []string      `json:"blocked_categories"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type Campaign struct {
	ID           string        `json:"id"`
	AdvertiserID string        `json:"advertiser_id"`
	TenantID     string        `json:"tenant_id"`
	Name         string        `json:"name"`
	Objective    string        `json:"objective"`
	Status       string        `json:"status"`
	StartAt      time.Time     `json:"start_at"`
	EndAt        time.Time     `json:"end_at"`
	DailyBudget  money.Decimal `json:"daily_budget"`
	TotalBudget  money.Decimal `json:"total_budget"`
	Currency     string        `json:"currency"`
	BidStrategy  string        `json:"bid_strategy"`
	BillingModel string        `json:"billing_model"`
	Priority     int           `json:"priority"`
	PacingMode   string        `json:"pacing_mode"`
	Timezone     string        `json:"timezone"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type AdGroup struct {
	ID               string        `json:"id"`
	CampaignID       string        `json:"campaign_id"`
	TenantID         string        `json:"tenant_id"`
	Name             string        `json:"name"`
	Status           string        `json:"status"`
	BidAmount        money.Decimal `json:"bid_amount"`
	BidStrategy      string        `json:"bid_strategy"`
	DailyBudget      money.Decimal `json:"daily_budget"`
	FrequencyCapJSON string        `json:"frequency_cap_json"`
	StartAt          time.Time     `json:"start_at"`
	EndAt            time.Time     `json:"end_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

type Creative struct {
	ID             string    `json:"id"`
	AdvertiserID   string    `json:"advertiser_id"`
	TenantID       string    `json:"tenant_id"`
	Name           string    `json:"name"`
	Type           string    `json:"type"` // IMAGE, HTML5, VIDEO, AUDIO, NATIVE, CAROUSEL
	Status         string    `json:"status"`
	AssetURL       string    `json:"asset_url"`
	DestinationURL string    `json:"destination_url"`
	ClickURL       *string   `json:"click_url,omitempty"`
	Headline       *string   `json:"headline,omitempty"`
	Description    *string   `json:"description,omitempty"`
	CTA            *string   `json:"cta,omitempty"`
	Width          *int      `json:"width,omitempty"`
	Height         *int      `json:"height,omitempty"`
	Duration       *int      `json:"duration,omitempty"`
	MimeType       *string   `json:"mime_type,omitempty"`
	FileSize       *int64    `json:"file_size,omitempty"`
	Checksum       *string   `json:"checksum,omitempty"`
	ApprovalStatus string    `json:"approval_status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type TargetingRule struct {
	ID        string    `json:"id"`
	AdGroupID string    `json:"ad_group_id"`
	TenantID  string    `json:"tenant_id"`
	RuleType  string    `json:"rule_type"`
	Operator  string    `json:"operator"` // INCLUDE, EXCLUDE
	Values    []string  `json:"values"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Wallet struct {
	ID           string        `json:"id"`
	AdvertiserID string        `json:"advertiser_id"`
	TenantID     string        `json:"tenant_id"`
	Balance      money.Decimal `json:"balance"`
	Currency     string        `json:"currency"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type WalletTransaction struct {
	ID             string        `json:"id"`
	WalletID       string        `json:"wallet_id"`
	TenantID       string        `json:"tenant_id"`
	Amount         money.Decimal `json:"amount"`
	Type           string        `json:"type"`
	ReferenceID    *string       `json:"reference_id,omitempty"`
	Description    *string       `json:"description,omitempty"`
	IdempotencyKey *string       `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
}
