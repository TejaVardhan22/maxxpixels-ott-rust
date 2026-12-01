package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// HomeContentIntroVideoHandler responds to GET /api/v1/home/intro-video
func HomeContentIntroVideoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var id int64
	var title, videoURL string
	var isActive bool
	var createdAt string
	err = sqlDB.QueryRow(
		"SELECT id, title, video_url, is_active, created_at FROM intro_videos WHERE is_active = true ORDER BY created_at DESC LIMIT 1",
	).Scan(&id, &title, &videoURL, &isActive, &createdAt)
	if err != nil {
		http.Error(w, "no intro video found", 404)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         id,
		"title":      title,
		"video_url":  videoURL,
		"is_active":  isActive,
		"created_at": createdAt,
	})
}

// HomeContentPortalBannersHandler responds to GET /api/v1/home/portal-banners
func HomeContentPortalBannersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT id, title, image_url, mobile_image_url, placement, is_active, created_at FROM portal_banners WHERE is_active = true ORDER BY id",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var banners []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, imageURL, placement string
		var mobileURL *string
		var isActive bool
		var createdAt string
		if err := rows.Scan(&id, &title, &imageURL, &mobileURL, &placement, &isActive, &createdAt); err != nil {
			continue
		}
		banners = append(banners, map[string]interface{}{
			"id":           id,
			"title":        title,
			"image_url":    imageURL,
			"mobile_image_url": mobileURL,
			"placement":    placement,
			"is_active":    isActive,
			"created_at":   createdAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"banners": banners,
	})
}

// HomeContentListHandler responds to GET /api/v1/home/content
func HomeContentListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT id, title, slug, content_type, poster_url, landscape_image_url FROM contents WHERE status = 'PUBLISHED' AND is_featured = true ORDER BY created_at DESC LIMIT 20",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var content []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, slug, contentType, posterURL, landscapeImage string
		if err := rows.Scan(&id, &title, &slug, &contentType, &posterURL, &landscapeImage); err != nil {
			continue
		}
		content = append(content, map[string]interface{}{
			"id":                id,
			"title":             title,
			"slug":              slug,
			"content_type":      contentType,
			"poster_url":        posterURL,
			"landscape_image":   landscapeImage,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"featured": content,
	})
}

// HomeContentCreateIntroVideoHandler responds to POST /api/v1/home/intro-video
func HomeContentCreateIntroVideoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		Title   string `json:"title"`
		VideoURL string `json:"video_url"`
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
		`INSERT INTO intro_videos (title, video_url, is_active, created_at)
		 VALUES ($1, $2, true, NOW())
		 RETURNING id`,
		body.Title, body.VideoURL,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create intro video: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"title":  body.Title,
		"video_url": body.VideoURL,
		"status": "created",
	})
}

// HomeContentCreatePortalBannerHandler responds to POST /api/v1/home/portal-banners
func HomeContentCreatePortalBannerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		Title       string `json:"title"`
		ImageURL    string `json:"image_url"`
		MobileURL   string `json:"mobile_image_url"`
		Placement   string `json:"placement"`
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
		`INSERT INTO portal_banners (title, image_url, mobile_image_url, placement, is_active, created_at)
		 VALUES ($1, $2, $3, $4, true, NOW())
		 RETURNING id`,
		body.Title, body.ImageURL, body.MobileURL, body.Placement,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create portal banner: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"title":  body.Title,
		"status": "created",
	})
}

// HomeContentCreateSectionHandler responds to GET/POST /api/v1/home/sections
func HomeContentCreateSectionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		CatalogSectionsHandler(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		Title    string `json:"title"`
		Subtitle string `json:"subtitle"`
		Layout   string `json:"layout"`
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
		`INSERT INTO sections (title, subtitle, layout, is_active, created_at)
		 VALUES ($1, $2, $3, true, NOW())
		 RETURNING id`,
		body.Title, body.Subtitle, body.Layout,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create section: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"title":  body.Title,
		"status": "created",
	})
}
