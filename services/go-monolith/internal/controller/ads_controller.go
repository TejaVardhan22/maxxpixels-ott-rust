package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/service"
)

// AdsController handles public ad queues and admin ad campaigns/providers/performance/events.
type AdsController struct {
	svc *service.AdsDomainService
}

// NewAdsController creates an AdsController.
func NewAdsController(svc *service.AdsDomainService) *AdsController {
	return &AdsController{svc: svc}
}

func (c *AdsController) PublicAdQueue(w http.ResponseWriter, r *http.Request) {
	contentID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("video_id")), 10, 64)
	if contentID == 0 {
		contentID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("content_id")), 10, 64)
	}
	devParam := strings.TrimSpace(r.URL.Query().Get("device"))
	devType := DetectClientPlatform(r, map[string]interface{}{"device": devParam})
	WriteJSON(w, c.svc.GetPublicAdQueue(r.Context(), contentID, devType))
}

func (c *AdsController) AdminAdsRouter(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/ads", "api/admin/ads", "admin/ads")

	if len(parts) == 1 && parts[0] == "avod-ad-breaks" {
		var settings service.AVODAdBreakSettings
		var err error
		switch r.Method {
		case http.MethodGet:
			settings, err = c.svc.AVODAdBreakSettings(ctx)
		case http.MethodPut:
			r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&settings); err != nil {
				WriteErrorJSON(w, http.StatusBadRequest, "Invalid AVOD ad break settings.")
				return
			}
			settings, err = c.svc.SaveAVODAdBreakSettings(ctx, settings)
		default:
			WriteErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed.")
			return
		}
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, settings)
		return
	}

	if len(parts) == 1 && (parts[0] == "avod-vast" || parts[0] == "avod-inmobi-vast") {
		getTag, saveTag := c.svc.AVODVASTTag, c.svc.SaveAVODVASTTag
		if parts[0] == "avod-inmobi-vast" {
			getTag, saveTag = c.svc.InMobiVASTTag, c.svc.SaveInMobiVASTTag
		}
		switch r.Method {
		case http.MethodGet:
			tag, err := getTag(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, map[string]string{"tagUrl": tag})
		case http.MethodPut:
			body, err := DecodeJSONMap(r, false)
			tag, ok := body["tagUrl"].(string)
			if err != nil || !ok {
				WriteErrorJSON(w, http.StatusBadRequest, "A VAST tag URL is required.")
				return
			}
			if err := saveTag(ctx, tag); err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, map[string]string{"tagUrl": strings.TrimSpace(tag)})
		default:
			WriteErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
		return
	}

	if len(parts) >= 1 && parts[0] == "campaigns" {
		if r.Method == http.MethodGet {
			rows, _ := c.svc.ListCampaigns(ctx)
			WriteJSON(w, rows)
			return
		}
	}
	if len(parts) >= 1 && parts[0] == "providers" {
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				rows, _ := c.svc.ListProviders(ctx)
				WriteJSON(w, rows)
			case http.MethodPost:
				body, err := DecodeJSONMap(r, false)
				if err != nil {
					http.Error(w, "invalid json", http.StatusBadRequest)
					return
				}
				created, _ := c.svc.CreateProvider(ctx, body)
				WriteStatusJSON(w, http.StatusCreated, created)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}
		id, err := strconv.ParseInt(parts[1], 10, 64)
		if err == nil && (r.Method == http.MethodPut || r.Method == http.MethodPatch) {
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			_ = c.svc.UpdateProvider(ctx, id, body)
			WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
			return
		}
	}
	if len(parts) >= 1 && parts[0] == "performance" {
		WriteJSON(w, c.svc.GetAdPerformance(ctx))
		return
	}
	if len(parts) >= 1 && (parts[0] == "events" || parts[len(parts)-1] == "events") {
		if r.Method == http.MethodGet {
			rows, _ := c.svc.ListAdEvents(ctx)
			WriteJSON(w, rows)
			return
		}
		if r.Method == http.MethodPost {
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateAdEvent(ctx, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			if created == nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
			return
		}
	}
	if len(parts) == 0 && r.Method == http.MethodGet {
		rows, _ := c.svc.ListCampaigns(ctx)
		WriteJSON(w, rows)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *AdsController) TrackAdEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, err := DecodeJSONMap(r, true)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if strings.Contains(strings.ToLower(r.URL.Path), "record_ad_click") {
		if _, ok := body["eventType"]; !ok && body["event_type"] == nil {
			body["event_type"] = "CLICK"
		}
	}
	created, svcErr := c.svc.CreateAdEvent(r.Context(), body)
	if svcErr != nil {
		WriteServiceError(w, svcErr)
		return
	}
	if created == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	WriteStatusJSON(w, http.StatusCreated, created)
}
