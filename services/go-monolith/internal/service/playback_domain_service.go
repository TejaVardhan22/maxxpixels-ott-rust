package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"github.com/maxxpixels/go-monolith/pkg/dashboardevents"
	"gorm.io/gorm"
)

// PlaybackDomainService orchestrates playback authorization, ad stitching, sessions, view counts, and watch history.
type PlaybackDomainService struct {
	repo          repositories.PlaybackAdminRepository
	adsService    *AdsDomainService
	redis         *cache.Store
	bunnyHost     string
	bunnyTokenKey string
	mediaOrigin   string
	ssaiPrefix    string
	portalPolicy  func(context.Context) SecurityPolicy
	viewEvents    *dashboardevents.Store
	viewKeySecret []byte
}

// NewPlaybackDomainService creates a PlaybackDomainService.
func NewPlaybackDomainService(
	repo repositories.PlaybackAdminRepository,
	adsService *AdsDomainService,
	redis *cache.Store,
) *PlaybackDomainService {
	return &PlaybackDomainService{repo: repo, adsService: adsService, redis: redis}
}

func (s *PlaybackDomainService) ConfigureBunnySigning(host, key, mediaOrigin string) {
	s.bunnyHost = strings.TrimSpace(host)
	s.bunnyTokenKey = strings.TrimSpace(key)
	s.mediaOrigin = strings.TrimRight(strings.TrimSpace(mediaOrigin), "/")
}

func (s *PlaybackDomainService) SetPortalPolicy(policy func(context.Context) SecurityPolicy) {
	s.portalPolicy = policy
}

func (s *PlaybackDomainService) SetViewEvents(store *dashboardevents.Store, secret string) {
	s.viewEvents = store
	s.viewKeySecret = []byte(secret)
}

func (s *PlaybackDomainService) incrementContentViewDeduped(ctx context.Context, contentID, uid int64, deviceID, clientIP string) bool {
	if contentID <= 0 || s.repo == nil {
		return false
	}
	viewerKey := ""
	if uid > 0 {
		viewerKey = fmt.Sprintf("u:%d", uid)
	} else if strings.TrimSpace(deviceID) != "" {
		viewerKey = "d:" + strings.TrimSpace(deviceID)
	} else {
		viewerKey = "ip:" + clientIP
	}
	if s.viewEvents != nil {
		viewCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 200*time.Millisecond)
		defer cancel()
		mac := hmac.New(sha256.New, s.viewKeySecret)
		mac.Write([]byte(viewerKey))
		viewer := hex.EncodeToString(mac.Sum(nil)[:16])
		queued, err := s.viewEvents.RecordPlayback(viewCtx, contentID, uid, viewer, time.Now().UTC())
		if err != nil {
			slog.Warn("unable to queue playback view", "content_id", contentID, "error", err)
			return false
		}
		return queued
	}
	if s.redis != nil {
		dedupKey := fmt.Sprintf("view:dedup:%d:%s", contentID, viewerKey)
		ok, err := s.redis.SetNX(ctx, dedupKey, "1", 15*time.Minute)
		if err == nil {
			if !ok {
				return false
			}
			if _, herr := s.redis.HIncrBy(ctx, "views:buffer", strconv.FormatInt(contentID, 10), 1); herr == nil {
				return true
			}
		}
	}
	_ = s.repo.DirectIncrementViewCount(ctx, contentID)
	return true
}

func (s *PlaybackDomainService) upsertWatchHistory(ctx context.Context, uid, contentID, episodeID, posSecs, durSecs int64) {
	if uid <= 0 || contentID <= 0 || s.repo == nil {
		return
	}
	pid := s.repo.ResolveDefaultProfileID(ctx, uid)
	var pct float64
	if durSecs > 0 && posSecs > 0 {
		pct = math.Min(100, math.Round((float64(posSecs)*10000.0/float64(durSecs)))/100.0)
	}
	completed := pct >= 90.0
	if err := s.repo.UpsertWatchHistory(ctx, uid, pid, contentID, episodeID, posSecs, durSecs, pct, completed, time.Now().UTC()); err != nil {
		slog.Warn("watch history sync failed", "content_id", contentID, "episode_id", episodeID, "error", err)
	}
}

