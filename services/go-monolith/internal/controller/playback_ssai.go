package controller

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/service"
)

var ssaiHTTPClient = &http.Client{
	Transport: manifestHTTPClient.Transport,
	Timeout:   5 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || req.URL.User != nil || len(via) >= 4 {
			return fmt.Errorf("invalid SSAI redirect")
		}
		return nil
	},
}

func (c *PlaybackController) SSAIManifest(w http.ResponseWriter, r *http.Request) {
	asset := r.PathValue("asset")
	targets, err := c.svc.SSAIPlaybackURLs(r.PathValue("ticket"), asset)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if !strings.HasSuffix(strings.ToLower(asset), ".m3u8") {
		http.Redirect(w, r, targets.Bunny, http.StatusTemporaryRedirect)
		return
	}

	// A stitcher outage must leave the original AVOD stream playable.
	if strings.HasPrefix(r.URL.Path, service.PlaybackSSAIPath+"play/") {
		manifest, base, err := fetchSSAIManifest(r.Context(), targets.Manifest)
		if err != nil {
			http.Redirect(w, r, targets.Origin, http.StatusTemporaryRedirect)
			return
		}
		writeSSAIManifest(w, resolveHLSManifestURLs(manifest, base))
		return
	}

	manifest, _, err := fetchSSAIManifest(r.Context(), targets.Bunny)
	if err != nil {
		WriteErrorJSON(w, http.StatusBadGateway, "AVOD origin unavailable")
		return
	}
	bunnyBase, _ := url.Parse(targets.Bunny)
	originBase, _ := url.Parse(targets.Origin)
	writeSSAIManifest(w, scopedSSAIOriginManifest(manifest, bunnyBase, originBase, asset))
}

func scopedSSAIOriginManifest(manifest string, bunny, origin *url.URL, asset string) string {
	scope := strings.TrimSuffix(bunny.Path, asset)
	proxy := strings.TrimSuffix(origin.Path, asset)
	return rewriteHLSManifestURLs(manifest, func(ref *url.URL) string {
		if ref == nil {
			return ""
		}
		target := bunny.ResolveReference(ref)
		if target.Host != bunny.Host || target.Scheme != "https" || !strings.HasPrefix(target.Path, scope) {
			return target.String()
		}
		refAsset := strings.TrimPrefix(target.Path, scope)
		if strings.HasSuffix(strings.ToLower(refAsset), ".m3u8") {
			return (&url.URL{Scheme: origin.Scheme, Host: origin.Host, Path: proxy + refAsset}).String()
		}
		params := target.Query()
		for _, key := range []string{"token", "expires", "token_path", "token_ignore_params"} {
			params.Set(key, bunny.Query().Get(key))
		}
		target.RawQuery = params.Encode()
		return target.String()
	})
}

func fetchSSAIManifest(ctx context.Context, upstream string) (string, *url.URL, error) {
	body, effective, err := fetchSSAIResponse(ctx, ssaiHTTPClient, upstream, 4<<20)
	if err == nil && !strings.HasPrefix(strings.TrimSpace(string(body)), "#EXTM3U") {
		err = fmt.Errorf("expected an HLS manifest")
	}
	return string(body), effective, err
}

func writeSSAIManifest(w http.ResponseWriter, manifest string) {
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	_, _ = io.WriteString(w, manifest)
}

// SSAIVAST serves the VMAP schedule and resolves the VAST tag for each break.
func (c *PlaybackController) SSAIVAST(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	ticket := query.Get("ticket")
	breaks, err := c.svc.SSAIAdBreaks(r.Context(), ticket)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if id := query.Get("break"); id != "" {
		for _, slot := range breaks {
			if id == slot.ID {
				_, _ = w.Write(selectSSAIVAST(r.Context(), ssaiHTTPClient, slot.Tags))
				return
			}
		}
		_, _ = io.WriteString(w, emptyVAST)
		return
	}
	// Keep a single pre-roll compatible with configurations that already use VAST.
	if len(breaks) == 1 && breaks[0].ID == "pre" {
		_, _ = w.Write(selectSSAIVAST(r.Context(), ssaiHTTPClient, breaks[0].Tags))
		return
	}
	_ = writeSSAIVMAP(w, c.svc.SSAIAdDecisionURL(), ticket, breaks)
}

const emptyVAST = `<VAST version="4.0"></VAST>`

func writeSSAIVMAP(w io.Writer, decisionURL, ticket string, breaks []service.SSAIAdBreak) error {
	type tag struct {
		Template string `xml:"templateType,attr"`
		URL      string `xml:",cdata"`
	}
	type source struct {
		ID              string `xml:"id,attr"`
		FollowRedirects bool   `xml:"followRedirects,attr"`
		Tag             tag    `xml:"vmap:AdTagURI"`
	}
	type scheduledBreak struct {
		ID     string `xml:"breakId,attr"`
		Offset string `xml:"timeOffset,attr"`
		Type   string `xml:"breakType,attr"`
		Source source `xml:"vmap:AdSource"`
	}
	document := struct {
		XMLName xml.Name         `xml:"vmap:VMAP"`
		NS      string           `xml:"xmlns:vmap,attr"`
		Version string           `xml:"version,attr"`
		Breaks  []scheduledBreak `xml:"vmap:AdBreak"`
	}{NS: "http://www.iab.net/videosuite/vmap", Version: "1.0"}
	for _, slot := range breaks {
		query := url.Values{"ticket": {ticket}, "break": {slot.ID}}
		document.Breaks = append(document.Breaks, scheduledBreak{
			ID: slot.ID, Offset: slot.Offset, Type: "linear",
			Source: source{ID: slot.ID, FollowRedirects: true, Tag: tag{Template: "vast", URL: decisionURL + "?" + query.Encode()}},
		})
	}
	return xml.NewEncoder(w).Encode(document)
}

func selectSSAIVAST(ctx context.Context, client *http.Client, tags []string) []byte {
	for _, tag := range tags {
		// Reserve time for the next provider if this one is slow or has no ad.
		attempt, cancel := context.WithTimeout(ctx, 1400*time.Millisecond)
		cacheBuster := fmt.Sprintf("%08d", rand.IntN(100_000_000))
		tag = strings.NewReplacer("[CACHEBUSTING]", cacheBuster, "%5BCACHEBUSTING%5D", cacheBuster).Replace(tag)
		body, _, err := fetchSSAIResponse(attempt, client, tag, 512<<10)
		cancel()
		if err == nil && hasSSAIVASTAd(body) {
			return body
		}
	}
	return []byte(emptyVAST)
}

func hasSSAIVASTAd(body []byte) bool {
	var vast struct {
		XMLName xml.Name `xml:"VAST"`
		Ads     []struct {
			Media    []string `xml:"InLine>Creatives>Creative>Linear>MediaFiles>MediaFile"`
			Wrappers []string `xml:"Wrapper>VASTAdTagURI"`
		} `xml:"Ad"`
	}
	if xml.Unmarshal(body, &vast) != nil {
		return false
	}
	for _, ad := range vast.Ads {
		for _, raw := range append(ad.Media, ad.Wrappers...) {
			u, err := url.Parse(strings.TrimSpace(raw))
			if err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil {
				return true
			}
		}
	}
	return false
}

func fetchSSAIResponse(ctx context.Context, client *http.Client, rawURL string, limit int64) ([]byte, *url.URL, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("SSAI upstream returned %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err == nil && int64(len(body)) > limit {
		err = fmt.Errorf("SSAI upstream response too large")
	}
	return body, res.Request.URL, err
}
