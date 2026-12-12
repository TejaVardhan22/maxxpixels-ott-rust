package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type adEventRepositorySpy struct {
	repositories.AdsAdminRepository
	event map[string]interface{}
}

func (s *adEventRepositorySpy) CreateAdEvent(_ context.Context, event map[string]interface{}) error {
	s.event = event
	return nil
}

func TestTrackAdEvent(t *testing.T) {
	for _, tc := range []struct {
		name         string
		path         string
		body         string
		wantStatus   int
		sessionToken string
	}{
		{"missing session", "/api/v1/ads/events", `{"provider_code":"admob","event_type":"IMPRESSION"}`, http.StatusCreated, ""},
		{"null session", "/api/v1/ads/events", `{"provider_code":"admob","event_type":"IMPRESSION","session_token":null}`, http.StatusCreated, ""},
		{"client session", "/api/v1/ads/events", `{"providerCode":"admob","eventType":"IMPRESSION","sessionToken":"test-session"}`, http.StatusCreated, "test-session"},
		{"admob click", "/api/v1/ads/events", `{"providerCode":" AdMob ","eventType":"clicked"}`, http.StatusNoContent, ""},
		{"legacy admob click", "/api/v1/record_ad_click", `{"provider_code":"admob"}`, http.StatusNoContent, ""},
		{"ad manager click", "/api/v1/ads/events", `{"provider_code":"GAM","event_type":"CLICK"}`, http.StatusCreated, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &adEventRepositorySpy{}
			controller := NewAdsController(service.NewAdsDomainService(repo))
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			controller.TrackAdEvent(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusNoContent {
				if repo.event != nil || rec.Body.Len() != 0 {
					t.Fatal("ignored event was persisted or returned a body")
				}
				return
			}
			token, _ := repo.event["session_token"].(string)
			if tc.sessionToken != "" {
				if token != tc.sessionToken {
					t.Fatalf("session token = %q, want %q", token, tc.sessionToken)
				}
			} else if !strings.HasPrefix(token, "ad-event-") {
				t.Fatalf("expected generated session token, got %q", token)
			}
		})
	}
}
