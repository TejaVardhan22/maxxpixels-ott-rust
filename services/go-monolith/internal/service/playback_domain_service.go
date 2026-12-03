package service

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/cache"
)

// PlaybackDomainService orchestrates playback authorization, ad stitching, sessions, view counts, and watch history.
type PlaybackDomainService struct {
	repo       repositories.PlaybackAdminRepository
	adsService *AdsDomainService
	redis      *cache.Store
}

// NewPlaybackDomainService creates a PlaybackDomainService.
func NewPlaybackDomainService(
	repo repositories.PlaybackAdminRepository,
	adsService *AdsDomainService,
	redis *cache.Store,
) *PlaybackDomainService {
	return &PlaybackDomainService{repo: repo, adsService: adsService, redis: redis}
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
	_ = s.repo.UpsertWatchHistory(ctx, uid, pid, contentID, episodeID, posSecs, durSecs, pct, completed, time.Now().UTC())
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

// PlayVideo authorizes content playback, resolves HLS URL, starts playback session, and stitches VAST/SSAI ads.
func (s *PlaybackDomainService) PlayVideo(ctx context.Context, uid, contentID, episodeID int64, deviceType, clientIP string, body map[string]interface{}) (map[string]interface{}, error) {
	if contentID == 0 {
		return nil, BadRequestErr("video_id or contentId required")
	}
	content, err := s.repo.GetContentForPlayback(ctx, contentID)
	if err != nil {
		return nil, NewServiceJSONError(404, map[string]interface{}{"error": "Content not found", "message": "Content not found"})
	}
	cn := repository.NormalizeRow(content)
	isTrailer := false
	if v, ok := body["isTrailer"].(bool); ok {
		isTrailer = v
	}
	if v, ok := body["is_trailer"].(bool); ok {
		isTrailer = v
	}

	mode := strings.ToUpper(fmt.Sprintf("%v", repository.FirstNonNil(cn["monetization"], cn["accessType"])))
	if mode == "<NIL>" || mode == "" {
		if b, ok := cn["isPremium"].(bool); ok && b {
			mode = "SVOD"
		} else {
			mode = "AVOD"
		}
	}

	isAdmin := uid > 0 && s.repo.IsAdminUser(ctx, uid)
	if !isTrailer && mode != "AVOD" && mode != "FREE" {
		if uid <= 0 {
			return nil, NewServiceJSONError(401, map[string]interface{}{"error": "Authentication required", "message": "Authentication and active subscription required to watch content"})
		}
		if !isAdmin {
			if mode == "TVOD" {
				if !s.repo.HasActiveTVODPurchase(ctx, uid, contentID) {
					return nil, NewServiceJSONError(403, map[string]interface{}{"error": "TVOD rental required", "message": "Rental or purchase required for this content"})
				}
			} else {
				hasSub, _ := s.repo.HasActiveSubscription(ctx, uid)
				if !hasSub {
					return nil, NewServiceJSONError(403, map[string]interface{}{"error": "Subscription required", "message": "An active subscription is required to watch this content"})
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
	if !isTrailer && uid > 0 && !isAdmin {
		if deviceID != "" && s.repo.IsUserDeviceRevoked(ctx, uid, deviceID) {
			return nil, NewServiceJSONError(403, map[string]interface{}{
				"error":   "Device revoked",
				"code":    "DEVICE_REVOKED",
				"message": "This device has been logged out. Please sign in again.",
			})
		}
		plan := s.repo.GetUserActivePlanLimits(ctx, uid)
		maxStreams := plan.MaxConcurrentStreams
		if maxStreams <= 0 {
			maxStreams = 1
		}
		activeOthers, cntErr := s.repo.CountActivePlaybackSessions(ctx, uid, deviceID, 3*time.Minute)
		if cntErr == nil && activeOthers >= int64(maxStreams) {
			planName := plan.Name
			if strings.TrimSpace(planName) == "" {
				planName = "Free"
			}
			return nil, NewServiceJSONError(409, map[string]interface{}{
				"error":                   "Concurrent stream limit reached",
				"code":                    "CONCURRENT_STREAM_LIMIT_REACHED",
				"message":                 fmt.Sprintf("Your %s plan allows %d concurrent stream(s). Stop playback on another screen to watch here.", planName, maxStreams),
				"maxConcurrentStreams":    maxStreams,
				"activeConcurrentStreams": activeOthers,
				"planName":                planName,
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
	if streamURL == "" && !isTrailer && episodeID > 0 {
		if epRow, epErr := s.repo.GetEpisodeForPlayback(ctx, episodeID); epErr == nil && epRow != nil {
			epNorm := repository.NormalizeRow(epRow)
			if epDur := repository.ToInt64(epNorm["durationSeconds"]); epDur > 0 {
				durSecs = epDur
			}
			for _, k := range []string{"hlsUrl", "streamUrl", "videoUrl", "masterPlaylistUrl", "playbackManifestUrl", "hls_url", "stream_url", "video_url", "master_playlist_url"} {
				if v, ok := epNorm[k].(string); ok && strings.TrimSpace(v) != "" {
					streamURL = strings.TrimSpace(v)
					break
				}
			}
			if streamURL == "" {
				for _, k := range []string{"bunnyVideoGuid", "bunny_video_guid", "videoAssetId", "video_asset_id"} {
					if v, ok := epNorm[k].(string); ok && strings.TrimSpace(v) != "" {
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

	sessionID := fmt.Sprintf("sess_%d_%d", time.Now().UnixMilli(), time.Now().UnixNano()%1000000)
	resumePos := int64(0)
	if streamURL != "" && !isTrailer {
		s.incrementContentViewDeduped(ctx, contentID, uid, deviceID, clientIP)

		now := time.Now().UTC()
		if uid > 0 && deviceID != "" {
			_ = s.repo.DeactivateDevicePlaybackSessions(ctx, uid, deviceID, now)
		}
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
		_ = s.repo.CreatePlaybackSession(ctx, sessRow)

		if uid > 0 {
			resumePos = s.repo.GetWatchHistoryResumePosition(ctx, uid, contentID)
			s.upsertWatchHistory(ctx, uid, contentID, episodeID, resumePos, durSecs)
		}
	}

	var adQueue map[string]interface{}
	var firstVast interface{}
	adsEnabled := false
	if !isTrailer && s.adsService != nil {
		langCode, _ := cn["originalLanguageCode"].(string)
		cType, _ := cn["contentType"].(string)
		adQueue, firstVast, adsEnabled = s.adsService.BuildAdQueue(ctx, contentID, deviceType, langCode, cType)
	}
	showAds := adsEnabled || mode == "AVOD"

	return map[string]interface{}{
		"data": map[string]interface{}{
			"authorized": streamURL != "",
			"contentId": contentID, "content_id": contentID, "video_id": contentID,
			"sessionId": sessionID, "session_id": sessionID, "session_token": sessionID, "sessionToken": sessionID,
			"stream_url": streamURL, "streamUrl": streamURL, "hls_url": streamURL, "hlsUrl": streamURL,
			"master_playlist_url": streamURL, "manifestUrl": streamURL,
			"is_premium": mode == "SVOD" || mode == "TVOD", "isPremium": mode == "SVOD" || mode == "TVOD",
			"quality": repository.ToInt64(body["quality"]), "expires_in": 14400,
			"show_ads": showAds, "showAds": showAds,
			"vast_tag_url": firstVast, "vastTagUrl": firstVast,
			"ads": map[string]interface{}{"enabled": adsEnabled, "queue": adQueue},
			"adQueue": adQueue, "ad_queue": adQueue,
			"subtitles": []interface{}{}, "resume_position_seconds": resumePos, "duration_seconds": durSecs,
		},
		"status": "ok",
	}, nil
}

// Heartbeat updates playback session heartbeat and watch history position.
func (s *PlaybackDomainService) Heartbeat(ctx context.Context, uid int64, body map[string]interface{}) map[string]interface{} {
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

	if sessionTok != "" {
		sessUID, sessDevID, sessActive := s.repo.GetPlaybackSessionMeta(ctx, sessionTok)
		checkUID := uid
		if checkUID == 0 {
			checkUID = sessUID
		}
		if (checkUID > 0 && sessDevID != "" && s.repo.IsUserDeviceRevoked(ctx, checkUID, sessDevID)) || (sessUID > 0 && !sessActive) {
			_, _ = s.repo.UpdatePlaybackSession(ctx, sessionTok, map[string]interface{}{
				"status": "STOPPED", "is_active": false, "updated_at": now,
			})
			return map[string]interface{}{"status": "revoked", "active": false, "code": "DEVICE_REVOKED"}
		}
		foundCID, _ := s.repo.UpdatePlaybackSession(ctx, sessionTok, map[string]interface{}{
			"last_heartbeat": now, "last_heartbeat_at": now,
			"current_position_seconds": posSecs, "total_duration_seconds": durSecs,
			"status": "ACTIVE", "is_active": true, "updated_at": now,
		})
		if contentID == 0 {
			contentID = foundCID
		}
	}
	if uid > 0 && contentID > 0 {
		s.upsertWatchHistory(ctx, uid, contentID, episodeID, posSecs, durSecs)
	}
	return map[string]interface{}{"status": "ok", "positionSeconds": posSecs}
}

// StopPlayback marks a playback session STOPPED and saves final watch position.
func (s *PlaybackDomainService) StopPlayback(ctx context.Context, uid int64, body map[string]interface{}) map[string]interface{} {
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

	if sessionTok != "" {
		foundCID, _ := s.repo.UpdatePlaybackSession(ctx, sessionTok, map[string]interface{}{
			"last_heartbeat": now, "last_heartbeat_at": now,
			"current_position_seconds": posSecs,
			"status": "STOPPED", "is_active": false, "updated_at": now,
		})
		if contentID == 0 {
			contentID = foundCID
		}
	}
	if uid > 0 && contentID > 0 {
		s.upsertWatchHistory(ctx, uid, contentID, episodeID, posSecs, durSecs)
	}
	return map[string]interface{}{"status": "stopped"}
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
