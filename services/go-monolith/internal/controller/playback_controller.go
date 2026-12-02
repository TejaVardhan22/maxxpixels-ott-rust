package controller

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/service"
)

// PlaybackController handles video play, playback heartbeat/stop, watch history updates, and continue watching.
type PlaybackController struct {
	svc       *service.PlaybackDomainService
	jwtSecret string
}

// NewPlaybackController creates a PlaybackController.
func NewPlaybackController(svc *service.PlaybackDomainService, jwtSecret string) *PlaybackController {
	return &PlaybackController{svc: svc, jwtSecret: jwtSecret}
}

func (c *PlaybackController) VideoPlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body := map[string]interface{}{}
	if r.Method == http.MethodPost {
		body, _ = DecodeJSONMap(r, true)
	}
	pathTrimmed := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(pathTrimmed, "/")
	pathID := int64(0)
	pathSlug := ""
	isTrailerPath := len(parts) > 0 && parts[len(parts)-1] == "trailer"
	for i, p := range parts {
		if p == "video" && i+1 < len(parts) && parts[i+1] != "play" {
			if n, err := strconv.ParseInt(parts[i+1], 10, 64); err == nil {
				pathID = n
			} else if parts[i+1] != "trailer" {
				pathSlug = parts[i+1]
			}
		}
	}
	videoID := repository.ToInt64(body["video_id"])
	if videoID == 0 {
		videoID = repository.ToInt64(body["videoId"])
	}
	if videoID == 0 {
		videoID = pathID
	}
	contentID := repository.ToInt64(body["contentId"])
	if contentID == 0 {
		contentID = repository.ToInt64(body["content_id"])
	}
	episodeID := repository.ToInt64(body["episodeId"])
	if episodeID == 0 {
		episodeID = repository.ToInt64(body["episode_id"])
	}
	if contentID == 0 {
		contentID = videoID
	}
	if contentID == 0 && pathSlug != "" {
		contentID = c.svc.ResolveContentIDBySlug(r.Context(), pathSlug)
	}
	if contentID == 0 {
		for _, k := range []string{"slug", "video_id", "videoId"} {
			if s, ok := body[k].(string); ok && strings.TrimSpace(s) != "" {
				if resolved := c.svc.ResolveContentIDBySlug(r.Context(), s); resolved > 0 {
					contentID = resolved
					break
				}
			}
		}
	}
	if contentID == 0 && episodeID > 0 {
		contentID = episodeID
	}

	if isTrailerPath {
		resp, err := c.svc.GetTrailer(r.Context(), contentID)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}

	resp, err := c.svc.PlayVideo(r.Context(), uid, contentID, episodeID, DetectClientPlatform(r, body), ClientIPFromRequest(r), body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *PlaybackController) Heartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	WriteJSON(w, c.svc.Heartbeat(r.Context(), uid, body))
}

func (c *PlaybackController) Stop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	WriteJSON(w, c.svc.StopPlayback(r.Context(), uid, body))
}

func (c *PlaybackController) WatchHistoryUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	pathID, _ := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	resp, err := c.svc.UpdateWatchHistory(r.Context(), uid, pathID, ClientIPFromRequest(r), body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *PlaybackController) WatchHistoryDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	pathID, _ := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	if err := c.svc.DeleteWatchHistory(r.Context(), uid, pathID); err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"status": "deleted"})
}

func (c *PlaybackController) ContinueWatching(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.ContinueWatching(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *PlaybackController) Watchlist(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	pathID := int64(0)
	if len(parts) > 0 {
		if last := parts[len(parts)-1]; last != "" && last != "watchlist" {
			pathID, _ = strconv.ParseInt(last, 10, 64)
		}
	}
	switch r.Method {
	case http.MethodGet:
		resp, err := c.svc.ListWatchlist(r.Context(), uid)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	case http.MethodPost, http.MethodPut:
		body, _ := DecodeJSONMap(r, true)
		cid := pathID
		if cid == 0 {
			cid = repository.ToInt64(repository.FirstNonNil(body["contentId"], body["content_id"], body["videoId"], body["video_id"], body["id"]))
		}
		if cid == 0 {
			cid, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("contentId")), 10, 64)
		}
		if cid == 0 {
			cid, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("content_id")), 10, 64)
		}
		resp, err := c.svc.AddToWatchlist(r.Context(), uid, cid)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	case http.MethodDelete:
		cid := pathID
		if cid == 0 {
			cid, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("contentId")), 10, 64)
		}
		if cid == 0 {
			cid, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("content_id")), 10, 64)
		}
		resp, err := c.svc.RemoveFromWatchlist(r.Context(), uid, cid)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	default:
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (c *PlaybackController) Authorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body := map[string]interface{}{}
	if r.Method == http.MethodPost {
		body, _ = DecodeJSONMap(r, true)
	}
	_, parts := StripPrefixes(r.URL.Path, "api/v1/playback/authorize", "api/playback/authorize", "playback/authorize")
	var contentID int64
	if len(parts) > 0 && parts[0] != "" {
		contentID, _ = strconv.ParseInt(parts[0], 10, 64)
	}
	if contentID == 0 {
		contentID = repository.ToInt64(repository.FirstNonNil(body["video_id"], body["videoId"], body["content_id"], body["contentId"]))
	}
	if contentID == 0 {
		contentID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("video_id")), 10, 64)
	}
	if contentID == 0 {
		contentID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("content_id")), 10, 64)
	}
	episodeID := repository.ToInt64(repository.FirstNonNil(body["episode_id"], body["episodeId"]))
	if episodeID == 0 {
		episodeID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("episode_id")), 10, 64)
	}

	resp, err := c.svc.PlayVideo(r.Context(), uid, contentID, episodeID, DetectClientPlatform(r, body), ClientIPFromRequest(r), body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	inner, _ := resp["data"].(map[string]interface{})
	if inner == nil {
		inner = resp
	}
	WriteJSON(w, map[string]interface{}{
		"status":       200,
		"authorized":   inner["authorized"],
		"streamUrl":    inner["streamUrl"],
		"hlsUrl":       inner["hlsUrl"],
		"sessionToken": inner["sessionToken"],
		"data":         inner,
		"result":       []interface{}{inner},
	})
}

