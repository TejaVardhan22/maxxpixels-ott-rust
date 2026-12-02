package routes

import (
	"net/http"

	h "github.com/maxxpixels/go-monolith/internal/handler"
	"github.com/maxxpixels/go-monolith/internal/wire"
)

func registerPlaybackRoutes(r *http.ServeMux, c *wire.Container) {
	pc := c.PlaybackController
	wlh := c.WatchlistV2Handler
	psh := c.PlaybackSessionHandler

	// Video Play & Playback Control
	r.HandleFunc("/api/v1/video/play", pc.VideoPlay)
	r.HandleFunc("/api/video/play", pc.VideoPlay)
	r.HandleFunc("/video/play", pc.VideoPlay)
	r.HandleFunc("/api/v1/video/", pc.VideoPlay)
	r.HandleFunc("/api/video/", pc.VideoPlay)

	r.HandleFunc("/playback/authorize", pc.Authorize)
	r.HandleFunc("/playback/authorize/", pc.Authorize)
	r.HandleFunc("/playback/heartbeat", pc.Heartbeat)
	r.HandleFunc("/playback/channels", h.PlaybackChannels)
	r.HandleFunc("/playback/events", h.PlaybackEvents)
	r.HandleFunc("/api/playback/authorize", pc.Authorize)
	r.HandleFunc("/api/playback/authorize/", pc.Authorize)
	r.HandleFunc("/api/playback/heartbeat", pc.Heartbeat)
	r.HandleFunc("/api/playback/channels", h.PlaybackChannels)
	r.HandleFunc("/api/playback/events", h.PlaybackEvents)
	r.HandleFunc("/api/v1/playback/authorize", pc.Authorize)
	r.HandleFunc("/api/v1/playback/authorize/", pc.Authorize)
	r.HandleFunc("/api/v1/playback/heartbeat", pc.Heartbeat)
	r.HandleFunc("/api/v1/playback/channels", h.PlaybackChannels)
	r.HandleFunc("/api/v1/playback/events", h.PlaybackEvents)

	// HLS Stream Manifest
	r.HandleFunc("/stream/", pc.StreamManifest)
	r.HandleFunc("/api/stream/", pc.StreamManifest)
	r.HandleFunc("/api/v1/stream/", pc.StreamManifest)

	// Watch History & Continue Watching
	r.HandleFunc("/watch-history", h.WatchHistoryList)
	r.HandleFunc("/watch-history/", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/watch-history", h.WatchHistoryList)
	r.HandleFunc("/api/watch-history/", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/v1/watch-history", h.WatchHistoryList)
	r.HandleFunc("/api/v1/watch-history/", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/v1/watch/history", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/watch/history", pc.WatchHistoryUpdate)
	r.HandleFunc("/watch/history", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/v1/watch/history/", pc.WatchHistoryDelete)
	r.HandleFunc("/api/watch/history/", pc.WatchHistoryDelete)
	r.HandleFunc("/api/v1/watch/progress", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/watch/progress", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/v1/playback/progress", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/playback/progress", pc.WatchHistoryUpdate)
	r.HandleFunc("/api/v1/watch/continue-watching", pc.ContinueWatching)
	r.HandleFunc("/api/watch/continue-watching", pc.ContinueWatching)
	r.HandleFunc("/watch/continue-watching", pc.ContinueWatching)

	// Watchlist
	r.HandleFunc("/watchlist", pc.Watchlist)
	r.HandleFunc("/watchlist/", pc.Watchlist)
	r.HandleFunc("/api/watchlist", pc.Watchlist)
	r.HandleFunc("/api/watchlist/", pc.Watchlist)
	r.HandleFunc("/api/v1/watchlist", pc.Watchlist)
	r.HandleFunc("/api/v1/watchlist/", pc.Watchlist)

	r.HandleFunc("/api/v1/watchlist/add", wlh.Add)
	r.HandleFunc("/api/watchlist/add", wlh.Add)
	r.HandleFunc("/watchlist/add", wlh.Add)
	r.HandleFunc("/api/v1/watchlist/remove", wlh.Remove)
	r.HandleFunc("/api/watchlist/remove", wlh.Remove)
	r.HandleFunc("/watchlist/remove", wlh.Remove)
	r.HandleFunc("/api/v1/watchlist/user", wlh.ListByUser)
	r.HandleFunc("/api/watchlist/user", wlh.ListByUser)
	r.HandleFunc("/watchlist/user", wlh.ListByUser)

	// Playback Sessions
	r.HandleFunc("/api/v1/playback/sessions", psh.Create)
	r.HandleFunc("/api/playback/sessions", psh.Create)
	r.HandleFunc("/playback/sessions", psh.Create)
	r.HandleFunc("/api/v1/playback/stop", pc.Stop)
	r.HandleFunc("/api/playback/stop", pc.Stop)
	r.HandleFunc("/playback/stop", pc.Stop)
}
