package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type subscriptionStatusRepo struct {
	repositories.CommerceAdminRepository
}

func (subscriptionStatusRepo) EnsureWebhookEventsTable() {}

func (subscriptionStatusRepo) LookupActiveSubscription(_ context.Context, uid int64) (map[string]interface{}, error) {
	return map[string]interface{}{"userId": uid, "planId": 7, "status": "ACTIVE"}, nil
}

func TestPublicSubscriptionStatusDistinguishesInvalidSessionFromGuest(t *testing.T) {
	svc := service.NewCommerceDomainService(subscriptionStatusRepo{}, nil, nil, nil)
	ctrl := NewCommerceController(svc, "subscription-test-secret")
	for _, tc := range []struct {
		name, authorization string
		uid                 int64
		status              int
	}{
		{"guest", "", 0, http.StatusOK},
		{"invalid bearer", "Bearer invalid", 0, http.StatusUnauthorized},
		{"signed-in subscriber", "", 42, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/my-subscription", nil)
			req.Header.Set("Authorization", tc.authorization)
			if tc.uid > 0 {
				req = req.WithContext(context.WithValue(req.Context(), "user_id", tc.uid))
			}
			res := httptest.NewRecorder()
			ctrl.PublicSubscriptionStatus(res, req)
			if res.Code != tc.status || res.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatalf("status = %d, cache control = %q", res.Code, res.Header().Get("Cache-Control"))
			}
			if tc.status == http.StatusOK {
				var payload struct {
					IsSubscribed bool `json:"isSubscribed"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil || payload.IsSubscribed != (tc.uid > 0) {
					t.Fatalf("unexpected subscription response %s (%v)", res.Body, err)
				}
			}
		})
	}
}
