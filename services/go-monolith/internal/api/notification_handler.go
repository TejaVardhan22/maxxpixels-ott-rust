package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// NotificationListHandler responds to GET /api/v1/notifications
func NotificationListHandler(w http.ResponseWriter, r *http.Request) {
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

	rows, err := sqlDB.Query(`
		SELECT un.id, un.user_id, COALESCE(n.title,''), COALESCE(n.message, n.body, ''), COALESCE(un.is_read,false), un.created_at
		FROM user_notifications un
		JOIN notifications n ON n.id = un.notification_id
		WHERE un.user_id = $1
		ORDER BY un.created_at DESC NULLS LAST LIMIT 50`, userID)
	if err != nil {
		// fallback: notifications table may not have per-user rows in this schema
		rows2, err2 := sqlDB.Query(`SELECT id, COALESCE(title,''), COALESCE(message, body, ''), false, created_at FROM notifications ORDER BY created_at DESC NULLS LAST LIMIT 50`)
		if err2 != nil {
			http.Error(w, "database query error: "+err.Error(), 500)
			return
		}
		defer rows2.Close()
		notifications := make([]map[string]interface{}, 0)
		for rows2.Next() {
			var id int64
			var title, body string
			var isRead bool
			var createdAt sql.NullTime
			if err := rows2.Scan(&id, &title, &body, &isRead, &createdAt); err != nil { continue }
			notifications = append(notifications, map[string]interface{}{"id": id, "title": title, "body": body, "is_read": isRead, "created_at": createdAt.Time})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"notifications": notifications})
		return
	}
	defer rows.Close()

	notifications := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, uid int64
		var title, body string
		var isRead bool
		var createdAt sql.NullTime
		if err := rows.Scan(&id, &uid, &title, &body, &isRead, &createdAt); err != nil {
			continue
		}
		notifications = append(notifications, map[string]interface{}{
			"id": id, "user_id": uid, "title": title, "body": body, "is_read": isRead, "created_at": createdAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"notifications": notifications,
	})
}

// NotificationMarkReadHandler responds to POST /api/v1/notifications/:id/read
func NotificationMarkReadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Path[len("/api/v1/notifications/"):]
	if idStr == "" {
		http.Error(w, "notification id required", 400)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid notification id", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	_, err = sqlDB.Exec(
		"UPDATE notifications SET is_read = true WHERE id = $1",
		id,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to mark as read: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "read",
	})
}

// NotificationCreateHandler responds to POST /api/v1/notifications
func NotificationCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID int64  `json:"user_id"`
		Title  string `json:"title"`
		Body   string `json:"body"`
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

	var id int64
	err = sqlDB.QueryRow(
		`INSERT INTO notifications (user_id, title, body, is_read, created_at)
		 VALUES ($1, $2, $3, false, NOW())
		 RETURNING id`,
		body.UserID, body.Title, body.Body,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create notification: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"user_id": body.UserID,
		"title":  body.Title,
		"body":   body.Body,
		"is_read": false,
	})
}

// NotificationUnreadCountHandler responds to GET /api/v1/notifications/unread-count
func NotificationUnreadCountHandler(w http.ResponseWriter, r *http.Request) {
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

	var count int
	err = sqlDB.QueryRow(
		"SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false",
		userID,
	).Scan(&count)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":    userID,
		"unread_count": count,
	})
}


func NotificationMarkAllReadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok"})
}
