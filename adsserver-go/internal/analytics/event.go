package analytics

import "time"

type Event struct {
	EventID      string    `json:"event_id"`
	Timestamp    time.Time `json:"timestamp"`
	EventName    string    `json:"event_name"` // AD_REQUEST, AD_FILL, IMPRESSION, CLICK, CONVERSION, etc.
	TenantID     string    `json:"tenant_id"`
	AdvertiserID string    `json:"advertiser_id"`
	CampaignID   string    `json:"campaign_id"`
	AdGroupID    string    `json:"ad_group_id"`
	CreativeID   string    `json:"creative_id"`
	PublisherID  string    `json:"publisher_id"`
	PlacementID  string    `json:"placement_id"`
	PropertyID   string    `json:"property_id"`
	RequestID    string    `json:"request_id"`
	UserKey      string    `json:"user_key"`
	Country      string    `json:"country"`
	Region       string    `json:"region"`
	DeviceType   string    `json:"device_type"`
	OS           string    `json:"os"`
	Browser      string    `json:"browser"`
	Format       string    `json:"format"`
	Cost         float64   `json:"cost"`
	Revenue      float64   `json:"revenue"`
	FraudScore   float32   `json:"fraud_score"`
	FraudStatus  string    `json:"fraud_status"` // VALID, SUSPICIOUS, REJECTED
	Metadata     string    `json:"metadata"`
}
