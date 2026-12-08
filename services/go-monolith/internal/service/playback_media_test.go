package service

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type playbackMediaRepo struct {
	repositories.PlaybackAdminRepository
	active             bool
	entitlementExpired bool
}

func (r *playbackMediaRepo) PlaybackMediaAllowed(_ context.Context, sessionID string, userID int64) (bool, error) {
	return r.active && sessionID == "sess_test" && userID == 42, nil
}

func (r *playbackMediaRepo) PlaybackEntitlementDenial(_ context.Context, _ string, _ int64) (string, error) {
	if r.entitlementExpired {
		return "TVOD_RENTAL_REQUIRED", nil
	}
	return "", nil
}

func TestPlaybackMediaStopsServingRevokedSessions(t *testing.T) {
	const videoID = "11111111-2222-3333-4444-555555555555"
	const cdn = "video.example.com"
	repo := &playbackMediaRepo{active: true}
	svc := NewPlaybackDomainService(repo, nil, nil)
	svc.ConfigureBunnySigning(cdn, "test-signing-key", "https://api.example.com")
	raw, err := svc.protectedPlaybackURL("https://"+cdn+"/"+videoID+"/playlist.m3u8", "sess_test", 42, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	link, err := url.Parse(raw)
	if err != nil || link.Host != "api.example.com" || !strings.HasPrefix(link.Path, PlaybackMediaPath) {
		t.Fatalf("client received unexpected playback endpoint %q", raw)
	}
	ticket, asset, _ := strings.Cut(strings.TrimPrefix(link.Path, PlaybackMediaPath), "/")
	media, err := svc.PlaybackMedia(context.Background(), ticket, asset)
	if err != nil {
		t.Fatalf("expected the server to fetch a signed CDN URL: %v", err)
	}
	upstream, err := url.Parse(media.Upstream)
	if err != nil || upstream.Host != cdn || upstream.Path != "/"+videoID+"/playlist.m3u8" ||
		!strings.HasPrefix(upstream.Query().Get("token"), "HS256-") {
		t.Fatal("the upstream URL must retain the media path and use a query-string token")
	}
	if got := media.ManifestReference(&url.URL{Path: "segments/part001.ts"}); !strings.HasPrefix(got, "https://api.example.com"+PlaybackMediaPath) {
		t.Fatalf("segment does not stay behind the media gateway: %q", got)
	}
	if got := media.ManifestReference(&url.URL{Scheme: "https", Host: "other.example.com", Path: "/part001.ts"}); got != "" {
		t.Fatalf("manifest accepted an external segment: %q", got)
	}
	repo.entitlementExpired = true
	if _, err := svc.PlaybackMedia(context.Background(), ticket, "segments/part001.ts"); err == nil {
		t.Fatal("expired entitlement authorized a subsequent segment")
	} else if status, _, _ := ExtractServiceError(err); status != http.StatusForbidden {
		t.Fatalf("expired entitlement status = %d, want 403", status)
	}
	repo.entitlementExpired = false
	repo.active = false
	if _, err := svc.PlaybackMedia(context.Background(), ticket, "segments/part001.ts"); err == nil {
		t.Fatal("revoked session authorized a subsequent segment")
	} else if status, _, _ := ExtractServiceError(err); status != http.StatusForbidden {
		t.Fatalf("revoked session status = %d, want 403", status)
	}
}
