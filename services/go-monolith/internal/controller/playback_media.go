package controller

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/maxxpixels/go-monolith/internal/service"
)

var playbackMediaClient = &http.Client{
	Transport: func() *http.Transport {
		transport := manifestHTTPClient.Transport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 10 * time.Second
		return transport
	}(),
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func fetchPlaybackMedia(client *http.Client, req *http.Request) (*http.Response, error) {
	started := time.Now()
	resp, err := client.Do(req)
	if err != nil || time.Since(started) >= 2*time.Second || resp.Header.Get("Retry-After") != "" {
		return resp, err
	}
	switch resp.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		resp.Body.Close()
	default:
		return resp, nil
	}
	timer := time.NewTimer(150 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case <-timer.C:
		return client.Do(req.Clone(req.Context()))
	}
}

// HTTP transport errors can contain signed URLs. Record categories only.
func playbackUpstreamError(err error) string {
	var dns *net.DNSError
	var network net.Error
	var certificate *tls.CertificateVerificationError
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
		return "upstream timed out"
	case errors.As(err, &dns):
		return "upstream DNS lookup failed"
	case errors.As(err, &certificate):
		return "upstream TLS certificate verification failed"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "upstream connection refused"
	case errors.Is(err, syscall.ECONNRESET):
		return "upstream connection reset"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "upstream closed the response early"
	default:
		return "upstream request failed"
	}
}

func writePlaybackMediaError(w http.ResponseWriter, playlist bool, reason string) {
	kind := "asset"
	if playlist {
		kind = "manifest"
	}
	WriteServiceError(w, service.NewServiceError(http.StatusBadGateway, "playback "+kind+": "+reason))
}

func protectedManifest(text string, access service.PlaybackMediaAccess) (string, error) {
	if !strings.HasPrefix(strings.TrimSpace(text), "#EXTM3U") {
		return "", fmt.Errorf("invalid playback manifest")
	}
	outOfScope := false
	rewritten := rewriteHLSManifestURLs(text, func(ref *url.URL) string {
		if ref == nil {
			outOfScope = true
			return ""
		}
		target := access.ManifestReference(ref)
		if target == "" {
			outOfScope = true
		}
		return target
	})
	if outOfScope {
		return "", fmt.Errorf("manifest contains an unsupported media location")
	}
	return rewritten, nil
}

// PlaybackMedia streams a protected Bunny asset after checking the current session.
func (c *PlaybackController) PlaybackMedia(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	asset := r.PathValue("asset")
	access, err := c.svc.PlaybackMedia(r.Context(), r.PathValue("ticket"), asset)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	proxyPlaybackMedia(w, r, asset, access, playbackMediaClient)
}

func proxyPlaybackMedia(w http.ResponseWriter, r *http.Request, asset string, access service.PlaybackMediaAccess, client *http.Client) {
	playlist := strings.HasSuffix(strings.ToLower(asset), ".m3u8")
	ctx := r.Context()
	if playlist {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, access.Upstream, nil)
	if err != nil {
		writePlaybackMediaError(w, playlist, "invalid upstream request")
		return
	}
	if !playlist {
		req.Header.Set("Range", r.Header.Get("Range"))
	}
	resp, err := fetchPlaybackMedia(client, req)
	if err != nil {
		if r.Context().Err() == nil {
			writePlaybackMediaError(w, playlist, playbackUpstreamError(err))
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		w.Header().Set("Content-Range", resp.Header.Get("Content-Range"))
		w.WriteHeader(resp.StatusCode)
		return
	}
	if resp.StatusCode != http.StatusOK && (playlist || resp.StatusCode != http.StatusPartialContent) {
		writePlaybackMediaError(w, playlist, fmt.Sprintf("upstream returned HTTP %d", resp.StatusCode))
		return
	}
	w.Header().Set("X-Session-Id", access.SessionID)
	if playlist {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		if r.Method == http.MethodHead {
			return
		}
		const maxManifest = 4 << 20
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifest+1))
		if err != nil {
			if r.Context().Err() == nil {
				writePlaybackMediaError(w, playlist, playbackUpstreamError(err))
			}
			return
		}
		if len(body) > maxManifest {
			writePlaybackMediaError(w, playlist, "upstream manifest exceeded the byte limit")
			return
		}
		rewritten, err := protectedManifest(string(body), access)
		if err != nil {
			writePlaybackMediaError(w, playlist, err.Error())
			return
		}
		_, _ = io.WriteString(w, rewritten)
		return
	}
	// Asset bytes can be viewed by players, but must never execute as a page on the API origin.
	w.Header().Set("Content-Security-Policy", "sandbox")
	contentType := "application/octet-stream"
	switch strings.ToLower(path.Ext(asset)) {
	case ".ts":
		contentType = "video/mp2t"
	case ".mp4", ".m4s":
		contentType = "video/mp4"
	case ".aac":
		contentType = "audio/aac"
	case ".m4a":
		contentType = "audio/mp4"
	case ".vtt":
		contentType = "text/vtt"
	}
	w.Header().Set("Content-Type", contentType)
	for _, key := range []string{"Content-Length", "Content-Range", "Accept-Ranges"} {
		if value := resp.Header.Get(key); value != "" {
			w.Header().Set(key, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, resp.Body)
	}
}
