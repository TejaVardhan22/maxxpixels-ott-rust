package handler

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	mediastreamer "github.com/maxxpixels/go-monolith/internal/media-streamer"
	"github.com/maxxpixels/go-monolith/pkg/config"
)

// StorageHandler handles file uploads to Bunny Storage (images) and Bunny Stream (videos).
type StorageHandler struct {
	uploadsDir     string
	bunnyZoneName  string
	bunnyAccessKey string
	bunnyPullZone  string
	bunnyEndpoint  string
	bunnyEnabled   bool
	bunnyStream    *mediastreamer.BunnyStreamClient
	httpClient     *http.Client
}

func resolveBunnyStorageEndpoint() string {
	ep := strings.TrimRight(strings.TrimSpace(os.Getenv("BUNNY_STORAGE_ENDPOINT")), "/")
	if ep == "" {
		region := strings.ToLower(strings.TrimSpace(os.Getenv("BUNNY_STORAGE_REGION")))
		switch region {
		case "", "sg":
			ep = "https://sg.storage.bunnycdn.net"
		case "de", "falkenstein":
			ep = "https://storage.bunnycdn.com"
		default:
			ep = fmt.Sprintf("https://%s.storage.bunnycdn.net", region)
		}
	}
	if !strings.HasPrefix(ep, "http://") && !strings.HasPrefix(ep, "https://") {
		ep = "https://" + ep
	}
	return ep
}

// NewStorageHandler creates a storage handler.
func NewStorageHandler(cfg *config.AppConfig, bunnyStream *mediastreamer.BunnyStreamClient) *StorageHandler {
	uploadsDir := os.Getenv("UPLOADS_DIR")
	if uploadsDir == "" {
		uploadsDir = "/tmp/maxx-uploads"
	}
	_ = os.MkdirAll(uploadsDir, 0755)

	zoneName := strings.TrimSpace(cfg.BunnyStorageZoneName)
	if zoneName == "" {
		zoneName = strings.TrimSpace(os.Getenv("BUNNY_STORAGE_ZONE"))
	}
	h := &StorageHandler{
		uploadsDir:     uploadsDir,
		bunnyZoneName:  zoneName,
		bunnyAccessKey: strings.TrimSpace(cfg.BunnyStorageZonePass),
		bunnyPullZone:  strings.Trim(strings.TrimSpace(cfg.BunnyPullZoneDomain), "/"),
		bunnyEndpoint:  resolveBunnyStorageEndpoint(),
		bunnyStream:    bunnyStream,
		httpClient:     &http.Client{Timeout: 120 * time.Second},
	}
	h.bunnyEnabled = h.bunnyZoneName != "" && h.bunnyAccessKey != ""
	return h
}

// Upload handles storage uploads. Videos go to Bunny Stream; images/files go to Bunny Storage.
func (h *StorageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeHandlerError(w, http.StatusBadRequest, fmt.Errorf("invalid upload form: %w", err))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		for _, name := range []string{"video", "upload", "media"} {
			file, header, err = r.FormFile(name)
			if err == nil {
				break
			}
		}
		if err != nil {
			http.Error(w, "file field is required", 400)
			return
		}
	}
	defer file.Close()

	folder := strings.Trim(strings.TrimSpace(r.FormValue("folder")), "/")
	if folder == "" {
		folder = "uploads"
	}
	filename := sanitizeFilename(filepath.Base(header.Filename))
	if filename == "" || filename == "." || filename == ".." {
		filename = fmt.Sprintf("upload-%d", time.Now().UnixNano())
	}

	isVideoUpload := strings.Contains(r.URL.Path, "upload-video") ||
		strings.HasPrefix(strings.ToLower(header.Header.Get("Content-Type")), "video/") ||
		isVideoExt(filename)
	if isVideoUpload {
		h.uploadVideoToBunnyStream(w, r, file, header, filename)
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", 500)
		return
	}

	var publicURL string
	if h.bunnyEnabled {
		publicURL, err = h.uploadToBunny(folder, filename, data, header.Header.Get("Content-Type"))
		if err != nil {
			writeHandlerError(w, http.StatusBadGateway, fmt.Errorf("bunny upload failed: %w", err))
			return
		}
	} else {
		publicURL, err = h.uploadToLocal(folder, filename, data)
		if err != nil {
			writeHandlerError(w, http.StatusInternalServerError, fmt.Errorf("local upload failed: %w", err))
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, `{"id":"%s","filename":"%s","url":"%s","path":"%s","folder":"%s","size":%d,"fileMeta":{"url":"%s","filename":"%s","size":%d}}`,
		escapeJSON(filename), escapeJSON(filename), escapeJSON(publicURL), escapeJSON(publicURL), escapeJSON(folder), len(data), escapeJSON(publicURL), escapeJSON(filename), len(data))
}

