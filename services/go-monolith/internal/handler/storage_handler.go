package handler

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	mediastreamer "github.com/maxxpixels/go-monolith/internal/media-streamer"
	"github.com/maxxpixels/go-monolith/pkg/config"
)

const bunnyUploadTimeout = 25 * time.Second
const maxStorageFileBytes = 32 << 20

// StorageHandler handles file uploads to Bunny Storage (images) and Bunny Stream (videos).
type StorageHandler struct {
	uploadsDir      string
	producerDocsDir string
	bunnyZoneName   string
	bunnyAccessKey  string
	bunnyPullZone   string
	bunnyEndpoint   string
	bunnyEnabled    bool
	bunnyStream     *mediastreamer.BunnyStreamClient
	httpClient      *http.Client
}

func resolveBunnyStorageEndpoint() string {
	ep := strings.TrimRight(strings.TrimSpace(os.Getenv("BUNNY_STORAGE_ENDPOINT")), "/")
	if ep == "" {
		region := strings.ToLower(strings.TrimSpace(os.Getenv("BUNNY_STORAGE_REGION")))
		switch region {
		case "", "sg":
			ep = "https://sg.storage.bunnycdn.com"
		case "de", "falkenstein":
			ep = "https://storage.bunnycdn.com"
		default:
			ep = fmt.Sprintf("https://%s.storage.bunnycdn.com", region)
		}
	}
	if !strings.HasPrefix(ep, "http://") && !strings.HasPrefix(ep, "https://") {
		ep = "https://" + ep
	}
	if endpoint, err := url.Parse(ep); err == nil {
		host := strings.ToLower(endpoint.Hostname())
		if host == "storage.bunnycdn.net" || strings.HasSuffix(host, ".storage.bunnycdn.net") {
			port := endpoint.Port()
			endpoint.Host = strings.TrimSuffix(host, ".net") + ".com"
			if port != "" {
				endpoint.Host += ":" + port
			}
			return endpoint.String()
		}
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
	producerDocsDir := strings.TrimSpace(os.Getenv("PRODUCER_DOCUMENTS_DIR"))
	if producerDocsDir == "" {
		producerDocsDir = "./data/producer-documents"
	}

	zoneName := strings.TrimSpace(cfg.BunnyStorageZoneName)
	if zoneName == "" {
		zoneName = strings.TrimSpace(os.Getenv("BUNNY_STORAGE_ZONE"))
	}
	h := &StorageHandler{
		uploadsDir:      uploadsDir,
		producerDocsDir: producerDocsDir,
		bunnyZoneName:   zoneName,
		bunnyAccessKey:  strings.TrimSpace(cfg.BunnyStorageZonePass),
		bunnyPullZone:   strings.Trim(strings.TrimSpace(cfg.BunnyPullZoneDomain), "/"),
		bunnyEndpoint:   resolveBunnyStorageEndpoint(),
		bunnyStream:     bunnyStream,
		httpClient:      &http.Client{Timeout: 120 * time.Second},
	}
	h.bunnyEnabled = h.bunnyZoneName != "" && h.bunnyAccessKey != ""
	return h
}

// Upload handles storage uploads. Videos go to Bunny Stream; images/files go to Bunny Storage.
func (h *StorageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	h.upload(w, r, false)
}

func (h *StorageHandler) DirectVideoUploadToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeHandlerError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	title := strings.TrimSpace(r.URL.Query().Get("title"))
	if title == "" || len(title) > 512 {
		writeHandlerError(w, http.StatusBadRequest, errors.New("Enter a video title of up to 512 bytes."))
		return
	}
	if h.bunnyStream == nil || h.bunnyStream.APIKey == "" || h.bunnyStream.LibraryID == "" {
		writeHandlerError(w, http.StatusServiceUnavailable, errors.New("bunny stream is not configured"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	video, err := h.bunnyStream.CreateVideo(ctx, title)
	if err != nil {
		writeHandlerError(w, http.StatusBadGateway, fmt.Errorf("create direct video upload: %w", err))
		return
	}
	expire := time.Now().Add(2 * time.Hour).Unix()
	metadata := h.bunnyStream.BuildMetadata(video.GUID, title)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"videoId": video.GUID, "libraryId": metadata.LibraryID, "hlsUrl": metadata.HLSURL,
		"authorizationExpire": expire, "authorizationSignature": h.bunnyStream.UploadSignature(video.GUID, expire),
	})
}

func (h *StorageHandler) UploadProducerDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost && r.Header.Get("Content-Type") == "application/octet-stream" {
		h.uploadProducerDocumentStream(w, r)
		return
	}
	h.upload(w, r, true)
}

