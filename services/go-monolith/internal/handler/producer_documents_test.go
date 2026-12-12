package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProducerDocumentStream(t *testing.T) {
	h := &StorageHandler{producerDocsDir: t.TempDir()}
	const document = "%PDF-1.7\nSample producer document\n"
	const folder = "producer-kyc/pan"
	const base = "/api/v1/admin/producers/documents"
	upload := func(path string, body io.Reader) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, base+"?folder="+path, body)
		req.Header.Set("Content-Type", "application/octet-stream")
		rec := httptest.NewRecorder()
		h.UploadProducerDocument(rec, req)
		return rec
	}

	rec := upload(folder, strings.NewReader(document))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201 (%s)", rec.Code, rec.Body)
	}
	var result struct {
		URL  string
		Size int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Size != len(document) || !strings.HasPrefix(result.URL, base+"/"+folder+"/") || !strings.HasSuffix(result.URL, ".pdf") {
		t.Fatalf("unexpected upload result: %+v", result)
	}

	filename := filepath.Base(result.URL)
	storedPath := filepath.Join(h.producerDocsDir, folder, filename)
	data, err := os.ReadFile(storedPath)
	if err != nil || string(data) != document {
		t.Fatalf("saved file mismatch: %v", err)
	}
	info, err := os.Stat(storedPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("saved file mode = %o, want 600", info.Mode().Perm())
	}
	if got := upload("posters", strings.NewReader(document)).Code; got != http.StatusBadRequest {
		t.Fatalf("public folder status = %d, want 400", got)
	}
	if got := upload(folder, strings.NewReader("<html>invalid</html>")).Code; got != http.StatusUnsupportedMediaType {
		t.Fatalf("unsupported file status = %d, want 415", got)
	}
	// A chunked upload can go over the size limit after the server starts writing.
	oversized := io.MultiReader(strings.NewReader(document), io.LimitReader(repeatingDocumentBytes{}, maxStorageFileBytes))
	if got := upload(folder, oversized).Code; got != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized upload status = %d, want 413", got)
	}
	entries, err := os.ReadDir(filepath.Dir(storedPath))
	if err != nil || len(entries) != 1 {
		t.Fatalf("failed upload left a partial file: %v (%v)", entries, err)
	}
}

type repeatingDocumentBytes struct{}

func (repeatingDocumentBytes) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestProducerDocumentsUsePrivateStorageAndRoutes(t *testing.T) {
	h := &StorageHandler{producerDocsDir: t.TempDir(), uploadsDir: t.TempDir()}
	document := []byte("%PDF-1.7\nSample producer document\n")
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file, err := form.CreateFormFile("file", "producer.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(document); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/producers/documents?folder=producer-kyc/pan", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	upload := httptest.NewRecorder()
	h.UploadProducerDocument(upload, req)
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201 (%s)", upload.Code, upload.Body)
	}
	var result struct{ URL string }
	if err := json.Unmarshal(upload.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	const prefix = "/api/v1/admin/producers/documents/"
	if !strings.HasPrefix(result.URL, prefix+"producer-kyc/pan/") {
		t.Fatalf("unexpected document URL %q", result.URL)
	}

	const legacyFile = "producer-kyc/pan/legacy.pdf"
	legacyPath := filepath.Join(h.uploadsDir, legacyFile)
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, document, 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+"{path...}", h.ServeProducerDocument)
	mux.HandleFunc("/api/v1/uploads/{path...}", h.ServeMedia(""))
	for _, url := range []string{result.URL, prefix + legacyFile} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, url, nil))
		if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), document) || response.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("unexpected private response for %s: %d %v", url, response.Code, response.Header())
		}
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/uploads/"+legacyFile, nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("public document status = %d, want 404", response.Code)
	}
}