// ResolveContentIDBySlug looks up a content ID by slug.
func (s *PlaybackDomainService) ResolveContentIDBySlug(ctx context.Context, slug string) int64 {
	if strings.TrimSpace(slug) == "" || s.repo == nil {
		return 0
	}
	row, err := s.repo.GetContentBySlug(ctx, strings.TrimSpace(slug))
	if err != nil || row == nil {
		return 0
	}
	return repository.ToInt64(row["id"])
}

// GetTrailer returns public trailer metadata and URL for a content item.
func (s *PlaybackDomainService) GetTrailer(ctx context.Context, contentID int64) (map[string]interface{}, error) {
	if contentID <= 0 {
		return nil, BadRequestErr("contentId required")
	}
	content, err := s.repo.GetContentForPlayback(ctx, contentID)
	if err != nil {
		return nil, NewServiceJSONError(404, map[string]interface{}{"error": "Content not found", "message": "Content not found"})
	}
	cn := repository.NormalizeRow(content)
	trailerURL := strings.TrimSpace(fmt.Sprintf("%v", repository.FirstNonNil(cn["trailerUrl"], cn["trailer_url"])))
	if trailerURL == "<nil>" {
		trailerURL = ""
	}
	if trailerURL == "" {
		if mvRow, mErr := s.repo.GetMoviePlaybackRow(ctx, contentID); mErr == nil && mvRow != nil {
			if t := strings.TrimSpace(fmt.Sprintf("%v", mvRow["trailer_url"])); t != "" && t != "<nil>" {
				trailerURL = t
			}
		}
	}
	trailerType := "external"
	lowerT := strings.ToLower(trailerURL)
	if strings.Contains(lowerT, ".m3u8") {
		trailerType = "hls"
	} else if strings.Contains(lowerT, "youtube.com") || strings.Contains(lowerT, "youtu.be") {
		trailerType = "youtube"
	}
	payload := map[string]interface{}{
		"id":           contentID,
		"content_id":   contentID,
		"contentId":    contentID,
		"title":        cn["title"],
		"trailer_url":  trailerURL,
		"trailerUrl":   trailerURL,
		"trailer_type": trailerType,
		"trailerType":  trailerType,
		"poster_url":   cn["posterUrl"],
		"posterUrl":    cn["posterUrl"],
	}
	return map[string]interface{}{
		"status":       200,
		"id":           contentID,
		"content_id":   contentID,
		"contentId":    contentID,
		"title":        cn["title"],
		"trailer_url":  trailerURL,
		"trailerUrl":   trailerURL,
		"trailer_type": trailerType,
		"trailerType":  trailerType,
		"poster_url":   cn["posterUrl"],
		"posterUrl":    cn["posterUrl"],
		"data":         payload,
		"result":       payload,
	}, nil
}

// PlayVideo authorizes playback and creates the session and playback URL.
func (s *PlaybackDomainService) PlayVideo(ctx context.Context, uid, contentID, episodeID int64, deviceType, clientIP string, body map[string]interface{}) (map[string]interface{}, error) {
	return s.playVideo(ctx, uid, contentID, episodeID, deviceType, clientIP, body, false)
}

func (s *PlaybackDomainService) PlayStreamManifest(ctx context.Context, uid, contentID, episodeID int64, deviceType, clientIP string, skipAds bool) (map[string]interface{}, error) {
	return s.playVideo(ctx, uid, contentID, episodeID, deviceType, clientIP, nil, skipAds)
}

