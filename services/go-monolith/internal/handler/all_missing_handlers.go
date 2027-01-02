package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"github.com/maxxpixels/go-monolith/pkg/models"
)

func writeHandlerError(w http.ResponseWriter, status int, err error) {
	rawMsg := ""
	if err != nil {
		rawMsg = err.Error()
	}
	ref := ""
	if status >= http.StatusInternalServerError {
		ref = httpx.NewErrorRef()
		if err != nil {
			httpx.AttachError(w, err)
		}
		slog.Error("handler internal error", "status", status, "ref", ref, "err", err)
	}
	safeMsg := httpx.SanitizePublicError(status, rawMsg)
	body := map[string]interface{}{
		"error":   safeMsg,
		"message": safeMsg,
		"status":  status,
	}
	if ref != "" {
		body["referenceId"] = ref
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// ============================================================
// Series Handlers
// ============================================================
type SeriesHandler struct {
	seriesService *service.SeriesService
}

func NewSeriesHandler(seriesService *service.SeriesService) *SeriesHandler {
	return &SeriesHandler{seriesService: seriesService}
}

func (h *SeriesHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var s models.Series
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.seriesService.Create(r.Context(), &s)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *SeriesHandler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	s, err := h.seriesService.GetByID(r.Context(), id)
	if err != nil { http.Error(w, "not found", 404); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

func (h *SeriesHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if page == 0 { page = 1 }
	if size == 0 { size = 20 }
	items, total, err := h.seriesService.List(r.Context(), page, size)
	if err != nil { writeHandlerError(w, 500, err); return }
	out := make([]map[string]interface{}, len(items))
	for i, s := range items {
		out[i] = map[string]interface{}{"id": s.ID, "content_id": s.ContentID, "total_seasons": s.TotalSeasons, "total_episodes": s.TotalEpisodes, "is_ongoing": s.IsOngoing}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"series": out, "total_elements": total})
}

// ============================================================
// Device Handlers
// ============================================================
type DeviceHandler struct {
	deviceService *service.DeviceService
}

func NewDeviceHandler(deviceService *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{deviceService: deviceService}
}

func (h *DeviceHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		UserID     int64  `json:"user_id"`
		DeviceID   string `json:"device_id"`
		DeviceType string `json:"device_type"`
		AppVersion string `json:"app_version"`
		FcmToken   string `json:"fcm_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	dev, err := h.deviceService.Register(r.Context(), req.UserID, &req.DeviceID, &req.DeviceType, &req.AppVersion, &req.FcmToken)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(dev)
}

func (h *DeviceHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil { http.Error(w, "invalid user_id", 400); return }
	devices, err := h.deviceService.ListByUser(r.Context(), userID)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"devices": devices})
}

func (h *DeviceHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	if err := h.deviceService.Revoke(r.Context(), id); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "revoked"})
}

// ============================================================
// Profile Handlers
// ============================================================
type ProfileV2Handler struct {
	profileService *service.ProfileService
}

func NewProfileV2Handler(profileService *service.ProfileService) *ProfileV2Handler {
	return &ProfileV2Handler{profileService: profileService}
}

func (h *ProfileV2Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		UserID   int64  `json:"user_id"`
		Name     string `json:"name"`
		AvatarURL string `json:"avatar_url"`
		IsKids   bool   `json:"is_kids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	p, err := h.profileService.Create(r.Context(), req.UserID, req.Name, &req.AvatarURL, req.IsKids)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(p)
}

func (h *ProfileV2Handler) ListByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil { http.Error(w, "invalid user_id", 400); return }
	profiles, err := h.profileService.ListByUser(r.Context(), userID)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"profiles": profiles})
}

// ============================================================
// Subscription Handlers
// ============================================================
type SubscriptionV2Handler struct {
	subscriptionService *service.SubscriptionService
}

func NewSubscriptionV2Handler(subscriptionService *service.SubscriptionService) *SubscriptionV2Handler {
	return &SubscriptionV2Handler{subscriptionService: subscriptionService}
}

func (h *SubscriptionV2Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var s models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.subscriptionService.Create(r.Context(), &s)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *SubscriptionV2Handler) GetActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil { http.Error(w, "invalid user_id", 400); return }
	sub, err := h.subscriptionService.GetActiveByUser(r.Context(), userID)
	if err != nil { http.Error(w, "no active subscription", 404); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

func (h *SubscriptionV2Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	if err := h.subscriptionService.Cancel(r.Context(), id); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "cancelled"})
}

