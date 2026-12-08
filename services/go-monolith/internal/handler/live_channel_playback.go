package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"gorm.io/gorm"
)

func liveChannelOnAir(c *models.LiveChannel) bool {
	if c.IsLive != nil {
		return *c.IsLive
	}
	return strings.EqualFold(strings.TrimSpace(c.Status), "LIVE")
}

func liveChannelAccessType(c *models.LiveChannel) string {
	if c.AccessType == nil {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(*c.AccessType))
}

func liveChannelRequiresSubscription(c *models.LiveChannel) bool {
	switch liveChannelAccessType(c) {
	case "PREMIUM", "SUBSCRIPTION", "SVOD":
		return true
	case "", "FREE", "PUBLIC", "AVOD":
		return c.IsPremium != nil && *c.IsPremium
	default:
		return false
	}
}

func liveChannelPlaybackRestricted(c *models.LiveChannel) bool {
	return restrictedLiveStream(c.IsPremium, c.AccessType) || (c.IsDrmProtected != nil && *c.IsDrmProtected)
}

func (h *LiveChannelHandler) Playback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeHandlerError(w, http.StatusNotFound, errors.New("Live channel not found."))
		return
	}
	channel, err := h.liveChannelService.GetByID(r.Context(), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeHandlerError(w, http.StatusNotFound, errors.New("Live channel not found."))
		return
	}
	if err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}
	if channel == nil || channel.IsActive == nil || !*channel.IsActive || !liveChannelOnAir(channel) {
		writeHandlerError(w, http.StatusNotFound, errors.New("This channel is not on air."))
		return
	}

	if channel.IsDrmProtected != nil && *channel.IsDrmProtected {
		writeHandlerError(w, http.StatusForbidden, errors.New("This channel requires a DRM-enabled live player."))
		return
	}
	requiresSubscription := liveChannelRequiresSubscription(channel)
	if !requiresSubscription && liveChannelPlaybackRestricted(channel) {
		writeHandlerError(w, http.StatusForbidden, errors.New("Playback is unavailable for this channel's access tier."))
		return
	}
	if requiresSubscription {
		claims, authErr := h.tokens.RequestAccessClaims(r)
		if authErr != nil {
			writeHandlerError(w, http.StatusUnauthorized, errors.New("Sign in to watch this live channel."))
			return
		}
		userID, authErr := claims.ParsedUserID()
		if authErr != nil || userID <= 0 {
			writeHandlerError(w, http.StatusUnauthorized, errors.New("Sign in to watch this live channel."))
			return
		}
		if active, _ := h.subscriptions.HasActiveSubscription(r.Context(), userID); !active {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"code": "SUBSCRIPTION_REQUIRED", "message": "Choose an active plan to watch this live channel.",
			})
			return
		}
	}

	source, kind := liveChannelSource(channel)
	if source == "" {
		writeHandlerError(w, http.StatusNotFound, errors.New("This channel has no valid HTTPS stream."))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"streamUrl": source, "kind": kind})
}

func liveChannelSource(channel *models.LiveChannel) (string, string) {
	var candidates []string
	if channel.HlsStreamUrl != nil {
		candidates = append(candidates, *channel.HlsStreamUrl)
	}
	candidates = append(candidates, channel.StreamUrl)
	for _, candidate := range candidates {
		raw := strings.TrimSpace(candidate)
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
			continue
		}
		path := strings.ToLower(parsed.Path)
		switch {
		case strings.HasSuffix(path, ".m3u8"):
			return raw, "hls"
		case strings.HasSuffix(path, ".mp4") || strings.HasSuffix(path, ".webm"):
			return raw, "video"
		}
	}
	for _, candidate := range candidates {
		raw := strings.TrimSpace(candidate)
		parsed, err := url.Parse(raw)
		if err == nil && parsed.Scheme == "https" && parsed.Hostname() != "" && parsed.User == nil {
			return raw, "external"
		}
	}
	return "", ""
}