func (s *PlaybackDomainService) playVideo(ctx context.Context, uid, contentID, episodeID int64, deviceType, clientIP string, body map[string]interface{}, skipAds bool) (map[string]interface{}, error) {
	if contentID == 0 {
		return nil, BadRequestErr("video_id or contentId required")
	}
	content, err := s.repo.GetContentForPlayback(ctx, contentID)
	// Older clients can submit a stale card ID alongside the canonical title slug.
	if errors.Is(err, gorm.ErrRecordNotFound) {
		slug, _ := body["slug"].(string)
		slug = strings.TrimSpace(slug)
		if slug != "" && slug != strconv.FormatInt(contentID, 10) {
			content, err = s.repo.GetContentBySlug(ctx, slug)
			if err == nil {
				contentID = repository.ToInt64(content["id"])
				if contentID <= 0 {
					return nil, fmt.Errorf("playback slug lookup returned an invalid content ID")
				}
			}
		}
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		slog.Info("playback content lookup found no title", "content_id", contentID, "platform", deviceType)
		return nil, NotFoundErr("Content not found")
	}
	if err != nil {
		return nil, fmt.Errorf("look up playback content %d: %w", contentID, err)
	}
	cn := repository.NormalizeRow(content)
	isTrailer := false
	if v, ok := body["isTrailer"].(bool); ok {
		isTrailer = v
	}
	if v, ok := body["is_trailer"].(bool); ok {
		isTrailer = v
	}

	mode := strings.ToUpper(strings.TrimSpace(repository.StrVal(cn, "monetization")))
	if mode == "" {
		mode = strings.ToUpper(strings.TrimSpace(repository.StrVal(cn, "accessType")))
	}
	if mode == "FREE" {
		mode = "AVOD"
	}
	if mode == "" {
		if b, ok := cn["isPremium"].(bool); ok && b {
			mode = "SVOD"
		} else {
			mode = "AVOD"
		}
	}

	claims, signed := auth.FromContext(ctx)
	isAdmin := false
	if uid > 0 && signed && claims.IsAdmin() && s.portalPolicy != nil {
		policy := s.portalPolicy(ctx)
		portalVerified := claims.LoginMethod == auth.PortalAdminTOTP
		isAdmin = portalVerified && IsIPAllowedByCIDR(clientIP, policy.AllowedIPCIDRBlocks) && s.repo.IsAdminUser(ctx, uid)
	}
	if !isAdmin && !strings.EqualFold(fmt.Sprint(cn["status"]), "PUBLISHED") {
		slog.Info("playback content is not published", "content_id", contentID, "platform", deviceType)
		return nil, NotFoundErr("Content not found")
	}
	var episode map[string]interface{}
	if !isTrailer && episodeID > 0 {
		episode, err = s.repo.GetEpisodeForPlayback(ctx, contentID, episodeID)
		if err != nil || episode == nil {
			return nil, NotFoundErr("Episode not found")
		}
		episode = repository.NormalizeRow(episode)
		if mode == "AVOD" {
			accessType, _ := episode["accessType"].(string)
			premium, _ := episode["isPremium"].(bool)
			if strings.EqualFold(accessType, "TVOD") {
				mode = "TVOD"
			} else if premium || strings.EqualFold(accessType, "SVOD") || strings.EqualFold(accessType, "PREMIUM") {
				mode = "SVOD"
			}
		}
	}

	if !isTrailer && mode != "AVOD" {
		if uid <= 0 {
			return nil, NewServiceJSONError(401, map[string]interface{}{"error": "Authentication required", "message": "Authentication and active subscription required to watch content"})
		}
		if !isAdmin {
			if mode == "TVOD" {
				var active bool
				var err error
				if episodeID > 0 {
					active, err = s.repo.HasActiveEpisodeTVODPurchase(ctx, uid, contentID, episodeID)
				} else {
					active, err = s.repo.HasActiveTVODPurchase(ctx, uid, contentID)
				}
				if err != nil {
					return nil, fmt.Errorf("check active TVOD rental: %w", err)
				}
				if !active {
					return nil, NewServiceJSONError(403, map[string]interface{}{"error": "TVOD rental required", "code": "TVOD_RENTAL_REQUIRED", "message": "Rent this title to continue watching."})
				}
			} else {
				activeSub, err := s.repo.LookupActiveSubscription(ctx, uid)
				if err != nil {
					return nil, fmt.Errorf("check playback subscription: %w", err)
				}
				if activeSub == nil {
					return nil, NewServiceJSONError(403, map[string]interface{}{"error": "Subscription required", "code": "SUBSCRIPTION_REQUIRED", "message": "Choose an active subscription plan to continue watching."})
				}
			}
		}
	}

	deviceID := ""
	for _, k := range []string{"deviceId", "device_id"} {
		if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
			deviceID = strings.TrimSpace(v)
			break
		}
	}
	if signed && claims.DeviceID != "" {
		deviceID = claims.DeviceID
	} else if !isTrailer && uid > 0 && !isAdmin && strings.EqualFold(os.Getenv("REQUIRE_DEVICE_BOUND_PLAYBACK"), "true") {
		return nil, UnauthorizedErr("Sign in on this device to start playback")
	}
	if !isTrailer && uid > 0 && !isAdmin {
		if deviceID != "" && s.repo.IsUserDeviceRevoked(ctx, uid, deviceID) {
			return nil, NewServiceJSONError(403, map[string]interface{}{
				"error":   "Device revoked",
				"code":    "DEVICE_REVOKED",
				"message": "This device has been logged out. Please sign in again.",
			})
		}
	}

	streamURL := ""
	durSecs := repository.ToInt64(cn["durationSeconds"])
	if isTrailer {
		streamURL = strings.TrimSpace(fmt.Sprintf("%v", cn["trailerUrl"]))
	}
	if streamURL == "<nil>" {
		streamURL = ""
	}
	if episode != nil {
		if epDur := repository.ToInt64(episode["durationSeconds"]); epDur > 0 {
			durSecs = epDur
		}
		for _, k := range []string{"hlsUrl", "streamUrl", "videoUrl", "masterPlaylistUrl", "playbackManifestUrl", "hls_url", "stream_url", "video_url", "master_playlist_url"} {
			if v, ok := episode[k].(string); ok && strings.TrimSpace(v) != "" {
				streamURL = strings.TrimSpace(v)
				break
			}
		}
		if streamURL == "" {
			for _, k := range []string{"bunnyVideoGuid", "bunny_video_guid", "videoAssetId", "video_asset_id"} {
				if v, ok := episode[k].(string); ok && strings.TrimSpace(v) != "" {
					guid := strings.TrimSpace(v)
					if cdn := strings.TrimRight(strings.TrimSpace(os.Getenv("BUNNY_STREAM_CDN_HOSTNAME")), "/"); cdn != "" {
						streamURL = fmt.Sprintf("https://%s/%s/playlist.m3u8", cdn, guid)
					}
					break
				}
			}
		}
	}
	if streamURL == "" && (isTrailer || episode != nil) {
		return nil, NotFoundErr("Stream URL not available")
	}
	if streamURL == "" {
		for _, k := range []string{"hlsUrl", "streamUrl", "videoUrl", "videoAssetId", "masterPlaylistUrl", "playbackManifestUrl"} {
			if v, ok := cn[k].(string); ok && strings.TrimSpace(v) != "" {
				streamURL = strings.TrimSpace(v)
				break
			}
		}
	}
	if streamURL == "" {
		for _, k := range []string{"hls_url", "stream_url", "video_url", "video_asset_id", "master_playlist_url", "playback_manifest_url"} {
			if v, ok := content[k].(string); ok && strings.TrimSpace(v) != "" {
				streamURL = strings.TrimSpace(v)
				break
			}
		}
	}
	if streamURL == "" && !isTrailer {
		if mvRow, mErr := s.repo.GetMoviePlaybackRow(ctx, contentID); mErr == nil && mvRow != nil {
			for _, k := range []string{"hls_url", "stream_url", "video_url", "master_playlist_url"} {
				if v, ok := mvRow[k].(string); ok && strings.TrimSpace(v) != "" {
					streamURL = strings.TrimSpace(v)
					break
				}
			}
			if streamURL == "" {
				for _, k := range []string{"bunny_video_guid", "video_asset_id"} {
					if v, ok := mvRow[k].(string); ok && strings.TrimSpace(v) != "" {
						guid := strings.TrimSpace(v)
						if cdn := strings.TrimRight(strings.TrimSpace(os.Getenv("BUNNY_STREAM_CDN_HOSTNAME")), "/"); cdn != "" {
							streamURL = fmt.Sprintf("https://%s/%s/playlist.m3u8", cdn, guid)
						}
						break
					}
				}
			}
		}
	}

	const playbackTTL = 4 * time.Hour
	sessionID := "sess_" + rand.Text()
	expiry := time.Now().Add(playbackTTL)
	originalURL := streamURL
	protected := !isTrailer && uid > 0 && mode != "AVOD"
	if protected {
		streamURL, err = s.protectedPlaybackURL(originalURL, sessionID, uid, playbackTTL, isAdmin)
	} else {
		streamURL, err = signBunnyPlayback(originalURL, s.bunnyHost, s.bunnyTokenKey, expiry)
	}
	if err != nil {
		return nil, NewServiceErrorWithCause(502, "Unable to prepare the playback URL", err)
	}

	resumePos := int64(0)
	if streamURL != "" && !isTrailer {
		now := time.Now().UTC()
		pid := s.repo.ResolveDefaultProfileID(ctx, uid)
		sessRow := map[string]interface{}{
			"session_id": sessionID, "session_token": sessionID, "content_id": contentID,
			"device_id": repository.NilIfEmpty(deviceID), "device_type": deviceType, "ip_address": repository.NilIfEmpty(clientIP),
			"started_at": now, "last_heartbeat": now, "last_heartbeat_at": now,
			"current_position_seconds": 0, "total_duration_seconds": durSecs,
			"status": "ACTIVE", "is_active": true, "created_at": now, "updated_at": now,
		}
		if uid > 0 {
			sessRow["user_id"] = uid
		}
		if pid > 0 {
			sessRow["profile_id"] = pid
		}
		if episodeID > 0 {
			sessRow["episode_id"] = episodeID
		}
		if uid > 0 {
			maxStreams, planName := 0, ""
			if !isAdmin {
				plan := s.repo.GetUserActivePlanLimits(ctx, uid)
				maxStreams, planName = max(1, plan.MaxConcurrentStreams), strings.TrimSpace(plan.Name)
				if planName == "" {
					planName = "AVOD"
				}
			}
			active, reserved, err := s.repo.ReservePlaybackSession(ctx, uid, deviceID, maxStreams, sessRow, now)
			if err != nil {
				return nil, fmt.Errorf("reserve playback session: %w", err)
			}
			if reserved == "" {
				return nil, NewServiceJSONError(409, map[string]interface{}{
					"error": "Concurrent stream limit reached", "code": "CONCURRENT_STREAM_LIMIT_REACHED",
					"message":              fmt.Sprintf("Your %s plan allows %d concurrent stream(s). Stop playback on another screen to watch here.", planName, maxStreams),
					"maxConcurrentStreams": maxStreams, "activeConcurrentStreams": active, "planName": planName,
				})
			}
			if protected && reserved != sessionID {
				streamURL, err = s.protectedPlaybackURL(originalURL, reserved, uid, playbackTTL, isAdmin)
				if err != nil {
					return nil, NewServiceErrorWithCause(502, "Unable to prepare the playback URL", err)
				}
			}
			sessionID = reserved
			resumePos = s.repo.GetWatchHistoryResumePosition(ctx, uid, contentID, episodeID)
		} else {
			_ = s.repo.CreatePlaybackSession(ctx, sessRow)
		}
		s.incrementContentViewDeduped(ctx, contentID, uid, deviceID, clientIP)
	}

	adQueue := emptyAdQueue()
	var firstVast interface{}
	adsEnabled := false
	stitchedURL := ""
	if !isTrailer && !skipAds && mode == "AVOD" && resumePos == 0 {
		stitchedURL = s.stitchedPlaybackURL(ctx, originalURL, sessionID, durSecs, playbackTTL)
	}
	if stitchedURL != "" {
		streamURL = stitchedURL
	} else if !isTrailer && !skipAds && adSupportedPlayback(mode) && s.adsService != nil {
		langCode, _ := cn["originalLanguageCode"].(string)
		cType, _ := cn["contentType"].(string)
		adQueue, firstVast, adsEnabled = s.adsService.BuildAdQueue(ctx, contentID, deviceType, langCode, cType)
	}
	showAds := !isTrailer && adSupportedPlayback(mode) && adsEnabled

	return map[string]interface{}{
		"data": map[string]interface{}{
			"authorized": streamURL != "",
			"contentId":  contentID, "content_id": contentID, "video_id": contentID, "episodeId": episodeID, "episode_id": episodeID,
			"sessionId": sessionID, "session_id": sessionID, "session_token": sessionID, "sessionToken": sessionID,
			"stream_url": streamURL, "streamUrl": streamURL, "hls_url": streamURL, "hlsUrl": streamURL,
			"master_playlist_url": streamURL, "manifestUrl": streamURL,
			"is_premium": mode == "SVOD" || mode == "TVOD", "isPremium": mode == "SVOD" || mode == "TVOD",
			"quality": repository.ToInt64(body["quality"]), "expires_in": int(playbackTTL.Seconds()),
			"show_ads": showAds, "showAds": showAds,
			"server_side_ads": stitchedURL != "",
			"vast_tag_url":    firstVast, "vastTagUrl": firstVast,
			"vast_tag_urls": adQueue["vast_tag_urls"], "vastTagUrls": adQueue["vast_tag_urls"],
			"ads":     map[string]interface{}{"enabled": adsEnabled, "queue": adQueue},
			"adQueue": adQueue, "ad_queue": adQueue,
			"subtitles": []interface{}{}, "resume_position_seconds": resumePos, "duration_seconds": durSecs,
		},
		"status": "ok",
	}, nil
}

