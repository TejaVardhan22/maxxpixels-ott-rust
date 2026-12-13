package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mediastreamer "github.com/maxxpixels/go-monolith/internal/media-streamer"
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

func TestDirectVideoUploadToken(t *testing.T) {
	const apiKey = "test-bunny-key"
	h := &StorageHandler{bunnyStream: &mediastreamer.BunnyStreamClient{
		LibraryID:   "123",
		APIKey:      apiKey,
		CDNHostname: "stream.example.test",
		HTTPClient: &http.Client{Transport: storageTestTransport(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPost || req.URL.Host != "video.bunnycdn.com" || req.URL.Path != "/library/123/videos" ||
				req.Header.Get("AccessKey") != apiKey {
				t.Fatalf("unexpected Bunny create video request: %s %s", req.Method, req.URL)
			}
			if _, ok := req.Context().Deadline(); !ok {
				t.Fatal("video creation request is missing a deadline")
			}
			return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(`{"guid":"fixture-guid"}`))}, nil
		})},
	}}
	rec := httptest.NewRecorder()
	h.DirectVideoUploadToken(rec, httptest.NewRequest(http.MethodPost, "/api/v1/storage/direct-upload-token?title=Intro", nil))
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "private, no-store" ||
		strings.Contains(rec.Body.String(), apiKey) {
		t.Fatalf("unexpected direct upload token response: %d %s", rec.Code, rec.Body)
	}
	var ticket struct {
		VideoID, LibraryID, HLSURL, AuthorizationSignature string
		AuthorizationExpire                                int64
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	sig := sha256.Sum256([]byte(fmt.Sprintf("123%s%dfixture-guid", apiKey, ticket.AuthorizationExpire)))
	if ticket.VideoID != "fixture-guid" || ticket.LibraryID != "123" ||
		ticket.HLSURL != "https://stream.example.test/fixture-guid/playlist.m3u8" ||
		ticket.AuthorizationExpire <= time.Now().Unix() ||
		ticket.AuthorizationSignature != hex.EncodeToString(sig[:]) {
		t.Fatal("direct upload credentials were not scoped to the expected video")
	}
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