func (h *StorageHandler) uploadVideoToBunnyStream(w http.ResponseWriter, r *http.Request, file multipart.File, header *multipart.FileHeader, filename string) {
	if h.bunnyStream == nil || strings.TrimSpace(h.bunnyStream.APIKey) == "" || strings.TrimSpace(h.bunnyStream.LibraryID) == "" {
		writeHandlerError(w, http.StatusServiceUnavailable, fmt.Errorf("bunny stream is not configured"))
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = strings.TrimSuffix(filename, filepath.Ext(filename))
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()

	created, err := h.bunnyStream.CreateVideo(ctx, title)
	if err != nil {
		writeHandlerError(w, http.StatusBadGateway, fmt.Errorf("bunny stream create failed: %w", err))
		return
	}

	contentLength := header.Size
	if contentLength > 0 {
		err = h.bunnyStream.UploadResumableStream(ctx, created.GUID, title, file, contentLength)
	} else {
		err = h.bunnyStream.UploadStream(ctx, created.GUID, file, contentLength)
	}
	if err != nil {
		writeHandlerError(w, http.StatusBadGateway, fmt.Errorf("bunny stream upload failed: %w", err))
		return
	}

	meta := h.bunnyStream.BuildMetadata(created.GUID, title)
	hlsURL := meta.HLSURL
	embedURL := meta.DirectPlayURL

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, `{"id":"%s","guid":"%s","videoId":"%s","filename":"%s","title":"%s","url":"%s","path":"%s","hlsUrl":"%s","streamUrl":"%s","embedUrl":"%s","thumbnailUrl":"%s","previewUrl":"%s","status":"uploaded","fileMeta":{"guid":"%s","libraryId":"%s","hlsUrl":"%s","embedUrl":"%s","thumbnailUrl":"%s","previewUrl":"%s","originalFilename":"%s","size":%d}}`,
		escapeJSON(created.GUID), escapeJSON(created.GUID), escapeJSON(created.GUID), escapeJSON(filename), escapeJSON(title),
		escapeJSON(hlsURL), escapeJSON(hlsURL), escapeJSON(hlsURL), escapeJSON(hlsURL), escapeJSON(embedURL),
		escapeJSON(meta.ThumbnailURL), escapeJSON(meta.PreviewURL),
		escapeJSON(created.GUID), escapeJSON(meta.LibraryID), escapeJSON(hlsURL), escapeJSON(embedURL), escapeJSON(meta.ThumbnailURL), escapeJSON(meta.PreviewURL), escapeJSON(filename), contentLength,
	)
}

func isVideoExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov", ".mkv", ".avi", ".webm", ".m4v", ".mpeg", ".mpg":
		return true
	default:
		return false
	}
}

func escapeJSON(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return r.Replace(s)
}


func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" { return "" }
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	// replace spaces and unsafe chars
	var b strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		case r == ' ' || r == '(' || r == ')' || r == '[' || r == ']' || r == ',':
			b.WriteRune('-')
		default:
			b.WriteRune('-')
		}
	}
	clean := strings.Trim(b.String(), "-._")
	for strings.Contains(clean, "--") { clean = strings.ReplaceAll(clean, "--", "-") }
	if clean == "" { clean = "file" }
	if len(clean) > 120 { clean = clean[:120] }
	cleanExt := strings.ToLower(ext)
	if cleanExt == "" { cleanExt = "" }
	return clean + cleanExt
}

// UploadBytes uploads raw bytes to Bunny Edge Storage (or local disk fallback) and returns the public URL.
func (h *StorageHandler) UploadBytes(folder, filename string, data []byte, contentType string) (string, error) {
	folder = strings.Trim(strings.TrimSpace(folder), "/")
	if folder == "" {
		folder = "uploads"
	}
	filename = sanitizeFilename(filepath.Base(filename))
	if h.bunnyEnabled {
		if u, err := h.uploadToBunny(folder, filename, data, contentType); err == nil {
			return u, nil
		}
	}
	return h.uploadToLocal(folder, filename, data)
}