// Heartbeat updates playback session heartbeat and watch history position.
func (s *PlaybackDomainService) Heartbeat(ctx context.Context, uid int64, body map[string]interface{}) (map[string]interface{}, error) {
	sessionTok := ""
	for _, k := range []string{"sessionToken", "session_token", "sessionId", "session_id"} {
		if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
			sessionTok = strings.TrimSpace(v)
			break
		}
	}
	contentID := repository.ToInt64(repository.FirstNonNil(body["contentId"], body["content_id"], body["video_id"], body["videoId"]))
	episodeID := repository.ToInt64(repository.FirstNonNil(body["episodeId"], body["episode_id"]))
	posSecs := repository.ToInt64(repository.FirstNonNil(body["currentPositionSeconds"], body["positionSeconds"], body["position_seconds"], body["progressSeconds"], body["progress_seconds"], body["position"]))
	durSecs := repository.ToInt64(repository.FirstNonNil(body["totalDurationSeconds"], body["durationSeconds"], body["duration_seconds"], body["duration"]))
	now := time.Now().UTC()
	saveProgress := durSecs > 0 && posSecs > 0

	if sessionTok != "" {
		sessUID, sessDevID, sessActive, sessEpisodeID, sessDuration := s.repo.GetPlaybackSessionMeta(ctx, sessionTok)
		if sessUID != uid {
			return nil, NotFoundErr("Playback session not found")
		}
		if (uid > 0 && sessDevID != "" && s.repo.IsUserDeviceRevoked(ctx, uid, sessDevID)) || (sessUID > 0 && !sessActive) {
			_, _ = s.repo.UpdatePlaybackSession(ctx, uid, sessionTok, map[string]interface{}{
				"status": "STOPPED", "is_active": false, "updated_at": now,
			})
			return map[string]interface{}{"status": "revoked", "active": false, "code": "DEVICE_REVOKED"}, nil
		}
		episodeID = sessEpisodeID
		if durSecs <= 0 {
			durSecs = sessDuration
		}
		claims, signed := auth.FromContext(ctx)
		adminPreview := uid > 0 && signed && claims.IsAdmin() && claims.LoginMethod == auth.PortalAdminTOTP && s.repo.IsAdminUser(ctx, uid)
		if !adminPreview {
			denial, err := s.repo.PlaybackEntitlementDenial(ctx, sessionTok, uid)
			if err != nil {
				return nil, fmt.Errorf("check playback entitlement: %w", err)
			}
			if denial != "" {
				_, _ = s.repo.UpdatePlaybackSession(ctx, uid, sessionTok, map[string]interface{}{
					"status": "STOPPED", "is_active": false, "updated_at": now,
				})
				return map[string]interface{}{"status": "revoked", "active": false, "code": "PLAYBACK_ACCESS_EXPIRED", "reason": denial, "message": "Your playback access has expired."}, nil
			}
		}
		foundCID, err := s.repo.UpdatePlaybackSession(ctx, uid, sessionTok, map[string]interface{}{
			"last_heartbeat": now, "last_heartbeat_at": now,
			"current_position_seconds": posSecs, "total_duration_seconds": durSecs,
			"status": "ACTIVE", "is_active": true, "updated_at": now,
		})
		if err != nil {
			return nil, NotFoundErr("Playback session not found")
		}
		contentID = foundCID
	}
	if uid > 0 && contentID > 0 && durSecs > 0 && saveProgress {
		s.upsertWatchHistory(ctx, uid, contentID, episodeID, posSecs, durSecs)
	}
	return map[string]interface{}{"status": "ok", "positionSeconds": posSecs}, nil
}

