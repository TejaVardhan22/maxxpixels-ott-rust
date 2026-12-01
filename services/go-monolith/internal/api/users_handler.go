package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// UsersListHandler responds to GET /api/v1/users
func UsersListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, email, role, created_at FROM users ORDER BY created_at DESC LIMIT 100")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var id int64
		var email, role string
		var createdAt string
		if err := rows.Scan(&id, &email, &role, &createdAt); err != nil {
			continue
		}
		users = append(users, map[string]interface{}{
			"id":         id,
			"email":      email,
			"role":       role,
			"created_at": createdAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"users": users,
	})
}

// UsersGetHandler responds to GET /api/v1/users/:id
func UsersGetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Path[len("/api/v1/users/"):]
	if idStr == "" {
		http.Error(w, "user id required", 400)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid user id", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var userID int64
	var email, role, createdAt string
	err = sqlDB.QueryRow(
		"SELECT id, email, role, created_at FROM users WHERE id = $1",
		id,
	).Scan(&userID, &email, &role, &createdAt)
	if err != nil {
		http.Error(w, "user not found", 404)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         userID,
		"email":      email,
		"role":       role,
		"created_at": createdAt,
	})
}

// UsersCreateHandler responds to POST /api/v1/users
func UsersCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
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
		`INSERT INTO users (email, password_hash, role, created_at)
		 VALUES ($1, $2, $3, NOW())
		 RETURNING id`,
		body.Email, body.Password, body.Role,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create user: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"email":  body.Email,
		"role":   body.Role,
		"status": "created",
	})
}

// UsersUpdateHandler responds to PUT /api/v1/users/:id
func UsersUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Path[len("/api/v1/users/"):]
	if idStr == "" {
		http.Error(w, "user id required", 400)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid user id", 400)
		return
	}

	var body struct {
		Email  string `json:"email"`
		Role   string `json:"role"`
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
		"UPDATE users SET email = $1, role = $2 WHERE id = $3",
		body.Email, body.Role, id,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to update user: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "updated",
	})
}

// UsersDeleteHandler responds to DELETE /api/v1/users/:id
func UsersDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Path[len("/api/v1/users/"):]
	if idStr == "" {
		http.Error(w, "user id required", 400)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid user id", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	_, err = sqlDB.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to delete user: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "deleted",
	})
}

// UserProfilesListHandler responds to GET /api/v1/profiles
func UserProfilesListHandler(w http.ResponseWriter, r *http.Request) {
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
		"SELECT id, user_id, name, avatar_url, created_at FROM profiles WHERE user_id = $1 ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var profiles []map[string]interface{}
	for rows.Next() {
		var id, userID int64
		var name string
		var avatarURL *string
		var createdAt string
		if err := rows.Scan(&id, &userID, &name, &avatarURL, &createdAt); err != nil {
			continue
		}
		profiles = append(profiles, map[string]interface{}{
			"id":         id,
			"user_id":    userID,
			"name":       name,
			"avatar_url": avatarURL,
			"created_at": createdAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"profiles": profiles,
	})
}

// UserProfilesCreateHandler responds to POST /api/v1/profiles
func UserProfilesCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID    int64  `json:"user_id"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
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
		`INSERT INTO profiles (user_id, name, avatar_url, created_at)
		 VALUES ($1, $2, $3, NOW())
		 RETURNING id`,
		body.UserID, body.Name, body.AvatarURL,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create profile: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"user_id": body.UserID,
		"name":    body.Name,
		"status":  "created",
	})
}
