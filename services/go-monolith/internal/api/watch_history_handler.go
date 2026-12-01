package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// WatchHistoryListHandler responds to GET /api/v1/watch-history
func WatchHistoryListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id required", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		`SELECT wh.id, wh.user_id, wh.content_id, COALESCE(wh.progress_seconds, wh.position_seconds, 0), wh.last_watched_at,
		        COALESCE(m.title,''), COALESCE(m.poster_url,'')
		 FROM watch_history wh JOIN contents m ON wh.content_id = m.id WHERE wh.user_id = $1 ORDER BY wh.last_watched_at DESC NULLS LAST LIMIT 50`,
		userID,
	)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	history := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, uid, contentID int64
		var position int
		var lastWatched sql.NullTime
		var title, posterURL string
		if err := rows.Scan(&id, &uid, &contentID, &position, &lastWatched, &title, &posterURL); err != nil {
			continue
		}
		history = append(history, map[string]interface{}{
			"id": id, "user_id": uid, "content_id": contentID, "position": position, "progress_seconds": position,
			"title": title, "poster_url": posterURL, "created_at": lastWatched.Time, "updated_at": lastWatched.Time, "last_watched_at": lastWatched.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"watch_history": history,
	})
}

// WatchHistoryUpdateHandler responds to POST /api/v1/watch-history
func WatchHistoryUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID   int64  `json:"user_id"`
		ContentID int64 `json:"content_id"`
		Position int    `json:"position"`
		Duration int    `json:"duration"`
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

	_, err = sqlDB.Exec(
		`INSERT INTO watch_history (user_id, content_id, position, created_at, updated_at)
		 VALUES ($1, $2, $3, NOW(), NOW())
		 ON CONFLICT (user_id, content_id)
		 DO UPDATE SET position = $3, updated_at = NOW()`,
		body.UserID, body.ContentID, body.Position,
	)
	if err != nil {
		http.Error(w, "failed to update watch history", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "recorded",
		"position": body.Position,
	})
}

// WatchHistoryDeleteHandler responds to DELETE /api/v1/watch-history/:content_id
func WatchHistoryDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", 405)
		return
	}

	userID := r.URL.Query().Get("user_id")
	contentIDStr := r.URL.Path[len("/api/v1/watch-history/"):]
	if userID == "" || contentIDStr == "" {
		http.Error(w, "user_id and content_id required", 400)
		return
	}

	contentID, err := strconv.ParseInt(contentIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid content id", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	_, err = sqlDB.Exec(
		"DELETE FROM watch_history WHERE user_id = $1 AND content_id = $2",
		userID, contentID,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to delete watch history: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":    userID,
		"content_id": contentID,
		"status":     "deleted",
	})
}

// WatchlistListHandler responds to GET /api/v1/watchlist
func WatchlistListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id required", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT wl.id, wl.user_id, wl.content_id, wl.created_at, m.title, m.poster_url FROM watchlist wl JOIN contents m ON wl.content_id = m.id WHERE wl.user_id = $1 ORDER BY wl.created_at DESC LIMIT 100",
		userID,
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var watchlist []map[string]interface{}
	for rows.Next() {
		var id, userID, contentID int64
		var createdAt string
		var title, posterURL string
		if err := rows.Scan(&id, &userID, &contentID, &createdAt, &title, &posterURL); err != nil {
			continue
		}
		watchlist = append(watchlist, map[string]interface{}{
			"id":         id,
			"user_id":    userID,
			"content_id": contentID,
			"title":      title,
			"poster_url": posterURL,
			"created_at": createdAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"watchlist": watchlist,
	})
}

// WatchlistAddHandler responds to POST /api/v1/watchlist
func WatchlistAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID    int64  `json:"user_id"`
		ContentID int64 `json:"content_id"`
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

	_, err = sqlDB.Exec(
		`INSERT INTO watchlist (user_id, content_id, created_at)
		 VALUES ($1, $2, NOW())
		 ON CONFLICT (user_id, content_id) DO NOTHING`,
		body.UserID, body.ContentID,
	)
	if err != nil {
		http.Error(w, "failed to add to watchlist", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "added",
	})
}
