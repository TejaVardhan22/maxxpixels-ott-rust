package service

import (
	"context"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type playbackSyncRepo struct {
	repositories.PlaybackAdminRepository
	active                               bool
	revoked                              bool
	episode, position, duration, content int64
	writes                               int
}

func (r *playbackSyncRepo) GetPlaybackSessionMeta(context.Context, string) (int64, string, bool, int64, int64) {
	return 42, "tv-device", r.active, 17, 1000
}
func (r *playbackSyncRepo) IsUserDeviceRevoked(context.Context, int64, string) bool { return r.revoked }
func (r *playbackSyncRepo) PlaybackEntitlementDenial(context.Context, string, int64) (string, error) {
	return "", nil
}
func (r *playbackSyncRepo) UpdatePlaybackSession(_ context.Context, _ int64, _ string, updates map[string]interface{}) (int64, error) {
	if updates["status"] == "STOPPED" {
		r.active = false
	}
	return 99, nil
}
func (r *playbackSyncRepo) ResolveDefaultProfileID(context.Context, int64) int64 { return 1 }
func (r *playbackSyncRepo) UpsertWatchHistory(_ context.Context, _, _, content, episode, position, duration int64, _ float64, _ bool, _ time.Time) error {
	r.content, r.episode, r.position, r.duration = content, episode, position, duration
	r.writes++
	return nil
}

func TestPlaybackSyncCanonicalEpisodeAndFinalPosition(t *testing.T) {
	r := &playbackSyncRepo{active: true}
	s := NewPlaybackDomainService(r, nil, nil)
	ctx := context.Background()
	// A stale or incorrect client episode must not override the authorized session.
	_, err := s.Heartbeat(ctx, 42, map[string]interface{}{"sessionToken": "test", "contentId": int64(1), "episodeId": int64(2), "positionSeconds": int64(123), "durationSeconds": int64(1000)})
	if err != nil || r.content != 99 || r.episode != 17 || r.position != 123 || r.duration != 1000 {
		t.Fatalf("heartbeat sync: %+v, %v", r, err)
	}
	_, err = s.StopPlayback(ctx, 42, map[string]interface{}{"sessionToken": "test", "positionSeconds": int64(321), "durationSeconds": int64(1000)})
	if err != nil || r.active || r.episode != 17 || r.position != 321 || r.writes != 2 {
		t.Fatalf("stop sync: %+v, %v", r, err)
	}
	_, _ = s.StopPlayback(ctx, 42, map[string]interface{}{"sessionToken": "test", "positionSeconds": int64(0), "durationSeconds": int64(1000)})
	if r.writes != 2 {
		t.Fatal("duplicate stop overwrote watch history")
	}
}

func TestPlaybackSyncRevocationAndUnstartedPlayback(t *testing.T) {
	r := &playbackSyncRepo{active: true, revoked: true}
	s := NewPlaybackDomainService(r, nil, nil)
	res, err := s.Heartbeat(context.Background(), 42, map[string]interface{}{"sessionToken": "test"})
	if err != nil || res["active"] != false || r.active || r.writes != 0 {
		t.Fatalf("revocation: %+v, %v", res, err)
	}
	r.active = true
	_, err = s.StopPlayback(context.Background(), 42, map[string]interface{}{"sessionToken": "test"})
	if err != nil || r.active || r.writes != 0 {
		t.Fatalf("unstarted stream changed progress: %+v, %v", r, err)
	}
}
