package tracking

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"adsserver-go/internal/analytics"
	"adsserver-go/internal/budget"
	"adsserver-go/internal/events"
	"adsserver-go/internal/frequency"
	"adsserver-go/internal/fraud"
	"adsserver-go/internal/repository"
	"adsserver-go/pkg/crypto"
	"adsserver-go/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TrackingServer struct {
	repo      *repository.PostgresRepository
	rdb       *redis.Client
	producer  events.Producer
	cryptoKey []byte
}

func NewTrackingServer(repo *repository.PostgresRepository, rdb *redis.Client, producer events.Producer, tokenSecret string) *TrackingServer {
	return &TrackingServer{
		repo:      repo,
		rdb:       rdb,
		producer:  producer,
		cryptoKey: crypto.DeriveKey(tokenSecret),
	}
}

// 1x1 transparent GIF image
var gifBytes = []byte{
	0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00,
	0x80, 0x00, 0x00, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x21,
	0xf9, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0x2c, 0x00, 0x00,
	0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02, 0x44,
	0x01, 0x00, 0x3b,
}

func (s *TrackingServer) TrackImpression(w http.ResponseWriter, r *http.Request) {
	tokenStr := chi.URLParam(r, "token")
	resID := r.URL.Query().Get("res_id")
	videoEvent := r.URL.Query().Get("event") // VAST event if applicable

	token, err := crypto.DecryptAndVerifyToken(tokenStr, s.cryptoKey)
	if err != nil {
		logger.Error("Impression token decryption failed", err)
		http.Error(w, "invalid token", http.StatusBadRequest)
		return
	}

	// 1. Evaluate Fraud
	fraudResult := fraud.Detect(r.Context(), s.rdb, r.UserAgent(), r.RemoteAddr, tokenStr, "IMPRESSION")

	eventName := "IMPRESSION"
	if videoEvent != "" {
		eventName = s.mapVideoEvent(videoEvent)
	}

	costVal, _ := strconv.ParseFloat(token.Cost, 64)
	revVal, _ := strconv.ParseFloat(token.Revenue, 64)

	// Determine Device/Browser details from User-Agent
	deviceType, os, browser := s.parseUserAgent(r.UserAgent())

	// 2. Prepare ClickHouse tracking event
	event := analytics.Event{
		EventID:      uuid.New().String(),
		Timestamp:    time.Now(),
		EventName:    eventName,
		TenantID:     token.TenantID,
		AdvertiserID: token.CampaignID, // Map logically to advertiser
		CampaignID:   token.CampaignID,
		AdGroupID:    token.AdGroupID,
		CreativeID:   token.CreativeID,
		PublisherID:  token.PublisherID,
		PlacementID:  token.PlacementID,
		RequestID:    token.RequestID,
		UserKey:      token.UserKey,
		Country:      r.Header.Get("CF-IPCountry"), // Or geo header
		DeviceType:   deviceType,
		OS:           os,
		Browser:      browser,
		Cost:         costVal,
		Revenue:      revVal,
		FraudScore:   fraudResult.Score,
		FraudStatus:  string(fraudResult.Status),
		Metadata:     fraudResult.Reason,
	}

	// Publish to outbox event stream
	if fraudResult.Status != fraud.StatusRejected {
		_ = s.producer.Publish(r.Context(), "ads.events", event)

		// 3. Finalize budget if this is CPM billing and we aren't handling sub-video quartile triggers
		if videoEvent == "" || videoEvent == "start" {
			// On CPM, finalize immediately
			_ = budget.FinalizeBudget(r.Context(), s.rdb, token.CampaignID, resID)

			// 4. Increment Frequency Cap
			s.incrementFreqCap(r.Context(), token)
		}
	} else {
		// Log fraud events separately
		event.EventName = "FRAUD"
		_ = s.producer.Publish(r.Context(), "fraud.events", event)
		// Refund reserved budget since the traffic was fraud
		_ = budget.RefundReservation(r.Context(), s.rdb, token.CampaignID, resID)
	}

	// Return transparent 1x1 GIF
	w.Header().Set("Content-Type", "image/gif")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(gifBytes)
}

