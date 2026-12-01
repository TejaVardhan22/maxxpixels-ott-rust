package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/maxxpixels/go-monolith/internal/models"
)

// UserDetailHandler handles GET, PUT, DELETE for /api/v1/users/:id
func UserDetailHandler(w http.ResponseWriter, r *http.Request) {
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

	switch r.Method {
	case http.MethodGet:
		var userID int64
		var email, role, createdAt string
		err := sqlDB.QueryRow(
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

	case http.MethodPut:
		var body struct {
			Email string `json:"email"`
			Role  string `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON payload", 400)
			return
		}

		_, err := sqlDB.Exec(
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

	case http.MethodDelete:
		_, err := sqlDB.Exec("DELETE FROM users WHERE id = $1", id)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to delete user: %v", err), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":     id,
			"status": "deleted",
		})

	default:
		http.Error(w, "method not allowed", 405)
	}
}

// AdminMovieDetailHandler handles GET, PUT, DELETE for /admin/movie/:id
func AdminMovieDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/admin/movie/"):]
	if idStr == "" {
		http.Error(w, "movie id required", 400)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid movie id", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	switch r.Method {
	case http.MethodGet:
		var m models.Movie
		err = sqlDB.QueryRow(
			"SELECT id, title, slug, content_type, type, status, poster_url, landscape_image_url, created_at FROM contents WHERE id = $1",
			id,
		).Scan(&m.ID, &m.Title, &m.Slug, &m.ContentType, &m.Type, &m.Status, &m.PosterURL, &m.LandscapeImageURL, &m.CreatedAt)
		if err != nil {
			http.Error(w, "movie not found", 404)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":             m.ID,
			"title":          m.Title,
			"slug":           m.Slug,
			"content_type":   m.ContentType,
			"type":           m.Type,
			"status":         m.Status,
			"poster_url":     m.PosterURL,
			"landscape_image": m.LandscapeImageURL,
			"created_at":     m.CreatedAt,
		})

	case http.MethodPut:
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON payload", 400)
			return
		}

		fields := []string{}
		args := []interface{}{}
		argIdx := 1

		for k, v := range body {
			if k == "id" || k == "created_at" {
				continue
			}
			fields = append(fields, fmt.Sprintf("%s = $%d", k, argIdx))
			args = append(args, v)
			argIdx++
		}

		if len(fields) == 0 {
			http.Error(w, "no fields to update", 400)
			return
		}

		fields = append(fields, "updated_at = NOW()")
		args = append(args, id)

		setClause := ""
		for i, f := range fields {
			if i > 0 {
				setClause += ", "
			}
			setClause += f
		}

		query := fmt.Sprintf("UPDATE contents SET %s WHERE id = $%d", setClause, argIdx)
		_, err = sqlDB.Exec(query, args...)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to update movie: %v", err), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":     id,
			"status": "updated",
		})

	case http.MethodDelete:
		_, err := sqlDB.Exec("DELETE FROM contents WHERE id = $1", id)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to delete movie: %v", err), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":     id,
			"status": "deleted",
		})

	default:
		http.Error(w, "method not allowed", 405)
	}
}
