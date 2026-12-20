package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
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
		activeSubscription, err := h.subscriptions.LookupActiveSubscription(r.Context(), userID)
		if err != nil {
			writeHandlerError(w, http.StatusInternalServerError, fmt.Errorf("check live channel subscription: %w", err))
			return
		}
		if activeSubscription == nil {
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
		writeHandlerError(w, http.StatusNotFound, errors.New("This channel has no supported in-app stream. Use an HTTPS HLS stream or a supported embed link."))
		return
	}
	if r.PathValue("view") == "embed" {
		if kind != "embed" {
			writeHandlerError(w, http.StatusNotFound, errors.New("This channel uses the native live player."))
			return
		}
		serveLiveChannelEmbed(w, r, source, channel.Name)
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
		parsed, err := url.Parse(strings.TrimSpace(candidate))
		if err == nil && parsed.Scheme == "https" && parsed.User == nil && parsed.Port() == "" {
			if embed := liveProviderEmbedURL(parsed); embed != "" {
				return embed, "embed"
			}
		}
	}
	return "", ""
}

var liveYouTubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
var liveTwitchChannel = regexp.MustCompile(`^[A-Za-z0-9_]{1,25}$`)
var liveBunnyEmbedPath = regexp.MustCompile(`^/embed/[0-9]+/[A-Fa-f0-9-]{36}/?$`)

func liveProviderEmbedURL(source *url.URL) string {
	host := strings.ToLower(source.Hostname())
	path := strings.Split(strings.Trim(source.Path, "/"), "/")
	q := source.Query()
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be", "youtube-nocookie.com", "www.youtube-nocookie.com":
		var id string
		switch {
		case host == "youtu.be" && len(path) == 1:
			id = path[0]
		case source.Path == "/watch":
			id = q.Get("v")
		case len(path) == 2 && (path[0] == "live" || path[0] == "embed" || path[0] == "shorts"):
			id = path[1]
		}
		if liveYouTubeID.MatchString(id) {
			return "https://www.youtube.com/embed/" + id + "?autoplay=1&playsinline=1"
		}
	case "www.twitch.tv", "twitch.tv", "m.twitch.tv", "player.twitch.tv":
		channel := q.Get("channel")
		if host != "player.twitch.tv" && len(path) == 1 {
			channel = path[0]
		}
		if liveTwitchChannel.MatchString(channel) {
			return "https://player.twitch.tv/?channel=" + strings.ToLower(channel) + "&autoplay=true"
		}
	case "iframe.mediadelivery.net":
		if liveBunnyEmbedPath.MatchString(source.Path) {
			embed := &url.URL{Scheme: "https", Host: host, Path: source.Path}
			params := url.Values{"autoplay": {"true"}}
			for _, key := range []string{"token", "expires"} {
				if value := q.Get(key); value != "" {
					params.Set(key, value)
				}
			}
			embed.RawQuery = params.Encode()
			return embed.String()
		}
	}
	return ""
}

var liveEmbedPage = template.Must(template.New("live").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><meta name="viewport" content="{{.Viewport}}"><title>{{.Name}}</title>
<style>html,body{margin:0;width:100%;height:100%;background:#000}iframe{display:block;width:100%;height:100%;border:0}</style></head>
<body><iframe title="{{.Name}}" src="{{.URL}}" referrerpolicy="strict-origin-when-cross-origin" allow="autoplay; encrypted-media; fullscreen; picture-in-picture" sandbox="allow-scripts allow-same-origin allow-presentation" allowfullscreen></iframe></body></html>`))

func serveLiveChannelEmbed(w http.ResponseWriter, r *http.Request, source, name string) {
	embed, err := url.Parse(source)
	if err != nil {
		writeHandlerError(w, http.StatusNotFound, errors.New("This channel has no compatible embedded player."))
		return
	}
	viewport := "width=device-width, initial-scale=1"
	if embed.Hostname() == "player.twitch.tv" {
		q := embed.Query()
		q.Set("parent", (&url.URL{Host: r.Host}).Hostname())
		embed.RawQuery = q.Encode()
		viewport = "width=400"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-src https://www.youtube.com https://player.twitch.tv https://iframe.mediadelivery.net; frame-ancestors 'none'; base-uri 'none'")
	_ = liveEmbedPage.Execute(w, struct{ Name, URL, Viewport string }{name, embed.String(), viewport})
}
