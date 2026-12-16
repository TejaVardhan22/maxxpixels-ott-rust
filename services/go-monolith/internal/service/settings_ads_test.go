package service

import (
	"context"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type publicAdsSettingsRepo struct {
	repositories.SettingsAdminRepository
	rows []map[string]interface{}
}

func (r publicAdsSettingsRepo) ListPublicSettingsRaw(context.Context) ([]map[string]interface{}, error) {
	return r.rows, nil
}

func TestPublicAdSettingsCorrectLegacyMaxxPixelsAdUnits(t *testing.T) {
	repo := publicAdsSettingsRepo{rows: []map[string]interface{}{
		{"key": "admob_banner_id", "value": "ca-app-pub-2191993313473081/7343539365"},
		{"key": "admob_interstitial_id", "value": "ca-app-pub-2191993313473081/8776873716"},
		{"key": "admob_enabled", "value": "false"},
	}}
	svc := NewSettingsDomainService(repo, nil, nil)
	settings := svc.GetPublicSettings(context.Background())["settings"].(map[string]interface{})
	if settings["admob_banner_id"] != "ca-app-pub-2191993313473081/9642555174" ||
		settings["admob_interstitial_id"] != "ca-app-pub-2191993313473081/2987672632" ||
		settings["admob_enabled"] != "false" {
		t.Fatalf("unexpected public ad settings: %v", settings)
	}
}