func encodePathSegments(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}
func (h *StorageHandler) uploadToBunny(folder, filename string, data []byte, contentType string) (string, error) {
	path := strings.Trim(fmt.Sprintf("%s/%s", folder, filename), "/")
	uploadURL := fmt.Sprintf("%s/%s/%s", h.bunnyEndpoint, h.bunnyZoneName, encodePathSegments(path))

	req, err := http.NewRequest(http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("AccessKey", h.bunnyAccessKey)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("bunny status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	// Return API proxy URL for reliable delivery (pull zone may have token/auth issues)
	proxyPath := fmt.Sprintf("/api/v1/bunny/%s", encodePathSegments(path))
	env := strings.ToLower(strings.TrimSpace(os.Getenv("GO_ENV")))
	if env == "" { env = strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) }
	if env == "production" || env == "prod" {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("MEDIA_PUBLIC_BASE_URL")), "/")
		if base == "" { base = strings.TrimRight(strings.TrimSpace(os.Getenv("API_PUBLIC_BASE_URL")), "/") }
		if base == "" { base = strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/") }
		if base == "" { base = "https://api.maxxpixels.com" }
		if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") { base = "https://" + base }
		return base + proxyPath, nil
	}
	return proxyPath, nil
}

func (h *StorageHandler) uploadToLocal(folder, filename string, data []byte) (string, error) {
	targetDir := filepath.Join(h.uploadsDir, folder)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", err
	}
	targetPath := filepath.Join(targetDir, filename)
	if err := os.WriteFile(targetPath, data, 0644); err != nil {
		return "", err
	}
	relPath := fmt.Sprintf("/api/v1/uploads/%s/%s", encodePathSegments(folder), encodePathSegments(filename))
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("MEDIA_PUBLIC_BASE_URL")), "/")
	if base == "" { base = strings.TrimRight(strings.TrimSpace(os.Getenv("API_PUBLIC_BASE_URL")), "/") }
	if base == "" { base = strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/") }
	if base == "" { base = strings.TrimRight(strings.TrimSpace(os.Getenv("CDN_DOMAIN")), "/") }
	if base != "" {
		if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") { base = "https://" + base }
		return base + relPath, nil
	}
	env := strings.ToLower(strings.TrimSpace(os.Getenv("GO_ENV")))
	if env == "" { env = strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) }
	if env == "production" || env == "prod" {
		return "https://api.maxxpixels.com" + relPath, nil
	}
	return relPath, nil
}

// ServeBunnyFile proxies files from Bunny Storage through the API (reliable when pull zone is misconfigured).
func (h *StorageHandler) ServeBunnyFile(w http.ResponseWriter, r *http.Request) {
	if h.bunnyZoneName == "" || h.bunnyAccessKey == "" {
		http.Error(w, "bunny storage not configured", 503)
		return
	}
	// path: /api/v1/bunny/{folder}/{file...}
	p := r.URL.Path
	idx := strings.Index(p, "/bunny/")
	if idx < 0 {
		http.Error(w, "not found", 404)
		return
	}
	filePath := strings.Trim(strings.TrimPrefix(p[idx:], "/bunny/"), "/")
	if filePath == "" || strings.Contains(filePath, "..") {
		http.Error(w, "not found", 404)
		return
	}
	if !h.streamFromBunny(w, r, filePath) {
		http.Error(w, "file not found", 404)
	}
}

