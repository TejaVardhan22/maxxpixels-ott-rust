package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type seriesDetailRouteRepo struct {
	repositories.CatalogAdminRepository
	lookup string
}

func (r *seriesDetailRouteRepo) GetPublicCatalogDetail(_ context.Context, key, _ string) (map[string]interface{}, error) {
	r.lookup = key
	return map[string]interface{}{"id": 136, "monetization": "TVOD", "rentPrice": 20, "validityHours": 48, "seasons": []map[string]interface{}{{"id": 3, "episodes": []map[string]interface{}{{"id": 1}, {"id": 2}}}}}, nil
}

func TestSeriesCatalogDetailRoutes(t *testing.T) {
	for path, want := range map[string]string{"/api/v1/catalog/sunday-funday": "sunday-funday", "/api/v1/catalog/content/sunday-funday": "sunday-funday", "/api/v1/catalog/content/id/136": "136"} {
		t.Run(path, func(t *testing.T) {
			repo := &seriesDetailRouteRepo{}
			ctrl := NewCatalogController(service.NewCatalogDomainService(repo, nil, nil))
			w := httptest.NewRecorder()
			ctrl.PublicCatalogRouter(w, httptest.NewRequest(http.MethodGet, path, nil))
			if w.Code != 200 || repo.lookup != want {
				t.Fatalf("status=%d lookup=%q want=%q", w.Code, repo.lookup, want)
			}
			var payload struct {
				Data struct {
					RentPrice     int
					ValidityHours int
					Seasons       []struct{ Episodes []struct{ ID int } }
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if payload.Data.RentPrice != 20 || payload.Data.ValidityHours != 48 || len(payload.Data.Seasons) != 1 || len(payload.Data.Seasons[0].Episodes) != 2 {
				t.Fatalf("incomplete detail: %s", w.Body.String())
			}
		})
	}
}
