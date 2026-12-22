package conversion

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"adsserver-go/internal/analytics"
	"adsserver-go/internal/attribution"
	"adsserver-go/internal/events"
	"adsserver-go/internal/repository"
	"adsserver-go/pkg/logger"
	"adsserver-go/pkg/response"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/google/uuid"
)

type ConversionServer struct {
	repo     *repository.PostgresRepository
	chConn   driver.Conn
	producer events.Producer
}

func NewConversionServer(repo *repository.PostgresRepository, chConn driver.Conn, producer events.Producer) *ConversionServer {
	return &ConversionServer{
		repo:     repo,
		chConn:   chConn,
		producer: producer,
	}
}

type ConversionPayload struct {
	AdvertiserID string                 `json:"advertiser_id"`
	EventName    string                 `json:"event_name"`
	UserKey      string                 `json:"user_key"`
	Value        float64                `json:"value"`
	Currency     string                 `json:"currency"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// ServePixelJS returns the browser Javascript SDK for event tracking.
func (s *ConversionServer) ServePixelJS(w http.ResponseWriter, r *http.Request) {
	jsCode := `(function() {
		var script = document.currentScript || document.querySelector('script[src*="pixel.js"]');
		var baseURL = script ? new URL(script.src).origin : window.location.origin;

		var userKey = localStorage.getItem('ads_user_key');
		if (!userKey) {
			userKey = 'usr_' + Math.random().toString(36).substring(2, 15) + Math.random().toString(36).substring(2, 15);
			localStorage.setItem('ads_user_key', userKey);
		}
		window.AdsPixel = {
			advertiserId: null,
			init: function(advertiserId) {
				this.advertiserId = advertiserId;
			},
			track: function(eventName, value, currency, metadata) {
				if (!this.advertiserId) {
					console.error("AdsPixel not initialized. Call AdsPixel.init(advertiserId) first.");
					return;
				}
				var payload = {
					advertiser_id: this.advertiserId,
					event_name: eventName,
					user_key: userKey,
					value: value || 0.0,
					currency: currency || 'INR',
					metadata: metadata || {}
				};
				fetch(baseURL + '/v1/conversions', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(payload)
				}).catch(function(err) { console.error("Tracking conversion failed", err); });
			}
		};
	})();`

	w.Header().Set("Content-Type", "application/javascript")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(jsCode))
}

// TrackBrowserConversion processes conversion requests sent from the web SDK.
func (s *ConversionServer) TrackBrowserConversion(w http.ResponseWriter, r *http.Request) {
	var payload ConversionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	s.processConversion(w, r, payload, "BROWSER")
}

// TrackS2SConversion processes conversion events submitted from S2S API endpoints.
func (s *ConversionServer) TrackS2SConversion(w http.ResponseWriter, r *http.Request) {
	var payload ConversionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	s.processConversion(w, r, payload, "S2S")
}

func (s *ConversionServer) processConversion(w http.ResponseWriter, r *http.Request, payload ConversionPayload, source string) {
	tenantID := r.Header.Get("X-Tenant-ID")
	if tenantID == "" {
		tenantID = r.URL.Query().Get("tenant_id")
	}

	// 1. Perform Attribution Lookup
	var capID, adGroupID, creativeID, pubID string
	var touchpointType string

	// Default attribution windows
	clickWindow := 7
	viewWindow := 1
	model := attribution.ModelLastClick

	// Attributing against ClickHouse
	if s.chConn != nil {
		attr, err := attribution.AttributeConversion(r.Context(), s.chConn, tenantID, payload.AdvertiserID, payload.UserKey, model, clickWindow, viewWindow)
		if err != nil {
			logger.Error("Failed to attribute conversion, logging unattributed event", err)
		} else if attr != nil {
			capID = attr.CampaignID
			adGroupID = attr.AdGroupID
			creativeID = attr.CreativeID
			pubID = attr.PublisherID
			touchpointType = attr.EventType
		}
	}

	metadataBytes, _ := json.Marshal(payload.Metadata)

	// 2. Publish CONVERSION event to queue
	event := analytics.Event{
		EventID:      uuid.New().String(),
		Timestamp:    time.Now(),
		EventName:    "CONVERSION",
		TenantID:     tenantID,
		AdvertiserID: payload.AdvertiserID,
		CampaignID:   capID,
		AdGroupID:    adGroupID,
		CreativeID:   creativeID,
		PublisherID:  pubID,
		RequestID:    "", // S2S or pixel doesn't have initial request ID
		UserKey:      payload.UserKey,
		Cost:         payload.Value, // In conversion, cost is conversion revenue value
		Revenue:      0.0,
		FraudScore:   0.0,
		FraudStatus:  "VALID",
		Metadata:     fmt.Sprintf(`{"source":"%s","touchpoint":"%s","custom":%s}`, source, touchpointType, string(metadataBytes)),
	}

	_ = s.producer.Publish(r.Context(), "conversions.events", event)

	// Trigger outgoing Webhooks
	// In production, sent to webhook queue worker
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"status":      "PROCESSED",
		"attributed":  capID != "",
		"campaign_id": capID,
		"event_id":    event.EventID,
	})
}
