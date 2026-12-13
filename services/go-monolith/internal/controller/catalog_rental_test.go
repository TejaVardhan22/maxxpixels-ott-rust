package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type rentalCatalogRepo struct {
	repositories.CatalogAdminRepository
}

func (rentalCatalogRepo) GetPublicCatalogDetail(context.Context, string, string) (map[string]interface{}, error) {
	return map[string]interface{}{"id": int64(7), "monetization": "TVOD"}, nil
}

type rentalCommerceRepo struct {
	repositories.CommerceAdminRepository
}

func (rentalCommerceRepo) EnsureWebhookEventsTable() {}

func (rentalCommerceRepo) GetActiveTVODRental(_ context.Context, userID, contentID int64) (bool, *time.Time, error) {
	return userID == 42 && contentID == 7, nil, nil
}

func TestCatalogDetailReportsActiveRentalToLegacyAndroid(t *testing.T) {
	const secret = "catalog-rental-test-secret"
	ctrl := NewCatalogController(service.NewCatalogDomainService(rentalCatalogRepo{}, nil, nil))
	ctrl.SetRentalStatus(service.NewCommerceDomainService(rentalCommerceRepo{}, nil, nil, nil), secret)

	for _, tc := range []struct {
		name, path, signingSecret string
		userID                    int64
		active                    bool
	}{
		{"renter by slug", "/api/v1/catalog/example-movie", secret, 42, true},
		{"renter by id", "/api/v1/catalog/content/id/7", secret, 42, true},
		{"different viewer", "/api/v1/catalog/7", secret, 43, false},
		{"guest", "/api/v1/catalog/7", "", 0, false},
		{"invalid signature", "/api/v1/catalog/7", "incorrect-secret", 42, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.signingSecret != "" {
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"userId": tc.userID, "tokenType": "access", "exp": time.Now().Add(time.Hour).Unix(),
				}).SignedString([]byte(tc.signingSecret))
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
			}
			res := httptest.NewRecorder()
			ctrl.PublicCatalogRouter(res, req)
			if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatalf("status = %d, cache control = %q", res.Code, res.Header().Get("Cache-Control"))
			}
			var payload struct {
				Data struct {
					IsRented      int `json:"isRented"`
					IsRentedSnake int `json:"is_rented"`
				}
			}
			if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if (payload.Data.IsRented == 1) != tc.active || (payload.Data.IsRentedSnake == 1) != tc.active {
				t.Fatalf("active = %t, received %s", tc.active, res.Body)
			}
		})
	}
}