func (h *StorageHandler) uploadProducerDocumentStream(w http.ResponseWriter, r *http.Request) {
	folder := strings.Trim(strings.TrimSpace(r.URL.Query().Get("folder")), "/")
	if !validUploadFolder(folder) || !isProducerDocumentPath(folder) {
		writeHandlerError(w, http.StatusBadRequest, errors.New("invalid document folder"))
		return
	}
	if r.ContentLength > maxStorageFileBytes {
		writeHandlerError(w, http.StatusRequestEntityTooLarge, errors.New("Document exceeds 32 MB."))
		return
	}
	body := bufio.NewReader(http.MaxBytesReader(w, r.Body, maxStorageFileBytes))
	sample, err := body.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		writeHandlerError(w, http.StatusBadRequest, errors.New("Could not read the document."))
		return
	}
	contentType, name := safeUploadType("document", sample)
	if contentType != "application/pdf" && !strings.HasPrefix(contentType, "image/") {
		writeHandlerError(w, http.StatusUnsupportedMediaType, errors.New("Choose a PDF or a supported image."))
		return
	}
	fileURL, size, err := h.saveProducerDocument(r.Context(), folder, rand.Text()+filepath.Ext(name), body)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeHandlerError(w, http.StatusRequestEntityTooLarge, errors.New("Document exceeds 32 MB."))
	case r.Context().Err() != nil:
		return
	case err != nil:
		writeHandlerError(w, http.StatusInternalServerError, fmt.Errorf("producer document upload failed: %w", err))
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"url": fileURL, "size": size})
	}
}

func (h *StorageHandler) upload(w http.ResponseWriter, r *http.Request, private bool) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 500<<20)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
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
	if !validUploadFolder(folder) || isProducerDocumentPath(folder) != private {
		http.Error(w, "invalid upload folder", http.StatusBadRequest)
		return
	}
	filename := sanitizeFilename(filepath.Base(header.Filename))
	if filename == "" || filename == "." || filename == ".." {
		filename = fmt.Sprintf("upload-%d", time.Now().UnixNano())
	}

	isVideoUpload := strings.Contains(r.URL.Path, "upload-video") ||
		isVideoExt(filename)
	if isVideoUpload {
		if private {
			http.Error(w, "unsupported document type", http.StatusUnsupportedMediaType)
			return
		}
		h.uploadVideoToBunnyStream(w, r, file, header, filename)
		return
	}

	if header.Size > maxStorageFileBytes {
		http.Error(w, "file is too large", http.StatusRequestEntityTooLarge)
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxStorageFileBytes+1))
	if err != nil {
		http.Error(w, "failed to read file", 500)
		return
	}

	if len(data) > maxStorageFileBytes {
		http.Error(w, "file is too large", http.StatusRequestEntityTooLarge)
		return
	}
	contentType, safeName := safeUploadType(filename, data)
	if contentType == "" {
		http.Error(w, "unsupported file type", http.StatusUnsupportedMediaType)
		return
	}
	filename = safeName
	var fileURL string
	if private {
		if contentType != "application/pdf" && !strings.HasPrefix(contentType, "image/") {
			http.Error(w, "unsupported document type", http.StatusUnsupportedMediaType)
			return
		}
		filename = rand.Text() + filepath.Ext(filename)
		fileURL, _, err = h.saveProducerDocument(r.Context(), folder, filename, bytes.NewReader(data))
		if err != nil {
			writeHandlerError(w, http.StatusInternalServerError, fmt.Errorf("producer document upload failed: %w", err))
			return
		}
	} else if h.bunnyEnabled {
		started := time.Now()
		fileURL, err = h.uploadToBunny(r.Context(), folder, filename, data, contentType)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			status := http.StatusBadGateway
			if errors.Is(err, context.DeadlineExceeded) {
				status = http.StatusGatewayTimeout
			}
			writeHandlerError(w, status, fmt.Errorf("bunny upload to %q failed after %s: %w", folder, time.Since(started).Round(time.Millisecond), err))
			return
		}
	} else {
		fileURL, err = h.uploadToLocal(folder, filename, data)
		if err != nil {
			writeHandlerError(w, http.StatusInternalServerError, fmt.Errorf("local upload failed: %w", err))
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, `{"id":"%s","filename":"%s","url":"%s","path":"%s","folder":"%s","size":%d,"fileMeta":{"url":"%s","filename":"%s","size":%d}}`,
		escapeJSON(filename), escapeJSON(filename), escapeJSON(fileURL), escapeJSON(fileURL), escapeJSON(folder), len(data), escapeJSON(fileURL), escapeJSON(filename), len(data))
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
	if name == "" {
		return ""
	}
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
	for strings.Contains(clean, "--") {
		clean = strings.ReplaceAll(clean, "--", "-")
	}
	if clean == "" {
		clean = "file"
	}
	if len(clean) > 120 {
		clean = clean[:120]
	}
	cleanExt := strings.ToLower(ext)
	if cleanExt == "" {
		cleanExt = ""
	}
	return clean + cleanExt
}

var uploadFolderPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+(/[a-zA-Z0-9_-]+)*$`)

func validUploadFolder(folder string) bool {
	return len(folder) <= 160 && uploadFolderPattern.MatchString(folder) && !isPrivateBackupPath(folder)
}

func safeUploadType(filename string, data []byte) (string, string) {
	contentType := http.DetectContentType(data)
	ext := strings.ToLower(filepath.Ext(filename))
	var safeExt string
	switch contentType {
	case "image/jpeg":
		safeExt = ".jpg"
	case "image/png":
		safeExt = ".png"
	case "image/webp":
		safeExt = ".webp"
	case "image/gif":
		safeExt = ".gif"
	case "image/x-icon":
		safeExt = ".ico"
	case "application/pdf":
		safeExt = ".pdf"
	case "audio/mpeg":
		safeExt = ".mp3"
	case "audio/wave":
		safeExt = ".wav"
	case "application/ogg":
		safeExt = ".ogg"
	case "text/plain; charset=utf-8":
		switch ext {
		case ".vtt", ".srt", ".m3u8":
			return "text/plain; charset=utf-8", filename
		}
	}
	if safeExt == "" {
		return "", ""
	}
	return contentType, strings.TrimSuffix(filename, filepath.Ext(filename)) + safeExt
}

// UploadBytes uploads raw bytes to Bunny Edge Storage (or local disk fallback) and returns the public URL.
func (h *StorageHandler) UploadBytes(folder, filename string, data []byte, _ string) (string, error) {
	folder = strings.Trim(strings.TrimSpace(folder), "/")
	if folder == "" {
		folder = "uploads"
	}
	if !validUploadFolder(folder) || isProducerDocumentPath(folder) || len(data) > 20<<20 {
		return "", fmt.Errorf("invalid image upload")
	}
	contentType, filename := safeUploadType(sanitizeFilename(filepath.Base(filename)), data)
	if !strings.HasPrefix(contentType, "image/") {
		return "", fmt.Errorf("unsupported image type")
	}
	if h.bunnyEnabled {
		if u, err := h.uploadToBunny(context.Background(), folder, filename, data, contentType); err == nil {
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
func (h *StorageHandler) uploadToBunny(ctx context.Context, folder, filename string, data []byte, contentType string) (string, error) {
	path := strings.Trim(fmt.Sprintf("%s/%s", folder, filename), "/")
	uploadURL := fmt.Sprintf("%s/%s/%s", h.bunnyEndpoint, h.bunnyZoneName, encodePathSegments(path))

	ctx, cancel := context.WithTimeout(ctx, bunnyUploadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(data))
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
		return "", fmt.Errorf("bunny status %d", resp.StatusCode)
	}

	// Return API proxy URL for reliable delivery (pull zone may have token/auth issues)
	proxyPath := fmt.Sprintf("/api/v1/bunny/%s", encodePathSegments(path))
	env := strings.ToLower(strings.TrimSpace(os.Getenv("GO_ENV")))
	if env == "" {
		env = strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	}
	if env == "production" || env == "prod" {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("MEDIA_PUBLIC_BASE_URL")), "/")
		if base == "" {
			base = strings.TrimRight(strings.TrimSpace(os.Getenv("API_PUBLIC_BASE_URL")), "/")
		}
		if base == "" {
			base = strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/")
		}
		if base == "" {
			base = "https://api.maxxpixels.com"
		}
		if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
			base = "https://" + base
		}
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
	if base == "" {
		base = strings.TrimRight(strings.TrimSpace(os.Getenv("API_PUBLIC_BASE_URL")), "/")
	}
	if base == "" {
		base = strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/")
	}
	if base == "" {
		base = strings.TrimRight(strings.TrimSpace(os.Getenv("CDN_DOMAIN")), "/")
	}
	if base != "" {
		if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
			base = "https://" + base
		}
		return base + relPath, nil
	}
	env := strings.ToLower(strings.TrimSpace(os.Getenv("GO_ENV")))
	if env == "" {
		env = strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	}
	if env == "production" || env == "prod" {
		return "https://api.maxxpixels.com" + relPath, nil
	}
	return relPath, nil
}

func isPrivateBackupPath(filePath string) bool {
	parts := strings.Split(strings.Trim(filePath, "/"), "/")
	for _, part := range parts {
		part = strings.ToLower(part)
		if part == "backups" || part == "db-backups" || strings.HasSuffix(part, ".sql") || strings.HasSuffix(part, ".sql.gz") {
			return true
		}
	}
	return false
}

func isProducerDocumentPath(filePath string) bool {
	for _, part := range strings.Split(strings.ToLower(filePath), "/") {
		if part == "producer-kyc" || part == "producer-agreements" {
			return true
		}
	}
	return false
}

func (h *StorageHandler) saveProducerDocument(ctx context.Context, folder, filename string, data io.Reader) (string, int64, error) {
	dir := filepath.Join(h.producerDocsDir, folder)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", 0, err
	}
	file, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return "", 0, err
	}
	defer os.Remove(file.Name())
	size, copyErr := io.Copy(file, data)
	closeErr := file.Close()
	if err := errors.Join(copyErr, closeErr, ctx.Err()); err != nil {
		return "", 0, err
	}
	if err := os.Rename(file.Name(), filepath.Join(dir, filename)); err != nil {
		return "", 0, err
	}
	return "/api/v1/admin/producers/documents/" + encodePathSegments(folder+"/"+filename), size, nil
}

// ServeProducerDocument retrieves private documents and legacy documents through the admin route.
func (h *StorageHandler) ServeProducerDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	filePath := r.PathValue("path")
	folder, filename := filepath.Split(filePath)
	folder = strings.TrimSuffix(folder, "/")
	if !validUploadFolder(folder) || !isProducerDocumentPath(folder) || filename == "" ||
		strings.Contains(filename, "..") || isPrivateBackupPath(filePath) || sanitizeFilename(filename) != filename {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	for _, dir := range []string{h.producerDocsDir, h.uploadsDir, "/app/uploads", "./uploads"} {
		if dir == "" {
			continue
		}
		local := filepath.Join(dir, folder, filename)
		if st, err := os.Stat(local); err == nil && st.Mode().IsRegular() {
			http.ServeFile(w, r, local)
			return
		}
	}
	if !h.streamFromBunny(w, r, true, filePath) {
		http.NotFound(w, r)
	}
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
	if filePath == "" || strings.Contains(filePath, "..") || isPrivateBackupPath(filePath) || isProducerDocumentPath(filePath) {
		http.Error(w, "not found", 404)
		return
	}
	if !h.streamFromBunny(w, r, false, filePath) {
		http.Error(w, "file not found", 404)
	}
}

func (h *StorageHandler) streamFromBunny(w http.ResponseWriter, r *http.Request, private bool, relPaths ...string) bool {
	if h.bunnyZoneName == "" || h.bunnyAccessKey == "" {
		return false
	}
	endpoints := []string{h.bunnyEndpoint}
	for _, ep := range []string{"https://sg.storage.bunnycdn.com", "https://storage.bunnycdn.com"} {
		if ep != h.bunnyEndpoint {
			endpoints = append(endpoints, ep)
		}
	}
	for _, ep := range endpoints {
		for _, rel := range relPaths {
			clean := strings.Trim(rel, "/")
			if clean == "" || strings.Contains(clean, "..") || isPrivateBackupPath(clean) || isProducerDocumentPath(clean) != private {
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
				if !private {
					w.Header().Set("Cache-Control", "public, max-age=86400")
				}
				w.Header().Set("Content-Security-Policy", "sandbox")
				w.Header().Set("X-Content-Type-Options", "nosniff")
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
		if fileName == "" || fileName == "." || fileName == ".." || strings.Contains(fileName, "..") || strings.Contains(folder, "..") || isPrivateBackupPath(folder+"/"+fileName) || isProducerDocumentPath(folder) {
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
				w.Header().Set("Content-Security-Policy", "sandbox")
				w.Header().Set("X-Content-Type-Options", "nosniff")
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
		if h.streamFromBunny(w, r, false, rels...) {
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
