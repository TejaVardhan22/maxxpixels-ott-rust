package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

// ContentHandler is a thin HTTP handler for Content operations.
// It delegates all business logic to ContentService (SOLID: Single Responsibility).
type ContentHandler struct {
	contentService *service.ContentService
}

// NewContentHandler creates a ContentHandler.
func NewContentHandler(contentService *service.ContentService) *ContentHandler {
	return &ContentHandler{contentService: contentService}
}

// CreateContent handles POST /api/v1/content (or /content).
func (h *ContentHandler) CreateContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var req struct {
		Title         string   `json:"title"`
		Slug          string   `json:"slug"`
		ContentType   string   `json:"content_type"`
		Status        string   `json:"status"`
		PosterURL     string   `json:"poster_url"`
		LandscapeURL  string   `json:"landscape_url"`
		BannerURL     string   `json:"banner_url"`
		TrailerURL    string   `json:"trailer_url"`
		Description   string   `json:"description"`
		AgeRating     string   `json:"age_rating"`
		ReleaseYear   int      `json:"release_year"`
		DurationSec   int      `json:"duration_seconds"`
		IsPremium     bool     `json:"is_premium"`
		IsFeatured    bool     `json:"is_featured"`
		IsTrending    bool     `json:"is_trending"`
		CategoryIDs   []int64  `json:"category_ids"`
		GenreIDs      []int64  `json:"genre_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	c := &models.Content{
		Title:           req.Title,
		Slug:            req.Slug,
		ContentType:     &req.ContentType,
		Type:            &req.ContentType,
		Status:          req.Status,
		PosterUrl:       &req.PosterURL,
		LandscapeImageUrl: &req.LandscapeURL,
		BannerImageUrl:  &req.BannerURL,
		TrailerUrl:      &req.TrailerURL,
		Description:     &req.Description,
		AgeRating:       &req.AgeRating,
		ReleaseYear:     int32Ptr(int32(req.ReleaseYear)),
		DurationSeconds: int32Ptr(int32(req.DurationSec)),
		IsPremium:       &req.IsPremium,
		IsFeatured:      &req.IsFeatured,
		IsTrending:      &req.IsTrending,
		IsOriginal:      boolPtr(false),
	}

	result, err := h.contentService.CreateContent(r.Context(), c, req.CategoryIDs, req.GenreIDs)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         result.ContentID,
		"status":     "created",
		"categories": result.Categories,
		"genres":     result.Genres,
	})
}

// GetContent handles GET /api/v1/content?id=123, /api/v1/content/{id}, /api/v1/content/slug/{slug}
func (h *ContentHandler) GetContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	var (
		c   *models.Content
		err error
	)
	path := strings.Trim(r.URL.Path, "/")
	if idx := strings.Index(path, "content/slug/"); idx >= 0 {
		slug := strings.Trim(strings.TrimPrefix(path[idx:], "content/slug/"), "/")
		if slug == "" { http.Error(w, "slug required", 400); return }
		c, err = h.contentService.GetContentBySlug(r.Context(), slug)
	} else {
		idStr := r.URL.Query().Get("id")
		var slug string
		if idStr == "" {
			parts := strings.Split(path, "/")
			if len(parts) > 0 {
				last := parts[len(parts)-1]
				if _, e := strconv.ParseInt(last, 10, 64); e == nil {
					idStr = last
				} else if last != "" && last != "content" {
					slug = last
				}
			}
		}
		if slug != "" {
			c, err = h.contentService.GetContentBySlug(r.Context(), slug)
		} else if idStr != "" {
			id, parseErr := strconv.ParseInt(idStr, 10, 64)
			if parseErr != nil { http.Error(w, "invalid content id", 400); return }
			c, err = h.contentService.GetContent(r.Context(), id)
		} else {
			http.Error(w, "content id required", 400)
			return
		}
	}
	if err != nil || c == nil {
		http.Error(w, "content not found", 404)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// ListContent handles GET /api/v1/content?page=1&size=20&type=MOVIE, /search, /content/trending, /content/shorts.
func (h *ContentHandler) ListContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "method not allowed", "message": "method not allowed"})
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}

	pathLower := strings.ToLower(strings.TrimRight(r.URL.Path, "/"))
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	if !strings.Contains(pathLower, "/admin") {
		if status != "SCHEDULED" {
			status = "PUBLISHED"
		}
	}
	contentType := strings.TrimSpace(r.URL.Query().Get("type"))
	if contentType == "" {
		contentType = strings.TrimSpace(r.URL.Query().Get("contentType"))
	}
	var isTrending *bool
	if strings.HasSuffix(pathLower, "/trending") {
		t := true
		isTrending = &t
	} else if strings.HasSuffix(pathLower, "/shorts") && contentType == "" {
		contentType = "SHORT"
	}
	searchQ := r.URL.Query().Get("q")
	if searchQ == "" {
		searchQ = r.URL.Query().Get("query")
	}

	opts := repositories.ListContentOpts{
		Page:        page,
		Size:        size,
		ContentType: contentType,
		Status:      status,
		IsTrending:  isTrending,
		Search:      searchQ,
		OrderBy:     r.URL.Query().Get("order_by"),
		Language:    r.URL.Query().Get("language"),
	}

	items, total, err := h.contentService.ListContent(r.Context(), opts)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error(), "message": err.Error()})
		return
	}

	out := make([]map[string]interface{}, len(items))
	for i, c := range items {
		out[i] = map[string]interface{}{
			"id":                     c.ID,
			"title":                  c.Title,
			"slug":                   c.Slug,
			"description":            c.Description,
			"short_description":      c.ShortDescription,
			"shortDescription":       c.ShortDescription,
			"content_type":           c.ContentType,
			"contentType":            c.ContentType,
			"status":                 c.Status,
			"poster_url":             c.PosterUrl,
			"posterUrl":              c.PosterUrl,
			"landscape_image_url":    c.LandscapeImageUrl,
			"landscapeImageUrl":      c.LandscapeImageUrl,
			"banner_image_url":       c.BannerImageUrl,
			"bannerImageUrl":         c.BannerImageUrl,
			"trailer_url":            c.TrailerUrl,
			"trailerUrl":             c.TrailerUrl,
			"is_featured":            c.IsFeatured,
			"isFeatured":             c.IsFeatured,
			"is_trending":            c.IsTrending,
			"isTrending":             c.IsTrending,
			"is_premium":             c.IsPremium,
			"isPremium":              c.IsPremium,
			"original_language_code": c.OriginalLanguageCode,
			"originalLanguageCode":   c.OriginalLanguageCode,
			"age_rating":             c.AgeRating,
			"ageRating":              c.AgeRating,
			"duration_seconds":       c.DurationSeconds,
			"durationSeconds":        c.DurationSeconds,
			"release_year":           c.ReleaseYear,
			"releaseYear":            c.ReleaseYear,
			"release_date":           c.ReleaseDate,
			"releaseDate":            c.ReleaseDate,
			"scheduled_publish_at":   c.ScheduledPublishAt,
			"scheduledPublishAt":     c.ScheduledPublishAt,
			"access_type":            c.AccessType,
			"accessType":             c.AccessType,
			"monetization":           c.Monetization,
			"view_count":             c.ViewCount,
			"viewCount":              c.ViewCount,
			"created_at":             c.CreatedAt,
			"createdAt":              c.CreatedAt,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content":        out,
		"data":           out,
		"result":         out,
		"items":          out,
		"page":           page,
		"size":           size,
		"total_elements": total,
		"total_pages":    (total + int64(size) - 1) / int64(size),
	})
}

func boolPtr(b bool) *bool { return &b }
