package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type liveChannelWriteRepo struct {
	repositories.CatalogAdminRepository
	usedSlugs map[string]bool
	writes    []string
	update    map[string]interface{}
}

func (r *liveChannelWriteRepo) CreateTableRow(_ context.Context, _ string, body map[string]interface{}) (map[string]interface{}, error) {
	slug, _ := body["slug"].(string)
	r.writes = append(r.writes, slug)
	if r.usedSlugs[slug] {
		return nil, &pgconn.PgError{Code: "23505"}
	}
	r.usedSlugs[slug] = true
	return body, nil
}

func (r *liveChannelWriteRepo) UpdateTableRow(_ context.Context, _ string, _ int64, body map[string]interface{}) error {
	r.update = body
	return nil
}

func TestAdminLiveChannelSlug(t *testing.T) {
	const path = "/api/v1/admin/live/channels"
	for _, tc := range []struct {
		name, payload, slug string
		collision           bool
		status              int
		writes              int
	}{
		{"admin form", `{"name":" News & Weather HD ","streamUrl":"https://example.test/live.m3u8"}`, "news-weather-hd", false, http.StatusCreated, 1},
		{"null slug", `{"name":"News & Weather HD","slug":null}`, "news-weather-hd", false, http.StatusCreated, 1},
		{"localized name", `{"name":"ಕನ್ನಡ ಸುದ್ದಿ","slug":"  "}`, "channel", false, http.StatusCreated, 1},
		{"explicit slug", `{"name":"News & Weather HD","slug":" news-live "}`, "news-live", false, http.StatusCreated, 1},
		{"generated collision", `{"name":"News & Weather HD"}`, "news-weather-hd", true, http.StatusCreated, 2},
		{"explicit collision", `{"name":"News & Weather HD","slug":"news-weather-hd"}`, "news-weather-hd", true, http.StatusConflict, 1},
		{"missing name", `{"slug":"news-live"}`, "", false, http.StatusBadRequest, 0},
		{"invalid slug", `{"name":"News","slug":42}`, "", false, http.StatusBadRequest, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &liveChannelWriteRepo{usedSlugs: map[string]bool{tc.slug: tc.collision}}
			controller := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
			res := httptest.NewRecorder()
			controller.AdminLiveChannels(res, httptest.NewRequest(http.MethodPost, path, strings.NewReader(tc.payload)))
			if res.Code != tc.status || len(repo.writes) != tc.writes {
				t.Fatalf("status %d, attempted slugs %v, response %s", res.Code, repo.writes, res.Body)
			}
			if tc.writes > 0 && repo.writes[0] != tc.slug {
				t.Fatalf("slug = %q, want %q", repo.writes[0], tc.slug)
			}
			if tc.writes == 2 && !strings.HasPrefix(repo.writes[1], tc.slug+"-") {
				t.Fatalf("retry slug %q must have a unique suffix", repo.writes[1])
			}
		})
	}

	for _, payload := range []string{`{"isLive":false}`, `{"name":"New title","slug":null}`, `{"slug":"  "}`} {
		repo := &liveChannelWriteRepo{}
		controller := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
		res := httptest.NewRecorder()
		controller.AdminLiveChannels(res, httptest.NewRequest(http.MethodPatch, path+"/7", strings.NewReader(payload)))
		if _, changed := repo.update["slug"]; res.Code != http.StatusOK || changed {
			t.Fatalf("edit %s must preserve its slug, got status %d and payload %v", payload, res.Code, repo.update)
		}
	}
}