// ============================================================
// Coupon Handlers
// ============================================================
type CouponV2Handler struct {
	couponService *service.CouponService
}

func NewCouponV2Handler(couponService *service.CouponService) *CouponV2Handler {
	return &CouponV2Handler{couponService: couponService}
}

func (h *CouponV2Handler) Validate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	code := r.URL.Query().Get("code")
	amountStr := r.URL.Query().Get("amount")
	amount, _ := strconv.ParseFloat(amountStr, 64)
	c, err := h.couponService.Validate(r.Context(), code, amount)
	if err != nil { writeHandlerError(w, 400, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code": c.Code, "discount_type": c.DiscountType, "discount_value": c.DiscountValue,
		"discount_percent": c.DiscountValue, "max_discount": c.MaximumDiscount,
		"minimum_amount": c.MinimumAmount, "is_valid": true,
	})
}

// ============================================================
// TVOD Handlers
// ============================================================
type TVODHandler struct {
	tvodService *service.TVODService
}

func NewTVODHandler(tvodService *service.TVODService) *TVODHandler {
	return &TVODHandler{tvodService: tvodService}
}

func (h *TVODHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	activeOnly := r.URL.Query().Get("active") != "false"
	products, err := h.tvodService.List(r.Context(), activeOnly)
	if err != nil { writeHandlerError(w, 500, err); return }
	out := make([]map[string]interface{}, len(products))
	for i, p := range products {
		out[i] = map[string]interface{}{"id": p.ID, "content_id": p.ContentID, "title": p.Title, "price": p.Price, "currency": p.Currency, "validity_hours": p.ValidityHours}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"products": out})
}

func (h *TVODHandler) GetByContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	contentIDStr := r.URL.Query().Get("content_id")
	contentID, err := strconv.ParseInt(contentIDStr, 10, 64)
	if err != nil { http.Error(w, "invalid content_id", 400); return }
	p, err := h.tvodService.GetByContent(r.Context(), contentID)
	if err != nil { http.Error(w, "not found", 404); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// ============================================================
// Content Purchase Handlers
// ============================================================
type ContentPurchaseHandler struct {
	purchaseService *service.ContentPurchaseService
}

func NewContentPurchaseHandler(purchaseService *service.ContentPurchaseService) *ContentPurchaseHandler {
	return &ContentPurchaseHandler{purchaseService: purchaseService}
}

func (h *ContentPurchaseHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var cp models.ContentPurchase
	if err := json.NewDecoder(r.Body).Decode(&cp); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.purchaseService.Create(r.Context(), &cp)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *ContentPurchaseHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil { http.Error(w, "invalid user_id", 400); return }
	purchases, err := h.purchaseService.ListByUser(r.Context(), userID)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"purchases": purchases})
}

// ============================================================
// Playback Session Handlers
// ============================================================
type PlaybackSessionHandler struct {
	playbackService *service.PlaybackSessionService
}

func NewPlaybackSessionHandler(playbackService *service.PlaybackSessionService) *PlaybackSessionHandler {
	return &PlaybackSessionHandler{playbackService: playbackService}
}

func (h *PlaybackSessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var ps models.PlaybackSession
	if err := json.NewDecoder(r.Body).Decode(&ps); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.playbackService.Create(r.Context(), &ps)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *PlaybackSessionHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		SessionID string `json:"session_id"`
		Position  int    `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	if err := h.playbackService.Heartbeat(r.Context(), req.SessionID, req.Position); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}

func (h *PlaybackSessionHandler) Stop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" { http.Error(w, "session_id required", 400); return }
	if err := h.playbackService.Stop(r.Context(), sessionID); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "stopped"})
}

// ============================================================
// Watchlist Handlers
// ============================================================
type WatchlistV2Handler struct {
	watchlistService *service.WatchlistService
}

func NewWatchlistV2Handler(watchlistService *service.WatchlistService) *WatchlistV2Handler {
	return &WatchlistV2Handler{watchlistService: watchlistService}
}

func (h *WatchlistV2Handler) Add(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		UserID    int64 `json:"user_id"`
		ContentID int64 `json:"content_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	wl, err := h.watchlistService.Add(r.Context(), req.UserID, req.ContentID)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(wl)
}

