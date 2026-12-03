package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/service"
)

// BannerHandler is a thin HTTP handler for Banner operations.
// It delegates all business logic to BannerService (SOLID: Single Responsibility).
type BannerHandler struct {
	bannerService *service.BannerService
}

// NewBannerHandler creates a BannerHandler.
func NewBannerHandler(bannerService *service.BannerService) *BannerHandler {
	return &BannerHandler{bannerService: bannerService}
}

// ListBanners handles GET /api/v1/banners?platform=MOBILE.
func (h *BannerHandler) ListBanners(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	activeOnly := r.URL.Query().Get("active") != "false"
	platform := r.URL.Query().Get("platform")

	banners, err := h.bannerService.ListBanners(r.Context(), activeOnly, platform)
	if err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}

	out := make([]map[string]interface{}, len(banners))
	for i, b := range banners {
		out[i] = map[string]interface{}{
			"id":               b.ID,
			"content_id":       b.ContentId,
			"image_url":        b.ImageUrl,
			"mobile_image_url": b.MobileImageUrl,
			"title":            b.Title,
			"subtitle":         b.Subtitle,
			"target_url":       b.TargetUrl,
			"placement":        b.Placement,
			"display_order":    b.DisplayOrder,
			"is_active":        b.IsActive,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"banners": out,
		"result": out,
		"data": out,
		"items": out,
	})
}

// CreateBanner handles POST /api/v1/banners.
func (h *BannerHandler) CreateBanner(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var req struct {
		Title        *string `json:"title"`
		Subtitle     *string `json:"subtitle"`
		ImageURL     *string `json:"image_url"`
		MobileURL    *string `json:"mobile_url"`
		TargetURL    *string `json:"target_url"`
		Placement    *string `json:"placement"`
		DisplayOrder int     `json:"display_order"`
		IsActive     bool    `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	b := &models.Banner{
		ImageUrl:    req.ImageURL,
		MobileImageUrl:   req.MobileURL,
		Title:       *req.Title,
		Subtitle:    req.Subtitle,
		TargetUrl:   req.TargetURL,
		Placement:   req.Placement,
		DisplayOrder: int32Ptr(int32(req.DisplayOrder)),
		IsActive:    &req.IsActive,
	}

	id, err := h.bannerService.CreateBanner(r.Context(), b)
	if err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    id,
		"status": "created",
	})
}

// UpdateBanner handles PUT/PATCH /api/v1/banners/:id.
func (h *BannerHandler) UpdateBanner(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "banner id required", 400)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid banner id", 400)
		return
	}

	var req struct {
		Title        *string `json:"title"`
		Subtitle     *string `json:"subtitle"`
		ImageURL     *string `json:"image_url"`
		MobileURL    *string `json:"mobile_url"`
		TargetURL    *string `json:"target_url"`
		Placement    *string `json:"placement"`
		DisplayOrder *int    `json:"display_order"`
		IsActive     *bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	b := &models.Banner{
		ID:           id,
		ImageUrl:     req.ImageURL,
		MobileImageUrl:    req.MobileURL,
		Title:        *req.Title,
		Subtitle:     req.Subtitle,
		TargetUrl:    req.TargetURL,
		Placement:    req.Placement,
		DisplayOrder: intPtrToInt32Ptr(req.DisplayOrder),
		IsActive:     req.IsActive,
	}

	if err := h.bannerService.UpdateBanner(r.Context(), b); err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    id,
		"status": "updated",
	})
}

// DeleteBanner handles DELETE /api/v1/banners/:id.
func (h *BannerHandler) DeleteBanner(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "banner id required", 400)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid banner id", 400)
		return
	}

	if err := h.bannerService.DeleteBanner(r.Context(), id); err != nil {
		writeHandlerError(w, http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    id,
		"status": "deleted",
	})
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func derefBool(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}




func intPtrToInt32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	w := int32(*v)
	return &w
}