package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	mediastreamer "github.com/maxxpixels/go-monolith/internal/media-streamer"
	"github.com/maxxpixels/go-monolith/pkg/async"
)

// MediaController handles zero-disk GDrive-to-Bunny streaming jobs, SSE job progress, and games reverse proxy.
type MediaController struct {
	streamPipeline *mediastreamer.StreamPipeline
	async          *async.Dispatcher
}

// NewMediaController creates a MediaController.
func NewMediaController(sp *mediastreamer.StreamPipeline, asyncDispatcher *async.Dispatcher) *MediaController {
	return &MediaController{streamPipeline: sp, async: asyncDispatcher}
}

func (c *MediaController) StreamGDrive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	type streamRequest struct {
		GDriveURL   string `json:"gdriveUrl"`
		GDriveURL2  string `json:"gdrive_url"`
		FileID      string `json:"fileId"`
		FileID2     string `json:"file_id"`
		Title       string `json:"title"`
		BearerToken string `json:"bearerToken"`
	}
	var req streamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"Invalid request payload: %v"}`, err), http.StatusBadRequest)
		return
	}
	gdriveURL := strings.TrimSpace(req.GDriveURL)
	if gdriveURL == "" {
		gdriveURL = strings.TrimSpace(req.GDriveURL2)
	}
	fileID := strings.TrimSpace(req.FileID)
	if fileID == "" {
		fileID = strings.TrimSpace(req.FileID2)
	}
	if gdriveURL == "" && fileID != "" {
		gdriveURL = fileID
	}
	if gdriveURL == "" {
		http.Error(w, `{"error":"gdriveUrl or fileId is required"}`, http.StatusBadRequest)
		return
	}
	bearerToken := strings.TrimSpace(req.BearerToken)
	if bearerToken == "" {
		if tok, err := mediastreamer.GetValidGDriveAccessToken(); err == nil {
			bearerToken = tok
		}
	}
	jobID := fmt.Sprintf("job_%d", time.Now().UnixNano())
	sp := c.streamPipeline
	if !c.async.GoWithTimeout("media.stream_gdrive", 2*time.Hour, func(ctx context.Context) {
		_, _ = sp.StreamGDriveToBunny(ctx, jobID, gdriveURL, req.Title, bearerToken, nil)
	}) {
		WriteErrorJSON(w, http.StatusServiceUnavailable, "Media queue is busy. Try again shortly.")
		return
	}
	WriteStatusJSON(w, http.StatusAccepted, map[string]interface{}{
		"jobId":   jobID,
		"status":  "ACCEPTED",
		"message": "Stream job queued.",
	})
}

func (c *MediaController) JobStatusOrSSE(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimPrefix(r.URL.Path, "/api/jobs/")
	if jobID == "" {
		http.Error(w, `{"error":"Missing job ID"}`, http.StatusBadRequest)
		return
	}
	if strings.HasSuffix(jobID, "/events") {
		cleanID := strings.TrimSuffix(jobID, "/events")
		c.handleSSE(w, r, cleanID)
		return
	}
	_, exists := c.streamPipeline.GetJob(jobID)
	if !exists {
		http.Error(w, `{"error":"Job not found"}`, http.StatusNotFound)
		return
	}
	status, _ := c.streamPipeline.GetJobStatus(jobID)
	progress, _ := c.streamPipeline.GetJobProgress(jobID)
	metadata, _ := c.streamPipeline.GetJobMetadata(jobID)
	errMsg, _ := c.streamPipeline.GetJobError(jobID)
	hlsURL := ""
	if metadata != nil {
		hlsURL = metadata.HLSURL
	}
	statusStr := strings.ToUpper(string(status))
	out := map[string]interface{}{
		"id":            jobID,
		"status":        strings.ToLower(statusStr),
		"progress":      progress.Percentage,
		"percent":       progress.Percentage,
		"message":       string(status),
		"error":         errMsg,
		"videoMetadata": metadata,
		"hlsUrl":        hlsURL,
		"hls_url":       hlsURL,
	}
	if statusStr == "COMPLETED" {
		out["progress"] = 100.0
		out["percent"] = 100.0
	}
	WriteJSON(w, out)
}

func (c *MediaController) ListJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	WriteJSON(w, map[string]interface{}{"jobs": []interface{}{}})
}

func (c *MediaController) handleSSE(w http.ResponseWriter, r *http.Request, jobID string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}
	_, exists := c.streamPipeline.GetJob(jobID)
	if !exists {
		http.Error(w, `{"error":"Job not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			status, _ := c.streamPipeline.GetJobStatus(jobID)
			progress, _ := c.streamPipeline.GetJobProgress(jobID)
			metadata, _ := c.streamPipeline.GetJobMetadata(jobID)
			errMsg, _ := c.streamPipeline.GetJobError(jobID)
			data, _ := json.Marshal(map[string]interface{}{
				"status":        status,
				"progress":      progress,
				"error":         errMsg,
				"videoMetadata": metadata,
			})
			done := status == mediastreamer.StatusCompleted || status == mediastreamer.StatusFailed
			fmt.Fprintf(w, "data: %s\n\n", string(data))
			flusher.Flush()
			if done {
				return
			}
		}
	}
}

// NewGamesProxyHandler returns a reverse proxy handler forwarding /games/* requests to the Go games microservice.
func NewGamesProxyHandler() http.Handler {
	gamesBase := strings.TrimRight(strings.TrimSpace(os.Getenv("GAMES_SERVICE_URL")), "/")
	if gamesBase == "" {
		gamesBase = "http://games:8090"
	}
	gamesTarget, err := url.Parse(gamesBase)
	if err != nil || gamesTarget.Host == "" || (gamesTarget.Scheme != "http" && gamesTarget.Scheme != "https") {
		return nil
	}
	gamesProxy := httputil.NewSingleHostReverseProxy(gamesTarget)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 8
	transport.MaxConnsPerHost = 8
	transport.ResponseHeaderTimeout = 12 * time.Second
	gamesProxy.Transport = transport
	gamesProxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		WriteStatusJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "games service unavailable"})
	}
	capacity := make(chan struct{}, 8)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case capacity <- struct{}{}:
			defer func() { <-capacity }()
		default:
			w.Header().Set("Retry-After", "2")
			WriteStatusJSON(w, http.StatusServiceUnavailable, map[string]interface{}{"error": "games service is busy"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 14*time.Second)
		defer cancel()
		gamesProxy.ServeHTTP(w, r.WithContext(ctx))
	})
}
