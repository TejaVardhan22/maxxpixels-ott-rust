package controller

import (
	"fmt"
	"net/http"

	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/service"
)

// AnalyticsController handles admin dashboard KPIs, live telemetry, platform analytics, and public event ingest.
type AnalyticsController struct {
	svc *service.AnalyticsDomainService
}

// NewAnalyticsController creates an AnalyticsController.
func NewAnalyticsController(svc *service.AnalyticsDomainService) *AnalyticsController {
	return &AnalyticsController{svc: svc}
}

func (c *AnalyticsController) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, c.svc.GetDashboard(r.Context()))
}

func (c *AnalyticsController) AdminAnalyticsLive(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, c.svc.GetLiveAnalytics(r.Context()))
}

func (c *AnalyticsController) AdminDashboardLive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	result, err := c.svc.GetDashboardLive(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, result)
}

func (c *AnalyticsController) AdminAnalytics(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, c.svc.GetAnalytics(r.Context(), r.URL.Query().Get("timeframe")))
}

func (c *AnalyticsController) RecordAnalyticsEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSON(w, map[string]interface{}{"status": "ok"})
		return
	}
	body, _ := DecodeJSONMap(r, true)
	contentID := repository.ToInt64(repository.FirstNonNil(body["contentId"], body["content_id"], body["videoId"], body["video_id"]))
	eventType := fmt.Sprintf("%v", body["eventType"])
	if eventType == "<nil>" {
		eventType = fmt.Sprintf("%v", body["event_type"])
	}
	title := fmt.Sprintf("%v", body["contentTitle"])
	if title == "<nil>" {
		title = ""
	}
	c.svc.RecordAnalyticsEvent(contentID, title, eventType)
	WriteJSON(w, map[string]interface{}{"status": "ok"})
}

func (c *AnalyticsController) InvestorDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	resp, err := c.svc.GetInvestorDashboard(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}
