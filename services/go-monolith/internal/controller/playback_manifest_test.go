package controller

import (
	"net/url"
	"strings"
	"testing"
)

func TestResolveHLSManifestURLsKeepsQueryTokenInVideoScope(t *testing.T) {
	base, err := url.Parse("https://video.example.test/video-1/playlist.m3u8?token=HS256-test&expires=1700000000&token_path=%2Fvideo-1%2F&token_ignore_params=true")
	if err != nil {
		t.Fatal(err)
	}
	manifest := `#EXTM3U
#EXT-X-MAP:URI="init.mp4"
quality/playlist.m3u8?profile=hd
../video-2/playlist.m3u8
https://another.example.test/video-1/segment.ts`
	lines := strings.Split(resolveHLSManifestURLs(manifest, base), "\n")
	initURL := strings.TrimSuffix(strings.TrimPrefix(lines[1], `#EXT-X-MAP:URI="`), `"`)
	for _, raw := range []string{initURL, lines[2]} {
		u, err := url.Parse(raw)
		if err != nil || u.Host != base.Host || !strings.HasPrefix(u.Path, "/video-1/") ||
			u.Query().Get("token") != "HS256-test" || u.Query().Get("expires") != "1700000000" ||
			u.Query().Get("token_path") != "/video-1/" || u.Query().Get("token_ignore_params") != "true" {
			t.Fatalf("the same-video asset lost its query token: %q", raw)
		}
	}
	if !strings.Contains(lines[2], "profile=hd") {
		t.Fatalf("variant query parameter lost: %q", lines[2])
	}
	if lines[3] != "https://video.example.test/video-2/playlist.m3u8" || lines[4] != "https://another.example.test/video-1/segment.ts" {
		t.Fatalf("a playback token left the authorized scope: %q, %q", lines[3], lines[4])
	}
}