func (h *WatchlistV2Handler) Remove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	userIDStr := r.URL.Query().Get("user_id")
	contentIDStr := r.URL.Query().Get("content_id")
	userID, err1 := strconv.ParseInt(userIDStr, 10, 64)
	contentID, err2 := strconv.ParseInt(contentIDStr, 10, 64)
	if err1 != nil || err2 != nil { http.Error(w, "invalid params", 400); return }
	if err := h.watchlistService.Remove(r.Context(), userID, contentID); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "removed"})
}

func (h *WatchlistV2Handler) ListByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil { http.Error(w, "invalid user_id", 400); return }
	items, err := h.watchlistService.ListByUser(r.Context(), userID)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"watchlist": items})
}

// ============================================================
// Live Channel Handlers
// ============================================================
type LiveChannelHandler struct {
	liveChannelService *service.LiveChannelService
	tokens             *auth.TokenManager
	subscriptions      repositories.CommerceAdminRepository
}

func NewLiveChannelHandler(liveChannelService *service.LiveChannelService, tokens *auth.TokenManager, subscriptions repositories.CommerceAdminRepository) *LiveChannelHandler {
	return &LiveChannelHandler{liveChannelService: liveChannelService, tokens: tokens, subscriptions: subscriptions}
}

func (h *LiveChannelHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	channels, err := h.liveChannelService.List(r.Context(), true)
	if err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}
	out := make([]map[string]interface{}, 0, len(channels))
	for _, c := range channels {
		if c == nil {
			continue
		}
		live := liveChannelOnAir(c)
		item := map[string]interface{}{
			"id": c.ID, "name": c.Name, "slug": c.Slug, "description": c.Description,
			"status": c.Status, "logo_url": c.LogoUrl, "logoUrl": c.LogoUrl, "posterUrl": c.PosterUrl,
			"category": c.Category, "languageCode": c.LanguageCode, "isLive": live,
			"requiresSubscription": liveChannelRequiresSubscription(c),
		}
		if live && !liveChannelPlaybackRestricted(c) {
			item["stream_url"], item["streamUrl"] = c.StreamUrl, c.StreamUrl
			item["hls_stream_url"], item["hlsStreamUrl"] = c.HlsStreamUrl, c.HlsStreamUrl
		}
		out = append(out, item)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"channels": out, "data": out, "result": out})
}

func (h *LiveChannelHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var lc models.LiveChannel
	if err := json.NewDecoder(r.Body).Decode(&lc); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.liveChannelService.Create(r.Context(), &lc)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

// ============================================================
// Live Event Handlers
// ============================================================
type LiveEventHandler struct {
	liveEventService *service.LiveEventService
}

func NewLiveEventHandler(liveEventService *service.LiveEventService) *LiveEventHandler {
	return &LiveEventHandler{liveEventService: liveEventService}
}

func (h *LiveEventHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	activeOnly := r.URL.Query().Get("active") != "false"
	events, err := h.liveEventService.List(r.Context(), activeOnly)
	if err != nil { writeHandlerError(w, 500, err); return }
	out := make([]map[string]interface{}, len(events))
	for i, e := range events {
		out[i] = map[string]interface{}{"id": e.ID, "title": e.Title, "slug": e.Slug, "status": e.Status}
		if !restrictedLiveStream(e.IsPremium, e.AccessType) && (e.IsPpv == nil || !*e.IsPpv) &&
			(e.IsDrmProtected == nil || !*e.IsDrmProtected) {
			out[i]["stream_url"] = e.StreamUrl
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"events": out})
}

func restrictedLiveStream(premium *bool, accessType *string) bool {
	if premium != nil && *premium {
		return true
	}
	if accessType == nil {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(*accessType)) {
	case "", "FREE", "AVOD", "PUBLIC":
		return false
	default:
		return true
	}
}

// ============================================================
// Ad Handlers
// ============================================================
type AdHandler struct {
	adService *service.AdService
}

func NewAdHandler(adService *service.AdService) *AdHandler {
	return &AdHandler{adService: adService}
}

func (h *AdHandler) Config(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	contentIDStr := r.URL.Query().Get("contentId")
	var contentID int64
	if contentIDStr != "" { fmt.Sscanf(contentIDStr, "%d", &contentID) }
	if contentID > 0 {
		uniqueViews, err := h.adService.UniqueViewsForContent(r.Context(), contentID)
		if err == nil && uniqueViews < 1000 {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"content_id": contentIDStr, "adsEnabled": false, "uniqueViews": uniqueViews, "minUniqueViewsForAds": 1000,
				"campaigns": []interface{}{}, "placements": []interface{}{},
				"reason": "Ads enabled after 1000 unique views",
			})
			return
		}
	}
	campaigns, err := h.adService.ListCampaigns(r.Context(), true)
	if err != nil { writeHandlerError(w, 500, err); return }
	placements, err := h.adService.ListPlacements(r.Context(), true)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content_id": contentIDStr, "adsEnabled": true, "campaigns": campaigns, "placements": placements,
	})
}

