package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// PlaybackAuthorizeHandler responds to POST /api/v1/playback/authorize
func PlaybackAuthorizeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		ContentID int64  `json:"content_id"`
		UserID    int64  `json:"user_id"`
		Quality   string `json:"quality"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	// Check if content exists and is published
	var contentID int64
	var status string
	var rentPrice int
	var isPremium bool
	err = sqlDB.QueryRow(
		"SELECT id, status, rent_price, is_premium FROM contents WHERE id = $1",
		body.ContentID,
	).Scan(&contentID, &status, &rentPrice, &isPremium)
	if err != nil {
		// Try series
		err = sqlDB.QueryRow(
			"SELECT id, status, 0, is_premium FROM series WHERE id = $1",
			body.ContentID,
		).Scan(&contentID, &status, &rentPrice, &isPremium)
		if err != nil {
			http.Error(w, "content not found", 404)
			return
		}
	}

	// Check authorization
	if status != "PUBLISHED" {
		http.Error(w, "content not available", 403)
		return
	}

	if isPremium {
		// Check if user has active subscription
		var subCount int
		sqlDB.QueryRow(
			"SELECT COUNT(*) FROM subscriptions WHERE user_id = $1 AND status = 'ACTIVE' AND current_end_at > NOW()",
			body.UserID,
		).Scan(&subCount)
		if subCount == 0 {
			// Check TVOD purchase
			var purchaseCount int
			sqlDB.QueryRow(
				"SELECT COUNT(*) FROM content_purchases WHERE user_id = $1 AND content_id = $2 AND status = 'COMPLETED'",
				body.UserID, body.ContentID,
			).Scan(&purchaseCount)
			if purchaseCount == 0 {
				http.Error(w, "subscription or purchase required", 403)
				return
			}
		}
	}

	// Generate playback token
	playbackToken := "playback_" + strconv.FormatInt(body.ContentID, 10) + "_" + strconv.FormatInt(body.UserID, 10) + "_token"

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"playback_token": playbackToken,
		"content_id":     body.ContentID,
		"quality":        body.Quality,
		"expires_in":     3600,
	})
}

// PlaybackHeartbeatHandler responds to POST /api/v1/playback/heartbeat
func PlaybackHeartbeatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		PlaybackToken string `json:"playback_token"`
		Position      int    `json:"position"`
		Duration      int    `json:"duration"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	// Upsert playback session
	_, err = sqlDB.Exec(
		`INSERT INTO playback_sessions (user_id, content_id, position, duration, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, NOW(), NOW())
		 ON CONFLICT (user_id, content_id)
		 DO UPDATE SET position = $3, duration = $4, updated_at = NOW()`,
		body.PlaybackToken, 0, body.Position, body.Duration,
	)
	if err != nil {
		http.Error(w, "failed to record heartbeat", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "recorded",
		"position": body.Position,
	})
}

// PlaybackListChannelsHandler responds to GET /api/v1/live/channels
func PlaybackListChannelsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, name, slug, stream_url, is_active, created_at FROM live_channels WHERE is_active = true ORDER BY name")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var channels []map[string]interface{}
	for rows.Next() {
		var id int64
		var name, slug, streamURL string
		var isActive bool
		var createdAt string
		if err := rows.Scan(&id, &name, &slug, &streamURL, &isActive, &createdAt); err != nil {
			continue
		}
		channels = append(channels, map[string]interface{}{
			"id":          id,
			"name":        name,
			"slug":        slug,
			"stream_url":  streamURL,
			"is_active":   isActive,
			"created_at":  createdAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"channels": channels,
	})
}

// PlaybackListEventsHandler responds to GET /api/v1/live/events
func PlaybackListEventsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, channel_id, title, start_time, end_time, status FROM live_events WHERE status = 'ACTIVE' ORDER BY start_time DESC LIMIT 50")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var events []map[string]interface{}
	for rows.Next() {
		var id, channelID int64
		var title, status string
		var startTime, endTime string
		if err := rows.Scan(&id, &channelID, &title, &startTime, &endTime, &status); err != nil {
			continue
		}
		events = append(events, map[string]interface{}{
			"id":          id,
			"channel_id":  channelID,
			"title":       title,
			"start_time":  startTime,
			"end_time":    endTime,
			"status":      status,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"events": events,
	})
}
