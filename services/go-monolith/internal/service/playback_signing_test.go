package service

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignBunnyPlaybackScopesTokenToVideo(t *testing.T) {
	const host = "video.example.com"
	const media = "/11111111-2222-3333-4444-555555555555/playlist.m3u8"
	const expectedScope = "/11111111-2222-3333-4444-555555555555/"
	expiry := time.Unix(1700000000, 0)
	got, err := signBunnyPlayback("https://"+host+media, host, "test-only", expiry)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	token, file, _ := strings.Cut(strings.TrimPrefix(parsed.EscapedPath(), "/"), "/")
	params, err := url.ParseQuery(token)
	if err != nil {
		t.Fatal(err)
	}
	if params.Get("token_path") != expectedScope || params.Get("expires") != "1700000000" ||
		!strings.HasPrefix(params.Get("bcdn_token"), "HS256-") || "/"+file != media {
		t.Fatalf("unexpected signed playlist URL %q", got)
	}
	const external = "https://another.example.com/playlist.m3u8"
	if got, err := signBunnyPlayback(external, host, "test-only", expiry); err != nil || got != external {
		t.Fatalf("external origin got %q, %v", got, err)
	}
}