func (h *AdHandler) RecordEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		SessionToken string  `json:"session_token"`
		CampaignID   *int64  `json:"campaign_id"`
		ProviderCode string  `json:"provider_code"`
		DedupKey     string  `json:"dedup_key"`
		ContentID    *int64  `json:"content_id"`
		ProducerID   *int64  `json:"producer_id"`
		RevenuePaise int     `json:"revenue_paise"`
		EventType    string  `json:"event_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	if service.IsAdMobClick(req.ProviderCode, req.EventType) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// Generate defaults if not provided
	if req.SessionToken == "" {
		b := make([]byte, 16)
		rand.Read(b)
		req.SessionToken = hex.EncodeToString(b)
	}
	if req.DedupKey == "" {
		b := make([]byte, 16)
		rand.Read(b)
		req.DedupKey = hex.EncodeToString(b)
	}
	if req.ProviderCode == "" {
		req.ProviderCode = "GAM"
	}
	if req.EventType == "" {
		req.EventType = "impression"
	}
	ae := &models.AdEvent{
		SessionToken: req.SessionToken,
		CampaignId:   req.CampaignID,
		ProviderCode: &req.ProviderCode,
		DedupKey:     req.DedupKey,
		ContentId:    req.ContentID,
		ProducerId:   req.ProducerID,
		RevenuePaise: int32Ptr(int32(req.RevenuePaise)),
		EventType:    req.EventType,
	}
	if _, err := h.adService.RecordEvent(r.Context(), ae); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "recorded"})
}

// ============================================================
// Producer Handlers
// ============================================================
type ProducerV2Handler struct {
	producerService *service.ProducerService
}

func NewProducerV2Handler(producerService *service.ProducerService) *ProducerV2Handler {
	return &ProducerV2Handler{producerService: producerService}
}

func (h *ProducerV2Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var pp models.ProducerProfile
	if err := json.NewDecoder(r.Body).Decode(&pp); err != nil { http.Error(w, "invalid JSON", 400); return }
	if pp.UserId <= 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "valid userId is required", "message": "valid userId is required"})
		return
	}
	id, err := h.producerService.Create(r.Context(), &pp)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *ProducerV2Handler) UpdateKYC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	var req struct { Status string `json:"status"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	if err := h.producerService.UpdateKYC(r.Context(), id, req.Status); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "kyc_updated"})
}

