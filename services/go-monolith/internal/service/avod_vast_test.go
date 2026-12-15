package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type vastTestSettings struct {
	repositories.SettingsAdminRepository
	tag string
}

func (s *vastTestSettings) GetSettingValue(context.Context, string) (string, error) {
	return s.tag, nil
}

func (s *vastTestSettings) UpsertSettings(_ context.Context, values map[string]interface{}) (int, error) {
	s.tag = values[avodVASTSettingKey].(string)
	return 1, nil
}

type vastTestRepository struct {
	stubAdsRepo
	mode string
}

func (r *vastTestRepository) GetContentTargetingMeta(context.Context, int64) (string, string, string) {
	return "kn", "MOVIE", r.mode
}

type vastPlaybackRepository struct {
	stubPlaybackRepo
	mode string
}

func (r *vastPlaybackRepository) GetContentForPlayback(context.Context, int64) (map[string]interface{}, error) {
	return map[string]interface{}{
		"status": "PUBLISHED", "monetization": r.mode, "trailer_url": "https://cdn.example.com/trailer.mp4",
		"hls_url": "https://cdn.example.com/movie.m3u8",
	}, nil
}

func (r *vastPlaybackRepository) HasActiveTVODPurchase(context.Context, int64, int64) (bool, error) {
	return true, nil
}

func TestAVODVASTConfiguredTagAndPaidPlayback(t *testing.T) {
	ctx := context.Background()
	repo := &vastTestRepository{}
	settings := &vastTestSettings{}
	ads := NewAdsDomainService(repo)
	ads.SetVASTSettings(settings)
	tag := "https://ads.maxxpixels.com/delivery/vast?zone=42"

	for _, invalid := range []string{
		"https://ads.maxxpixels.com/", "http://ads.maxxpixels.com/delivery",
		"https://ads.maxxpixels.com.example.net/delivery", "https://ads.maxxpixels.com@other.example/delivery",
	} {
		if status, _, _ := ExtractServiceError(ads.SaveAVODVASTTag(ctx, invalid)); status != http.StatusBadRequest {
			t.Fatalf("invalid VAST tag accepted: %s (status %d)", invalid, status)
		}
	}
	if err := ads.SaveAVODVASTTag(ctx, tag); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, mode       string
		trailer, wantAds bool
	}{
		{"AVOD", "AVOD", false, true},
		{"TVOD", "TVOD", false, false},
		{"SVOD", "SVOD", false, false},
		{"trailer", "AVOD", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo.mode = tc.mode
			if !tc.trailer {
				public := ads.GetPublicAdQueue(ctx, 128, "ANDROID")
				if public["enabled"] != tc.wantAds || tc.wantAds && public["vast_tag_url"] != tag {
					t.Fatalf("unexpected public ad queue: %v", public)
				}
			}
			playback := NewPlaybackDomainService(&vastPlaybackRepository{mode: tc.mode}, ads, nil)
			payload, err := playback.PlayVideo(ctx, 42, 128, 0, "ANDROID", "", map[string]interface{}{"isTrailer": tc.trailer})
			if err != nil {
				t.Fatal(err)
			}
			data := payload["data"].(map[string]interface{})
			if data["showAds"] != tc.wantAds || data["ads"].(map[string]interface{})["enabled"] != tc.wantAds {
				t.Fatalf("unexpected playback ads: %v", data)
			}
			wantTag := interface{}(nil)
			if tc.wantAds {
				wantTag = tag
			}
			if data["vastTagUrl"] != wantTag {
				t.Fatalf("VAST URL = %v, want %v", data["vastTagUrl"], wantTag)
			}
		})
	}

	if err := ads.SaveAVODVASTTag(ctx, ""); err != nil || settings.tag != "" {
		t.Fatalf("could not clear the AVOD tag: %v", err)
	}
}
