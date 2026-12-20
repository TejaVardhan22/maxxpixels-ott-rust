package controller

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

type playbackTestTransport func(*http.Request) (*http.Response, error)

func (f playbackTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPlaybackProxyReportsSafeUpstreamReason(t *testing.T) {
	const prefix = service.PlaybackMediaPath
	const ticket = "private-ticket"
	const asset = "private-asset.ts"
	const upstream = "https://upstream.example.test/private-asset.ts?token=private-signature"
	for _, tc := range []struct {
		name   string
		status int
		err    error
		reason string
	}{
		{"provider rejection", http.StatusForbidden, nil, "playback asset: upstream returned HTTP 403"},
		{"connection failure", 0, syscall.ECONNREFUSED, "playback asset: upstream connection refused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var record httpx.ServerErrorRecord
			httpx.SetServerErrorRecorder(func(r httpx.ServerErrorRecord) { record = r })
			defer httpx.SetServerErrorRecorder(nil)
			calls := 0
			client := &http.Client{Transport: playbackTestTransport(func(*http.Request) (*http.Response, error) {
				calls++
				if tc.err != nil {
					return nil, tc.err
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader("private-response"))}, nil
			})}
			handler := httpx.MonitoringMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				proxyPlaybackMedia(w, r, asset, service.PlaybackMediaAccess{Upstream: upstream}, client)
			}))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, prefix+ticket+"/"+asset, nil))
			if rec.Code != http.StatusBadGateway || record.Status != http.StatusBadGateway || calls != 1 {
				t.Fatalf("status=%d recorded status=%d upstream calls=%d", rec.Code, record.Status, calls)
			}
			if record.Path != prefix || record.ReferenceID == "" || record.RawError != tc.reason {
				t.Fatalf("unexpected error record: %+v", record)
			}
			public := rec.Body.String()
			if !strings.Contains(public, record.ReferenceID) || strings.Contains(public, tc.reason) || strings.Contains(public, "private-") {
				t.Fatalf("unexpected public response: %s", public)
			}
		})
	}
}

func TestPlaybackProxyRetriesTransientGatewayErrorBeforeStreaming(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: playbackTestTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if got := req.Header.Get("Range"); got != "bytes=0-2" {
			t.Fatalf("request %d dropped its Range header: %q", calls, got)
		}
		if calls == 1 {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
		}
		return &http.Response{
			StatusCode: http.StatusPartialContent,
			Header:     http.Header{"Content-Range": {"bytes 0-2/10"}},
			Body:       io.NopCloser(strings.NewReader("abc")),
		}, nil
	})}
	req := httptest.NewRequest(http.MethodGet, service.PlaybackMediaPath+"test/clip.ts", nil)
	req.Header.Set("Range", "bytes=0-2")
	rec := httptest.NewRecorder()
	proxyPlaybackMedia(rec, req, "clip.ts", service.PlaybackMediaAccess{Upstream: "https://upstream.example.test/clip.ts"}, client)
	if calls != 2 || rec.Code != http.StatusPartialContent || rec.Header().Get("Content-Range") != "bytes 0-2/10" ||
		rec.Body.String() != "abc" {
		t.Fatalf("calls=%d status=%d headers=%v body=%q", calls, rec.Code, rec.Header(), rec.Body.String())
	}
}