// StopPlayback marks a playback session STOPPED and saves final watch position.
func (s *PlaybackDomainService) StopPlayback(ctx context.Context, uid int64, body map[string]interface{}) (map[string]interface{}, error) {
	sessionTok := ""
	for _, k := range []string{"sessionToken", "session_token", "sessionId", "session_id"} {
		if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
			sessionTok = strings.TrimSpace(v)
			break
		}
	}
	contentID := repository.ToInt64(repository.FirstNonNil(body["contentId"], body["content_id"], body["video_id"], body["videoId"]))
	episodeID := repository.ToInt64(repository.FirstNonNil(body["episodeId"], body["episode_id"]))
	posSecs := repository.ToInt64(repository.FirstNonNil(body["positionSeconds"], body["currentPositionSeconds"], body["position_seconds"], body["position"]))
	durSecs := repository.ToInt64(repository.FirstNonNil(body["durationSeconds"], body["totalDurationSeconds"], body["duration_seconds"], body["duration"]))
	now := time.Now().UTC()
	saveProgress := durSecs > 0

	if sessionTok != "" {
		sessUID, _, sessActive, sessEpisodeID, sessDuration := s.repo.GetPlaybackSessionMeta(ctx, sessionTok)
		if sessUID != uid || !sessActive {
			return map[string]interface{}{"status": "stopped"}, nil
		}
		episodeID = sessEpisodeID
		if durSecs <= 0 {
			durSecs = sessDuration
		}
		foundCID, err := s.repo.UpdatePlaybackSession(ctx, uid, sessionTok, map[string]interface{}{
			"last_heartbeat": now, "last_heartbeat_at": now,
			"current_position_seconds": posSecs,
			"total_duration_seconds":   durSecs,
			"status":                   "STOPPED", "is_active": false, "updated_at": now,
		})
		if err != nil {
			return nil, NotFoundErr("Playback session not found")
		}
		contentID = foundCID
	}
	if uid > 0 && contentID > 0 && durSecs > 0 && saveProgress {
		s.upsertWatchHistory(ctx, uid, contentID, episodeID, posSecs, durSecs)
	}
	return map[string]interface{}{"status": "stopped"}, nil
}