func (s *TrackingServer) TrackClick(w http.ResponseWriter, r *http.Request) {
	tokenStr := chi.URLParam(r, "token")
	resID := r.URL.Query().Get("res_id")

	token, err := crypto.DecryptAndVerifyToken(tokenStr, s.cryptoKey)
	if err != nil {
		logger.Error("Click token decryption failed", err)
		http.Error(w, "invalid token", http.StatusBadRequest)
		return
	}

	fraudResult := fraud.Detect(r.Context(), s.rdb, r.UserAgent(), r.RemoteAddr, tokenStr, "CLICK")

	costVal, _ := strconv.ParseFloat(token.Cost, 64)
	revVal, _ := strconv.ParseFloat(token.Revenue, 64)
	deviceType, os, browser := s.parseUserAgent(r.UserAgent())

	event := analytics.Event{
		EventID:      uuid.New().String(),
		Timestamp:    time.Now(),
		EventName:    "CLICK",
		TenantID:     token.TenantID,
		AdvertiserID: token.CampaignID,
		CampaignID:   token.CampaignID,
		AdGroupID:    token.AdGroupID,
		CreativeID:   token.CreativeID,
		PublisherID:  token.PublisherID,
		PlacementID:  token.PlacementID,
		RequestID:    token.RequestID,
		UserKey:      token.UserKey,
		Country:      r.Header.Get("CF-IPCountry"),
		DeviceType:   deviceType,
		OS:           os,
		Browser:      browser,
		Cost:         costVal,
		Revenue:      revVal,
		FraudScore:   fraudResult.Score,
		FraudStatus:  string(fraudResult.Status),
		Metadata:     fraudResult.Reason,
	}

	destinationURL := token.DestinationURL
	if destinationURL == "" {
		destinationURL = "https://advertiser.example.com"
	}

	if fraudResult.Status != fraud.StatusRejected {
		_ = s.producer.Publish(r.Context(), "ads.events", event)

		// Finalize CPC budget reservation
		_ = budget.FinalizeBudget(r.Context(), s.rdb, token.CampaignID, resID)
	} else {
		event.EventName = "FRAUD"
		_ = s.producer.Publish(r.Context(), "fraud.events", event)
		// Refund CPC budget since it's fraud
		_ = budget.RefundReservation(r.Context(), s.rdb, token.CampaignID, resID)
	}

	// Prevent open redirect: destinationURL is encrypted/verified inside token. Redirect directly!
	http.Redirect(w, r, destinationURL, http.StatusFound)
}

func (s *TrackingServer) mapVideoEvent(event string) string {
	switch strings.ToLower(event) {
	case "start":
		return "VIDEO_START"
	case "firstquartile":
		return "VIDEO_25"
	case "midpoint":
		return "VIDEO_50"
	case "thirdquartile":
		return "VIDEO_75"
	case "complete":
		return "VIDEO_COMPLETE"
	case "skip":
		return "VIDEO_SKIP"
	case "mute":
		return "VIDEO_MUTE"
	case "unmute":
		return "VIDEO_UNMUTE"
	case "pause":
		return "VIDEO_PAUSE"
	case "resume":
		return "VIDEO_RESUME"
	default:
		return "VIDEO_EVENT"
	}
}

func (s *TrackingServer) parseUserAgent(ua string) (device, os, browser string) {
	uaLower := strings.ToLower(ua)
	// Simple browser detection
	if strings.Contains(uaLower, "firefox") {
		browser = "Firefox"
	} else if strings.Contains(uaLower, "chrome") {
		browser = "Chrome"
	} else if strings.Contains(uaLower, "safari") {
		browser = "Safari"
	} else {
		browser = "Other"
	}

	// Simple OS detection
	if strings.Contains(uaLower, "windows") {
		os = "Windows"
	} else if strings.Contains(uaLower, "macintosh") || strings.Contains(uaLower, "mac os") {
		os = "macOS"
	} else if strings.Contains(uaLower, "android") {
		os = "Android"
	} else if strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "ipad") {
		os = "iOS"
	} else {
		os = "Linux"
	}

	// Simple Device type
	if strings.Contains(uaLower, "mobile") || strings.Contains(uaLower, "android") || strings.Contains(uaLower, "iphone") {
		device = "Mobile"
	} else if strings.Contains(uaLower, "tv") || strings.Contains(uaLower, "smarttv") || strings.Contains(uaLower, "appletv") {
		device = "TV"
	} else {
		device = "Desktop"
	}

	return
}

func (s *TrackingServer) incrementFreqCap(ctx context.Context, token *crypto.TrackingToken) {
	if s.rdb == nil {
		return
	}

	// Query campaign frequency capping from Redis/DB
	// For high throughput, we check campaigns active cache or query
	campaignKey := fmt.Sprintf("campaigns:active:%s", token.TenantID)
	val, err := s.rdb.Get(ctx, campaignKey).Result()
	if err != nil {
		return
	}

	var cands []repository.ActiveCampaignDetails
	if err := json.Unmarshal([]byte(val), &cands); err != nil {
		return
	}

	for _, cand := range cands {
		if cand.AdGroup.ID == token.AdGroupID && cand.AdGroup.FrequencyCapJSON != "" {
			config, err := frequency.ParseConfig(cand.AdGroup.FrequencyCapJSON)
			if err != nil {
				continue
			}
			for _, cap := range config.Caps {
				entityID := token.CampaignID
				if cap.Scope == "ad_group" {
					entityID = token.AdGroupID
				} else if cap.Scope == "creative" {
					entityID = token.CreativeID
				}
				_ = frequency.IncrementCap(ctx, s.rdb, token.TenantID, token.UserKey, cap, entityID)
			}
		}
	}
}
