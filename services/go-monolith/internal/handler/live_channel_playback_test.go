package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/pkg/models"
)

func TestLiveChannelInAppSources(t *testing.T) {
	for _, tc := range []struct{ name, configured, url, kind string }{
		{"direct HLS", "https://streams.example.com/live.m3u8?token=123", "https://streams.example.com/live.m3u8?token=123", "hls"},
		{"YouTube live", "https://www.youtube.com/live/AbCdEf012_3?si=tracking", "https://www.youtube.com/embed/AbCdEf012_3?autoplay=1&playsinline=1", "embed"},
		{"YouTube short link", "https://youtu.be/AbCdEf012_3", "https://www.youtube.com/embed/AbCdEf012_3?autoplay=1&playsinline=1", "embed"},
		{"Twitch channel", "https://twitch.tv/Channel_1", "https://player.twitch.tv/?channel=channel_1&autoplay=true", "embed"},
		{"unknown page", "https://example.com/live", "", ""},
		{"provider lookalike", "https://youtube.com.example.com/live/AbCdEf012_3", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotURL, gotKind := liveChannelSource(&models.LiveChannel{StreamUrl: tc.configured})
			if gotURL != tc.url || gotKind != tc.kind {
				t.Fatalf("source = (%q, %q), want (%q, %q)", gotURL, gotKind, tc.url, tc.kind)
			}
		})
	}
}

func TestLiveEmbedPageUsesTheRequestHostForTwitch(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "https://api.example.com/api/v1/live/channels/1/embed", nil)
	response := httptest.NewRecorder()
	serveLiveChannelEmbed(response, request, "https://player.twitch.tv/?channel=channel_1", "Live News")

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "parent=api.example.com") {
		t.Fatalf("embed returned %d %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `sandbox="allow-scripts allow-same-origin allow-presentation"`) {
		t.Fatal("embed must restrict top-level navigation and popup windows")
	}
}