// UpdateWatchHistory records watch progress and increments deduped views.
func (s *PlaybackDomainService) UpdateWatchHistory(ctx context.Context, uid, pathID int64, clientIP string, body map[string]interface{}) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	contentID := repository.ToInt64(repository.FirstNonNil(body["contentId"], body["content_id"], body["videoId"], body["video_id"]))
	if contentID == 0 {
		contentID = pathID
	}
	episodeID := repository.ToInt64(repository.FirstNonNil(body["episodeId"], body["episode_id"]))
	posSecs := repository.ToInt64(repository.FirstNonNil(body["positionSeconds"], body["position_seconds"], body["progressSeconds"], body["progress_seconds"], body["watchedSeconds"], body["watched_seconds"], body["stop_time"], body["stopTime"], body["position"]))
	durSecs := repository.ToInt64(repository.FirstNonNil(body["durationSeconds"], body["duration_seconds"], body["totalDurationSeconds"], body["video_duration"], body["videoDuration"], body["duration"]))
	if contentID > 0 {
		s.incrementContentViewDeduped(ctx, contentID, uid, "", clientIP)
		s.upsertWatchHistory(ctx, uid, contentID, episodeID, posSecs, durSecs)
	}
	return map[string]interface{}{"status": "ok", "contentId": contentID, "positionSeconds": posSecs}, nil
}