func (h *ProducerV2Handler) ToggleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	var req struct { Active bool `json:"active"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	if err := h.producerService.ToggleStatus(r.Context(), id, req.Active); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "active": req.Active})
}

// ============================================================
// Marketing Handlers
// ============================================================
type MarketingV2Handler struct {
	marketingService *service.MarketingService
}

func NewMarketingV2Handler(marketingService *service.MarketingService) *MarketingV2Handler {
	return &MarketingV2Handler{marketingService: marketingService}
}

func (h *MarketingV2Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var ma models.MarketingAgent
	if err := json.NewDecoder(r.Body).Decode(&ma); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.marketingService.Create(r.Context(), &ma)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *MarketingV2Handler) Validate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	code := r.URL.Query().Get("code")
	agent, err := h.marketingService.ValidateCode(r.Context(), code)
	if err != nil { http.Error(w, "invalid code", 400); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"valid": true, "agent_code": agent.AgentCode, "name": agent.FullName})
}

// ============================================================
// IntroVideo Handlers
// ============================================================
type IntroVideoHandler struct {
	introVideoService *service.IntroVideoService
}

func NewIntroVideoHandler(introVideoService *service.IntroVideoService) *IntroVideoHandler {
	return &IntroVideoHandler{introVideoService: introVideoService}
}

func (h *IntroVideoHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	iv, err := h.introVideoService.GetActive(r.Context())
	if err != nil { http.Error(w, "no active intro video", 404); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(iv)
}

func (h *IntroVideoHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var iv models.IntroVideo
	if err := json.NewDecoder(r.Body).Decode(&iv); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.introVideoService.Create(r.Context(), &iv)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *IntroVideoHandler) Activate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	if err := h.introVideoService.Activate(r.Context(), id); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "activated"})
}

// ============================================================
// PortalBanner Handlers
// ============================================================
type PortalBannerHandler struct {
	portalBannerService *service.PortalBannerService
}

func NewPortalBannerHandler(portalBannerService *service.PortalBannerService) *PortalBannerHandler {
	return &PortalBannerHandler{portalBannerService: portalBannerService}
}

func (h *PortalBannerHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	activeOnly := r.URL.Query().Get("active") != "false"
	banners, err := h.portalBannerService.List(r.Context(), activeOnly, r.URL.Query().Get("language"))
	if err != nil { writeHandlerError(w, 500, err); return }
	out := make([]map[string]interface{}, len(banners))
	for i, b := range banners {
		out[i] = map[string]interface{}{"id": b.ID, "title": b.Title, "image_url": b.ImageUrl, "mobile_image_url": b.MobileImageUrl, "target_url": b.TargetUrl,  "display_order": b.DisplayOrder}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"banners": out})
}

func (h *PortalBannerHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var pb models.PortalBanner
	if err := json.NewDecoder(r.Body).Decode(&pb); err != nil { http.Error(w, "invalid JSON", 400); return }
	id, err := h.portalBannerService.Create(r.Context(), &pb)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "status": "created"})
}

func (h *PortalBannerHandler) ToggleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	var req struct { Active bool `json:"active"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	if err := h.portalBannerService.ToggleStatus(r.Context(), id, req.Active); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "active": req.Active})
}

// ============================================================
// SystemSetting Handlers
// ============================================================
type SystemSettingHandler struct {
	systemSettingService *service.SystemSettingService
}

func NewSystemSettingHandler(systemSettingService *service.SystemSettingService) *SystemSettingHandler {
	return &SystemSettingHandler{systemSettingService: systemSettingService}
}

func (h *SystemSettingHandler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	key := r.URL.Query().Get("key")
	value, err := h.systemSettingService.Get(r.Context(), key)
	if err != nil { http.Error(w, "setting not found", 404); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"key": key, "value": value})
}

func (h *SystemSettingHandler) Set(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut { http.Error(w, "method not allowed", 405); return }
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
		Group string `json:"group"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	if err := h.systemSettingService.Set(r.Context(), req.Key, req.Value, req.Group); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "updated"})
}

func (h *SystemSettingHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	group := r.URL.Query().Get("group")
	var groupPtr *string
	if group != "" { groupPtr = &group }
	settings, err := h.systemSettingService.List(r.Context(), groupPtr)
	if err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"settings": settings})
}

// ============================================================
// Analytics Handlers
// ============================================================
type AnalyticsV2Handler struct {
	analyticsService *service.AnalyticsService
}

func NewAnalyticsV2Handler(analyticsService *service.AnalyticsService) *AnalyticsV2Handler {
	return &AnalyticsV2Handler{analyticsService: analyticsService}
}

func (h *AnalyticsV2Handler) RecordView(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		ContentID int64  `json:"content_id"`
		UserID    *int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid JSON", 400); return }
	b := make([]byte, 16)
	rand.Read(b)
	eventID := hex.EncodeToString(b)
	viewerKey := "viewer_" + eventID
	if _, err := h.analyticsService.RecordView(r.Context(), eventID, req.ContentID, req.UserID, viewerKey); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "recorded", "event_id": eventID})
}

func (h *AnalyticsV2Handler) Aggregate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	if err := h.analyticsService.AggregateViewCounts(r.Context()); err != nil { writeHandlerError(w, 500, err); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "aggregated"})
}


func int32Ptr(i int32) *int32 { return &i }
