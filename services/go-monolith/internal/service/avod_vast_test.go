package service

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type vastTestSettings struct {
	repositories.SettingsAdminRepository
	tag       string
	inmobiTag string
	breaks    string
}

func (s *vastTestSettings) GetSettingValue(_ context.Context, key string) (string, error) {
	switch key {
	case avodAdBreaksSettingKey:
		return s.breaks, nil
	case inmobiVASTSettingKey:
		return s.inmobiTag, nil
	default:
		return s.tag, nil
	}
}

func (s *vastTestSettings) UpsertSettings(_ context.Context, values map[string]interface{}) (int, error) {
	if tag, ok := values[avodVASTSettingKey].(string); ok {
		s.tag = tag
	}
	if tag, ok := values[inmobiVASTSettingKey].(string); ok {
		s.inmobiTag = tag
	}
	if settings, ok := values[avodAdBreaksSettingKey].(string); ok {
		s.breaks = settings
	}
	return len(values), nil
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
	mode   string
	stream string
}

func (r *vastPlaybackRepository) GetContentForPlayback(context.Context, int64) (map[string]interface{}, error) {
	stream := r.stream
	if stream == "" {
		stream = "https://cdn.example.com/movie.m3u8"
	}
	return map[string]interface{}{
		"status": "PUBLISHED", "monetization": r.mode, "trailer_url": "https://cdn.example.com/trailer.mp4",
		"hls_url": stream, "duration_seconds": 1200,
	}, nil
}

func TestAVODSSAIRequiresConfiguredSourceAndExcludesPaidPlayback(t *testing.T) {
	ctx := context.Background()
	ads := NewAdsDomainService(&vastTestRepository{})
	settings := &vastTestSettings{}
	ads.SetVASTSettings(settings)
	if err := ads.SaveInMobiVASTTag(ctx, "https://inmobi.com.example.net/vast"); err == nil {
		t.Fatal("accepted a non-InMobi tag host")
	}
	ownTag := "https://ads.maxxpixels.com/video/vast?zone=7"
	inmobiTag := "https://video.inmobi.com/vast?placement=5"
	if err := ads.SaveAVODVASTTag(ctx, ownTag); err != nil {
		t.Fatal(err)
	}
	if err := ads.SaveInMobiVASTTag(ctx, inmobiTag); err != nil {
		t.Fatal(err)
	}
	sources := AVODAdTags{MaxxPixels: ownTag, InMobi: inmobiTag}
	if _, err := ads.SaveAVODAdBreakSettings(ctx, AVODAdBreakSettings{MidRoll: sources}); err == nil {
		t.Fatal("accepted mid-roll tags without a break time")
	}
	if _, err := ads.SaveAVODAdBreakSettings(ctx, AVODAdBreakSettings{
		MidRollSeconds: []int64{900, 300, 300, 1500}, MidRoll: sources, PostRoll: sources,
	}); err != nil {
		t.Fatal(err)
	}

	const cdn = "cdn.example.com"
	const asset = "01234567-abcd-4567-8123-0123456789ab/playlist.m3u8"
	repo := &vastPlaybackRepository{mode: "AVOD", stream: "https://" + cdn + "/" + asset}
	playback := NewPlaybackDomainService(repo, ads, nil)
	playback.ConfigureBunnySigning(cdn, "test-signing-key", "https://api.example.com")
	playback.ConfigureAVODSSAI("https://stitcher.example.com/v1/master/config")
	for _, mode := range []string{"AVOD", "TVOD", "SVOD"} {
		t.Run(mode, func(t *testing.T) {
			repo.mode = mode
			resp, err := playback.PlayVideo(ctx, 42, 128, 0, "ANDROID", "", nil)
			if err != nil {
				t.Fatal(err)
			}
			data := resp["data"].(map[string]interface{})
			if data["server_side_ads"] != (mode == "AVOD") || data["showAds"] != false || data["vastTagUrl"] != nil {
				t.Fatalf("unexpected ad mode: %v", data)
			}
			stream := data["streamUrl"].(string)
			route, stitched := strings.CutPrefix(stream, "https://api.example.com"+PlaybackSSAIPath+"play/")
			if stitched != (mode == "AVOD") {
				t.Fatalf("unexpected stream %q", stream)
			}
			if !stitched {
				return
			}
			ticket, playlist, _ := strings.Cut(route, "/")
			urls, err := playback.SSAIPlaybackURLs(ticket, playlist)
			if err != nil {
				t.Fatal(err)
			}
			manifestURL, _ := url.Parse(urls.Manifest)
			originURL, _ := url.Parse(urls.Bunny)
			if manifestURL.Query().Get("ads.ticket") != ticket || originURL.Host != cdn ||
				originURL.Path != "/"+asset || originURL.Query().Get("token") == "" {
				t.Fatalf("unexpected SSAI URLs: %v", urls)
			}
			breaks, err := playback.SSAIAdBreaks(ctx, ticket)
			if err != nil || len(breaks) != 4 {
				t.Fatalf("unexpected VMAP breaks: %v (%v)", breaks, err)
			}
			wantTimes := []string{"start", "00:05:00.000", "00:15:00.000", "end"}
			for i, slot := range breaks {
				if slot.Offset != wantTimes[i] || len(slot.Tags) != 2 || slot.Tags[0] != ownTag || slot.Tags[1] != inmobiTag {
					t.Fatalf("unexpected VAST break: %v", slot)
				}
			}
			if _, err := playback.SSAIPlaybackURLs(ticket, "../other/playlist.m3u8"); err == nil {
				t.Fatal("accepted a path outside the authorized video")
			}
			if _, err := playback.SSAIAdBreaks(ctx, "invalid-ticket"); err == nil {
				t.Fatal("accepted an invalid ad decision ticket")
			}
		})
	}
	repo.mode = "AVOD"
	withoutAds, err := playback.PlayStreamManifest(ctx, 42, 128, 0, "WEB", "", true)
	if err != nil || withoutAds["data"].(map[string]interface{})["server_side_ads"] != false {
		t.Fatalf("content-only manifest returned a stitched stream: %v (%v)", withoutAds, err)
	}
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

func TestAVODVASTClientFallbackOrder(t *testing.T) {
	ctx := context.Background()
	primary := "https://ads.maxxpixels.com/delivery/vast?zone=42"
	fallback := "https://ads.inmobi.com/vast?placement=42"
	ads := NewAdsDomainService(&vastTestRepository{mode: "AVOD"})
	ads.SetVASTSettings(&vastTestSettings{tag: primary, inmobiTag: fallback})
	queue, first, enabled := ads.BuildAdQueue(ctx, 128, "ANDROID", "kn", "MOVIE")
	breaks := queue["pre_roll"].([]map[string]interface{})
	if !enabled || first != primary || len(breaks) != 1 {
		t.Fatalf("unexpected ad break: %v", queue)
	}
	tags := breaks[0]["vast_tag_urls"].([]string)
	if len(tags) != 2 || tags[0] != primary || tags[1] != fallback {
		t.Fatalf("unexpected candidate order: %v", tags)
	}
	playback := NewPlaybackDomainService(&vastPlaybackRepository{mode: "AVOD"}, ads, nil)
	payload, err := playback.PlayVideo(ctx, 42, 128, 0, "WEB", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	data := payload["data"].(map[string]interface{})
	tags = data["vast_tag_urls"].([]string)
	if len(tags) != 2 || tags[1] != fallback {
		t.Fatalf("unexpected playback tags: %v", tags)
	}
}
