package service

import (
	"github.com/maxxpixels/go-monolith/internal/repository"
	"gorm.io/gorm"
	"testing"
)

func TestSeasonWriteValidation(t *testing.T) {
	for _, raw := range []interface{}{nil, 0, -1, 1.5, "wrong", 2147483648.0} {
		if err := validateSeasonWrite(map[string]interface{}{"season_number": raw}, true); err == nil {
			t.Fatalf("accepted invalid season number %v", raw)
		}
	}
	if err := validateSeasonWrite(map[string]interface{}{"season_number": 1, "release_date": "not-a-date"}, true); err == nil {
		t.Fatal("accepted invalid date")
	}
	body := map[string]interface{}{"season_number": float64(1), "release_date": ""}
	if err := validateSeasonWrite(body, true); err != nil || body["release_date"] != nil {
		t.Fatalf("valid payload rejected: %v %v", body, err)
	}
	for _, tc := range []struct {
		err    error
		status int
	}{{gorm.ErrRecordNotFound, 404}, {repository.ErrSeasonNumberConflict, 409}, {repository.ErrSeriesMappingConflict, 409}} {
		status, _, _ := ExtractServiceError(mapSeriesWriteError(tc.err))
		if status != tc.status {
			t.Fatalf("status %d, expected %d", status, tc.status)
		}
	}
}
