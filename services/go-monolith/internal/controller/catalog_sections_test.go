package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type sectionWriteRepo struct {
	repositories.CatalogAdminRepository
	table string
	body  map[string]interface{}
}

func (r *sectionWriteRepo) CreateTableRow(_ context.Context, table string, body map[string]interface{}) (map[string]interface{}, error) {
	r.table, r.body = table, body
	return body, nil
}

func (r *sectionWriteRepo) UpdateTableRow(_ context.Context, table string, _ int64, body map[string]interface{}) error {
	r.table, r.body = table, body
	return nil
}

func TestAdminSectionTypeWrites(t *testing.T) {
	const path = "/api/v1/admin/cms/sections"
	for _, tc := range []struct {
		name, method, path, payload, wantType string
		status                                int
	}{
		{"admin-refine create", http.MethodPost, path, `{"title":"Hero Spotlight","sectionType":"HERO_BANNER","layout":"BANNER","active":true}`, "HERO_BANNER", http.StatusCreated},
		{"legacy create", http.MethodPost, path, `{"title":"Top 10","type":"TOP_10"}`, "TOP_10", http.StatusCreated},
		{"create without type", http.MethodPost, path, `{"title":"Featured Rail"}`, "CURATED", http.StatusCreated},
		{"edit with legacy column in payload", http.MethodPut, path + "/7", `{"sectionType":"GENRE_TRAY","type":"CONTENT_ROW"}`, "GENRE_TRAY", http.StatusOK},
		{"edit using snake case", http.MethodPut, path + "/7", `{"section_type":"TRENDING_RAIL"}`, "TRENDING_RAIL", http.StatusOK},
		{"toggle without type", http.MethodPut, path + "/7", `{"active":false}`, "", http.StatusOK},
		{"edit with null type", http.MethodPatch, path + "/7", `{"sectionType":null}`, "", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &sectionWriteRepo{}
			controller := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
			res := httptest.NewRecorder()
			controller.AdminSections(res, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.payload)))
			if res.Code != tc.status || repo.table != "sections" {
				t.Fatalf("got status %d, table %q, response %s", res.Code, repo.table, res.Body)
			}
			for _, key := range []string{"section_type", "type"} {
				value, present := repo.body[key]
				if tc.wantType == "" {
					if present {
						t.Errorf("%s should be omitted, got %v", key, value)
					}
				} else if value != tc.wantType {
					t.Errorf("%s = %v, want %q", key, value, tc.wantType)
				}
			}
		})
	}
}