func resolveHLSManifestURLs(manifestText string, base *url.URL) string {
	lines := strings.Split(manifestText, "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if idx := strings.Index(line, `URI="`); idx >= 0 {
				rest := line[idx+5:]
				if endIdx := strings.Index(rest, `"`); endIdx > 0 {
					rawURI := rest[:endIdx]
					if parsed, err := url.Parse(rawURI); err == nil {
						resolved := base.ResolveReference(parsed).String()
						lines[i] = line[:idx+5] + resolved + rest[endIdx:]
					}
				}
			}
			continue
		}
		if parsed, err := url.Parse(line); err == nil {
			lines[i] = base.ResolveReference(parsed).String()
		}
	}
	return strings.Join(lines, "\n")
}

func (c *PlaybackController) StreamManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	trimmed := strings.Trim(r.URL.Path, "/")
	isSkip := strings.HasSuffix(trimmed, "/skip")
	_, parts := StripPrefixes(trimmed, "api/v1/stream", "api/stream", "stream")
	var videoID int64
	if len(parts) > 0 && parts[0] != "" {
		videoID, _ = strconv.ParseInt(parts[0], 10, 64)
	}
	if videoID == 0 {
		videoID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("video_id")), 10, 64)
	}
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.PlayVideo(r.Context(), uid, videoID, 0, DetectClientPlatform(r, nil), ClientIPFromRequest(r), map[string]interface{}{})
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	inner, _ := resp["data"].(map[string]interface{})
	if inner == nil {
		inner = resp
	}

	upstream := strings.TrimSpace(r.URL.Query().Get("source_url"))
	if !strings.HasPrefix(upstream, "http://") && !strings.HasPrefix(upstream, "https://") {
		upstream = ""
	}
	if upstream == "" {
		for _, k := range []string{"hlsUrl", "streamUrl", "hls_url", "stream_url"} {
			if s, ok := inner[k].(string); ok && (strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")) {
				upstream = strings.TrimSpace(s)
				break
			}
		}
	}
	if upstream == "" {
		WriteErrorJSON(w, http.StatusNotFound, "Stream URL not available")
		return
	}
	baseURL, err := url.Parse(upstream)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "Invalid upstream stream URL")
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstream, nil)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "Failed to request upstream stream")
		return
	}
	client := &http.Client{Timeout: 10 * time.Second}
	upRes, err := client.Do(req)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "Upstream stream unreachable")
		return
	}
	defer upRes.Body.Close()
	if upRes.StatusCode < 200 || upRes.StatusCode >= 300 {
		WriteErrorJSON(w, http.StatusBadGateway, "Upstream stream returned non-200 status")
		return
	}
	rawM3U8, err := io.ReadAll(io.LimitReader(upRes.Body, 4<<20))
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "Failed to read upstream manifest")
		return
	}

	rewritten := resolveHLSManifestURLs(string(rawM3U8), baseURL)
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	if sessTok, _ := inner["sessionToken"].(string); sessTok != "" {
		w.Header().Set("X-Session-Id", sessTok)
	}
	if !isSkip {
		if adsObj, ok := inner["ads"].(map[string]interface{}); ok {
			if qObj, ok := adsObj["queue"].(map[string]interface{}); ok {
				var fallback []map[string]interface{}
				for _, placement := range []string{"pre_roll", "mid_roll", "post_roll"} {
					if items, ok := qObj[placement].([]map[string]interface{}); ok {
						for _, item := range items {
							entry := map[string]interface{}{"placement": placement}
							for k, v := range item {
								entry[k] = v
							}
							fallback = append(fallback, entry)
						}
					}
				}
				if len(fallback) > 0 {
					if b, mErr := json.Marshal(fallback); mErr == nil {
						w.Header().Set("X-Fallback-Ads", base64.StdEncoding.EncodeToString(b))
					}
				}
			}
		}
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(rewritten))
}
