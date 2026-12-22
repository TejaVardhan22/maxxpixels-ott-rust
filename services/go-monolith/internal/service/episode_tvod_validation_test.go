package service

import (
	"github.com/maxxpixels/go-monolith/internal/repository"
	"gorm.io/gorm"
	"testing"
)

func TestEpisodeRentalValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		body  map[string]interface{}
		valid bool
	}{
		{"series only", map[string]interface{}{"rent_price": 0}, true},
		{"episode rental", map[string]interface{}{"rent_price": 10, "validity_hours": 48}, true},
		{"missing duration", map[string]interface{}{"rent_price": 10}, false},
		{"negative price", map[string]interface{}{"rent_price": -1}, false},
		{"sub rupee", map[string]interface{}{"rent_price": 0.5, "validity_hours": 24}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (validateEpisodeRental(tc.body) == nil) != tc.valid {
				t.Fatalf("unexpected validation result for %v", tc.body)
			}
		})
	}
}

func TestEpisodeWriteErrorMapping(t *testing.T) {
	status, msg, payload := ExtractServiceError(mapEpisodeWriteError(repository.ErrEpisodeRentalSchemaNotReady))
	if status != 409 || msg == "" || payload["code"] != "EPISODE_RENTAL_SCHEMA_NOT_READY" {
		t.Fatalf("unexpected migration error response: %d %s %v", status, msg, payload)
	}
	status, _, _ = ExtractServiceError(mapEpisodeWriteError(gorm.ErrRecordNotFound))
	if status != 404 {
		t.Fatalf("expected 404, got %d", status)
	}
	if mapEpisodeWriteError(nil) != nil {
		t.Fatal("nil error should remain nil")
	}
}
