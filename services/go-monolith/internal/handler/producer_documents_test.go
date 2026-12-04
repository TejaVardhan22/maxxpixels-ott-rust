package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
