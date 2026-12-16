package controller

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/service"
)

func TestSelectSSAIVASTFallsBackToInMobiOnNoFill(t *testing.T) {
	const inline = `<VAST version="4.1"><Ad><InLine><Impression>https://example.com/impression</Impression><Creatives><Creative><Linear><MediaFiles><MediaFile>https://cdn.example.com/ad.mp4</MediaFile></MediaFiles></Linear></Creative></Creatives></InLine></Ad></VAST>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/own":
			fmt.Fprint(w, `<VAST version="4.0"/>`)
		case "/inmobi":
			fmt.Fprint(w, inline)
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer server.Close()

	got := selectSSAIVAST(context.Background(), server.Client(), []string{server.URL + "/own", server.URL + "/inmobi"})
	if string(got) != inline {
		t.Fatalf("expected the InMobi response and its tracking URLs, got %s", got)
	}
	got = selectSSAIVAST(context.Background(), server.Client(), []string{server.URL + "/broken", server.URL + "/own"})
	if hasSSAIVASTAd(got) || !strings.HasPrefix(string(got), "<VAST") {
		t.Fatalf("expected a valid empty VAST response, got %s", got)
	}
}

func TestSSAIOriginKeepsMediaPlaylistInScopeAndSignsSegments(t *testing.T) {
	bunny, _ := url.Parse("https://cdn.example.com/video/playlist.m3u8?token=abc&expires=123")
	origin, _ := url.Parse("https://api.example.com/api/v1/playback/media/ssai/origin/test/playlist.m3u8")
	got := scopedSSAIOriginManifest("#EXTM3U\n720p/playlist.m3u8\n720p/seg.ts\n", bunny, origin, "playlist.m3u8")
	if !strings.Contains(got, "https://api.example.com/api/v1/playback/media/ssai/origin/test/720p/playlist.m3u8") ||
		!strings.Contains(got, "https://cdn.example.com/video/720p/seg.ts?expires=123&token=abc") {
		t.Fatalf("unexpected rewritten manifest: %s", got)
	}
}

func TestSSAIVMAPIncludesSeparateVASTRequestsForEachBreak(t *testing.T) {
	breaks := []service.SSAIAdBreak{
		{ID: "pre", Offset: "start"},
		{ID: "mid-300", Offset: "00:05:00.000"},
		{ID: "post", Offset: "end"},
	}
	var body bytes.Buffer
	if err := writeSSAIVMAP(&body, "https://api.example.com/ads", "ticket+example", breaks); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		XMLName xml.Name
		Breaks  []struct {
			Time string `xml:"timeOffset,attr"`
			Tag  string `xml:"AdSource>AdTagURI"`
		} `xml:"AdBreak"`
	}
	if err := xml.Unmarshal(body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.XMLName.Space != "http://www.iab.net/videosuite/vmap" || len(doc.Breaks) != len(breaks) {
		t.Fatalf("unexpected VMAP document: %s", body.String())
	}
	for i, slot := range doc.Breaks {
		target, err := url.Parse(slot.Tag)
		if err != nil || slot.Time != breaks[i].Offset || target.Query().Get("break") != breaks[i].ID ||
			target.Query().Get("ticket") != "ticket+example" {
			t.Fatalf("unexpected VMAP slot: %v (%v)", slot, err)
		}
	}
}