func (h *StorageHandler) streamFromBunny(w http.ResponseWriter, r *http.Request, relPaths ...string) bool {
	if h.bunnyZoneName == "" || h.bunnyAccessKey == "" {
		return false
	}
	endpoints := []string{h.bunnyEndpoint}
	for _, ep := range []string{"https://sg.storage.bunnycdn.net", "https://storage.bunnycdn.com"} {
		if ep != h.bunnyEndpoint {
			endpoints = append(endpoints, ep)
		}
	}
	for _, ep := range endpoints {
		for _, rel := range relPaths {
			clean := strings.Trim(rel, "/")
			if clean == "" || strings.Contains(clean, "..") {
				continue
			}
			upstream := fmt.Sprintf("%s/%s/%s", ep, h.bunnyZoneName, encodePathSegments(clean))
			req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstream, nil)
			if err != nil {
				continue
			}
			req.Header.Set("AccessKey", h.bunnyAccessKey)
			resp, err := h.httpClient.Do(req)
			if err != nil {
				continue
			}
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				defer resp.Body.Close()
				ct := resp.Header.Get("Content-Type")
				if ct == "" || ct == "application/octet-stream" {
					ct = guessImageMime(clean)
				}
				if ct != "" {
					w.Header().Set("Content-Type", ct)
				}
				if cl := resp.Header.Get("Content-Length"); cl != "" {
					w.Header().Set("Content-Length", cl)
				}
				w.Header().Set("Cache-Control", "public, max-age=86400")
				w.WriteHeader(http.StatusOK)
				_, _ = io.Copy(w, resp.Body)
				return true
			}
			resp.Body.Close()
		}
	}
	return false
}

func guessImageMime(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".ico":
		return "image/x-icon"
	case ".avif":
		return "image/avif"
	default:
		return "application/octet-stream"
	}
}

// ServeMedia serves uploaded files from local disk first, then proxies directly from Bunny Edge Storage.
func (h *StorageHandler) ServeMedia(defaultFolder string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		folder := strings.Trim(strings.TrimSpace(r.PathValue("folder")), "/")
		fileName := strings.TrimSpace(r.PathValue("file_name"))
		if fileName == "" {
			rawPath := strings.Trim(strings.TrimSpace(r.PathValue("path")), "/")
			for {
				trimmed := rawPath
				for _, pfx := range []string{"api/v1/uploads/", "api/uploads/", "uploads/", "api/v1/storage/", "storage/"} {
					if strings.HasPrefix(strings.ToLower(trimmed), pfx) {
						trimmed = strings.TrimLeft(trimmed[len(pfx):], "/")
					}
				}
				if trimmed == rawPath {
					break
				}
				rawPath = trimmed
			}
			if rawPath != "" {
				if idx := strings.LastIndex(rawPath, "/"); idx >= 0 {
					folder = strings.Trim(rawPath[:idx], "/")
					fileName = rawPath[idx+1:]
				} else {
					fileName = rawPath
				}
			}
		}
		if folder == "" {
			folder = strings.Trim(strings.TrimSpace(defaultFolder), "/")
		}
		fileName = filepath.Base(fileName)
		if fileName == "" || fileName == "." || fileName == ".." || strings.Contains(fileName, "..") || strings.Contains(folder, "..") {
			http.Error(w, "file not found", 404)
			return
		}

		// 1. Check local disk paths
		localCandidates := []string{}
		for _, dir := range []string{h.uploadsDir, "/app/uploads", "./uploads"} {
			if dir == "" {
				continue
			}
			if folder != "" {
				localCandidates = append(localCandidates, filepath.Join(dir, folder, fileName))
			}
			localCandidates = append(localCandidates, filepath.Join(dir, fileName))
		}
		for _, p := range localCandidates {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				w.Header().Set("Cache-Control", "public, max-age=86400")
				http.ServeFile(w, r, p)
				return
			}
		}

		// 2. Proxy directly from Bunny Edge Storage (with folder fallback)
		var rels []string
		if folder != "" {
			rels = append(rels, folder+"/"+fileName)
		}
		rels = append(rels, fileName)
		for _, f := range []string{"posters", "banners", "branding", "avatars", "logos", "uploads"} {
			if f != folder {
				rels = append(rels, f+"/"+fileName)
			}
		}
		if h.streamFromBunny(w, r, rels...) {
			return
		}

		// 3. Optional external fallback base (never redirect to self!)
		fallbackBase := strings.TrimRight(strings.TrimSpace(os.Getenv("MEDIA_FALLBACK_BASE_URL")), "/")
		if fallbackBase != "" {
			if !strings.HasPrefix(fallbackBase, "http://") && !strings.HasPrefix(fallbackBase, "https://") {
				fallbackBase = "https://" + fallbackBase
			}
			if u, err := url.Parse(fallbackBase); err == nil && !strings.EqualFold(u.Host, r.Host) {
				target := fmt.Sprintf("%s/api/v1/uploads/%s/%s", fallbackBase, folder, fileName)
				http.Redirect(w, r, target, http.StatusTemporaryRedirect)
				return
			}
		}
		http.Error(w, "file not found", 404)
	}
}
