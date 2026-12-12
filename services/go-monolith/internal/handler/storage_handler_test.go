package handler

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestResolveBunnyStorageEndpoint(t *testing.T) {
	for _, tc := range []struct{ region, override, want string }{
		{"", "", "https://sg.storage.bunnycdn.com"},
		{"de", "", "https://storage.bunnycdn.com"},
		{"uk", "", "https://uk.storage.bunnycdn.com"},
		{"", "sg.storage.bunnycdn.net", "https://sg.storage.bunnycdn.com"},
		{"", "https://storage.bunnycdn.net:8443/path/", "https://storage.bunnycdn.com:8443/path"},
		{"", "https://media.example.org/path/", "https://media.example.org/path"},
	} {
		t.Setenv("BUNNY_STORAGE_REGION", tc.region)
		t.Setenv("BUNNY_STORAGE_ENDPOINT", tc.override)
		if got := resolveBunnyStorageEndpoint(); got != tc.want {
			t.Errorf("endpoint for region %q and override %q = %q, want %q", tc.region, tc.override, got, tc.want)
		}
	}
}

type storageTestTransport func(*http.Request) (*http.Response, error)

func (f storageTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestStorageImageUpload(t *testing.T) {
	t.Setenv("GO_ENV", "test")
	data := []byte("\x89PNG\r\n\x1a\nfixture")
	for _, tc := range []struct {
		folder     string
		storageErr error
		wantStatus int
		wantBody   string
	}{
		{"banners", nil, http.StatusCreated, "/api/v1/bunny/banners/test.png"},
		{"posters", context.DeadlineExceeded, http.StatusGatewayTimeout, "referenceId"},
	} {
		t.Run(tc.folder, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			file, err := form.CreateFormFile("file", "test.png")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.Write(data); err != nil {
				t.Fatal(err)
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			h := &StorageHandler{
				bunnyEnabled:   true,
				bunnyEndpoint:  "https://sg.storage.bunnycdn.com",
				bunnyZoneName:  "test-zone",
				bunnyAccessKey: "test-key",
				httpClient: &http.Client{Transport: storageTestTransport(func(req *http.Request) (*http.Response, error) {
					defer req.Body.Close()
					deadline, ok := req.Context().Deadline()
					if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > bunnyUploadTimeout {
						t.Error("storage request is missing its upload deadline")
					}
					if req.Method != http.MethodPut || req.URL.Path != "/test-zone/"+tc.folder+"/test.png" {
						t.Errorf("unexpected storage request %s %s", req.Method, req.URL.Path)
					}
					payload, err := io.ReadAll(req.Body)
					if err != nil || !bytes.Equal(payload, data) {
						t.Errorf("unexpected storage request body, read error %v", err)
					}
					if tc.storageErr != nil {
						return nil, tc.storageErr
					}
					return &http.Response{StatusCode: http.StatusCreated, Body: http.NoBody, Header: make(http.Header)}, nil
				})},
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/storage/upload?folder="+tc.folder, &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			rec := httptest.NewRecorder()
			h.Upload(rec, req)
			if rec.Code != tc.wantStatus || !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("unexpected upload response %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}
