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
	"gorm.io/gorm"
)

type sectionWriteRepo struct {
	repositories.CatalogAdminRepository
	table string
	body  map[string]interface{}
	id    int64
	err   error
}

func (r *sectionWriteRepo) CreateTableRow(_ context.Context, table string, body map[string]interface{}) (map[string]interface{}, error) {
	r.table, r.body = table, body
	return body, nil
}

func (r *sectionWriteRepo) UpdateTableRow(_ context.Context, table string, id int64, body map[string]interface{}) error {
	r.table, r.body, r.id = table, body, id
	return r.err
}

func (r *sectionWriteRepo) DeleteTableRow(_ context.Context, table string, id int64) error {
	r.table, r.id = table, id
	return r.err
}

func TestAdminSectionVisibility(t *testing.T) {
	for _, tc := range []struct {
		payload string
		active  bool
	}{
		{`{"active":false,"isActive":true,"is_active":true}`, false},
		{`{"isActive":false,"is_active":true}`, false},
		{`{"active":true,"isActive":false,"is_active":false}`, true},
		{`{"is_active":false}`, false},
	} {
		for i := 0; i < 20; i++ {
			repo := &sectionWriteRepo{}
			c := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
			res := httptest.NewRecorder()
			c.AdminSections(res, httptest.NewRequest(http.MethodPut, "/api/v1/admin/cms/sections/7", strings.NewReader(tc.payload)))
			if res.Code != http.StatusOK || repo.id != 7 || repo.body["is_active"] != tc.active {
				t.Fatalf("payload %s: got %d, ID %d, body %v", tc.payload, res.Code, repo.id, repo.body)
			}
		}
	}
}

func TestAdminSectionDeleteStatus(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{nil, http.StatusOK},
		{gorm.ErrRecordNotFound, http.StatusNotFound},
		{&pgconn.PgError{Code: "23503"}, http.StatusConflict},
	} {
		repo := &sectionWriteRepo{err: tc.err}
		c := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
		res := httptest.NewRecorder()
		c.AdminSections(res, httptest.NewRequest(http.MethodDelete, "/api/v1/admin/cms/sections/7", nil))
		if res.Code != tc.status || repo.id != 7 || repo.table != "sections" {
			t.Fatalf("got %d, ID %d, table %s, response %s", res.Code, repo.id, repo.table, res.Body)
		}
	}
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

func TestAdminSectionPortalScopeWrites(t *testing.T) {
	for _, tc := range []struct {
		scope, prefix string
		status        int
	}{
		{"KANNADA", "cms-kannada-", 201},
		{"ALL_INDIAN", "cms-all-indian-", 201},
		{"SHARED", "cms-shared-", 201},
		{"UNKNOWN", "", 400},
	} {
		repo := &sectionWriteRepo{}
		c := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
		w := httptest.NewRecorder()
		c.AdminSections(w, httptest.NewRequest("POST", "/api/v1/admin/cms/sections", strings.NewReader(`{"title":"Trending","portalScope":"`+tc.scope+`"}`)))
		if w.Code != tc.status {
			t.Fatalf("%s: %d %s", tc.scope, w.Code, w.Body)
		}
		if tc.status == 201 && !strings.HasPrefix(repo.body["slug"].(string), tc.prefix) {
			t.Fatalf("wrong slug: %v", repo.body)
		}
	}
}

func (r *sectionWriteRepo) ListPublicSectionsWithItems(_ context.Context) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"id": 1, "title": "Kannada picks", "portalScope": "KANNADA"},
		{"id": 2, "title": "Indian picks", "portalScope": "ALL_INDIAN"},
		{"id": 3, "title": "Shared picks", "portalScope": "SHARED"},
	}, nil
}

func TestPublicSectionsPortalFiltering(t *testing.T) {
	for _, tc := range []struct{ language, want, excluded string }{
		{"kannada", "Kannada picks", "Indian picks"},
		{"all-indian", "Indian picks", "Kannada picks"},
	} {
		c := NewCatalogController(service.NewCatalogDomainService(&sectionWriteRepo{}, nil, nil))
		w := httptest.NewRecorder()
		c.PublicSections(w, httptest.NewRequest("GET", "/api/v1/cms/sections?compact=1&language="+tc.language, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) || strings.Contains(w.Body.String(), tc.excluded) || !strings.Contains(w.Body.String(), "Shared picks") {
			t.Fatalf("%s: %d %s", tc.language, w.Code, w.Body)
		}
	}
}

func TestPublicSectionsUnifiedOTT(t *testing.T) {
	c := NewCatalogController(service.NewCatalogDomainService(&sectionWriteRepo{}, nil, nil))
	w := httptest.NewRecorder()
	c.PublicSections(w, httptest.NewRequest("GET", "/api/v1/cms/sections?compact=1", nil))
	body := w.Body.String()
	kn, indian, shared := strings.Index(body, "Kannada picks"), strings.Index(body, "Indian picks"), strings.Index(body, "Shared picks")
	if w.Code != 200 || kn < 0 || indian <= kn || shared <= indian {
		t.Fatalf("unified OTT must include both language scopes in CMS order: %d %s", w.Code, body)
	}
}

func (r *sectionWriteRepo) ListPublicSectionItems(_ context.Context, sectionID int64, language string) ([]map[string]interface{}, error) {
	r.id = sectionID
	r.body = map[string]interface{}{"language": language}
	return []map[string]interface{}{
		{"id": 41, "title": "First selected title"},
		{"id": 17, "title": "Second selected title"},
	}, r.err
}

func TestPublicSectionsSeeAllRail(t *testing.T) {
	repo := &sectionWriteRepo{}
	c := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
	w := httptest.NewRecorder()
	c.PublicSections(w, httptest.NewRequest("GET", "/api/v1/cms/sections?section_id=123&compact=1", nil))
	body := w.Body.String()
	first, second := strings.Index(body, "First selected title"), strings.Index(body, "Second selected title")
	if w.Code != http.StatusOK || repo.id != 123 || repo.body["language"] != "" || first < 0 || second <= first {
		t.Fatalf("See All must retrieve the exact CMS rail without a language filter and in configured order: %d %s", w.Code, body)
	}
	w = httptest.NewRecorder()
	c.PublicSections(w, httptest.NewRequest("GET", "/api/v1/cms/sections?section_id=0&compact=1", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid rail ID returned status %d", w.Code)
	}
}
