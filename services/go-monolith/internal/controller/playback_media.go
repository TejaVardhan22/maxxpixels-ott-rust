package controller

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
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
	playlist := strings.HasSuffix(strings.ToLower(asset), ".m3u8")
	req, err := http.NewRequestWithContext(r.Context(), r.Method, access.Upstream, nil)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "Playback media unavailable")
		return
	}
	if !playlist {
		req.Header.Set("Range", r.Header.Get("Range"))
	}
	resp, err := playbackMediaClient.Do(req)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "Playback media unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		w.Header().Set("Content-Range", resp.Header.Get("Content-Range"))
		w.WriteHeader(resp.StatusCode)
		return
	}
	if resp.StatusCode != http.StatusOK && (playlist || resp.StatusCode != http.StatusPartialContent) {
		WriteErrorJSON(w, http.StatusBadGateway, "Playback media unavailable")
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
		if err != nil || len(body) > maxManifest {
			WriteErrorJSON(w, http.StatusBadGateway, "Playback manifest unavailable")
			return
		}
		rewritten, err := protectedManifest(string(body), access)
		if err != nil {
			WriteErrorJSON(w, http.StatusBadGateway, err.Error())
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