// DeleteWatchHistory removes a watch history item for the user.
func (s *PlaybackDomainService) DeleteWatchHistory(ctx context.Context, uid, contentID int64) error {
	if uid <= 0 {
		return UnauthorizedErr("unauthorized")
	}
	if contentID <= 0 {
		return BadRequestErr("contentId required")
	}
	return s.repo.DeleteWatchHistory(ctx, uid, contentID)
}

// ContinueWatching returns incomplete watch history items for the user.
func (s *PlaybackDomainService) ContinueWatching(ctx context.Context, uid int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, err := s.repo.ListContinueWatching(ctx, uid)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"result": rows, "data": rows, "watch_history": rows}, nil
}

// ListWatchlist returns the authenticated user's saved watchlist items joined with content details.
func (s *PlaybackDomainService) ListWatchlist(ctx context.Context, uid int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	rows, err := s.repo.ListWatchlist(ctx, uid)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"status": 200, "data": rows, "result": rows, "watchlist": rows, "items": rows}, nil
}

// AddToWatchlist saves a content item to the user's watchlist idempotently.
func (s *PlaybackDomainService) AddToWatchlist(ctx context.Context, uid, contentID int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	if contentID <= 0 {
		return nil, BadRequestErr("contentId is required")
	}
	pid := s.repo.ResolveDefaultProfileID(ctx, uid)
	if err := s.repo.AddToWatchlist(ctx, uid, pid, contentID, time.Now().UTC()); err != nil {
		return nil, err
	}
	return map[string]interface{}{"status": 200, "added": true, "inWatchlist": true, "contentId": contentID}, nil
}

// RemoveFromWatchlist removes a content item from the user's watchlist.
func (s *PlaybackDomainService) RemoveFromWatchlist(ctx context.Context, uid, contentID int64) (map[string]interface{}, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("unauthorized")
	}
	if contentID <= 0 {
		return nil, BadRequestErr("contentId is required")
	}
	if err := s.repo.RemoveFromWatchlist(ctx, uid, contentID); err != nil {
		return nil, err
	}
	return map[string]interface{}{"status": 200, "removed": true, "inWatchlist": false, "contentId": contentID}, nil
}
