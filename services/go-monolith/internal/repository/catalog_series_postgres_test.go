package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Uses temporary tables and rolls back all writes; never touches production data.
func TestSeriesSeasonParentPostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_CMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_CMS_TEST_DATABASE_URL to an isolated PostgreSQL test database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	t.Cleanup(func() { tx.Rollback() })
	for _, stmt := range []string{
		`CREATE TEMP TABLE contents (id bigserial PRIMARY KEY, title text, slug text UNIQUE, content_type text, type text, content_type_id bigint, status text, created_at timestamptz, updated_at timestamptz, producer_id bigint, production_name text) ON COMMIT DROP`,
		`CREATE TEMP TABLE categories (id bigint PRIMARY KEY, name text, slug text) ON COMMIT DROP`,
		`CREATE TEMP TABLE genres (id bigint PRIMARY KEY, name text, slug text) ON COMMIT DROP`,
		`CREATE TEMP TABLE content_categories (content_id bigint, category_id bigint, PRIMARY KEY(content_id, category_id)) ON COMMIT DROP`,
		`CREATE TEMP TABLE content_genres (content_id bigint, genre_id bigint, PRIMARY KEY(content_id, genre_id)) ON COMMIT DROP`,
		`CREATE TEMP TABLE producer_profiles (id bigint PRIMARY KEY, studio_name text, company_name text) ON COMMIT DROP`,
		`INSERT INTO categories VALUES (1,'Kids','kids'), (2,'Family','family')`,
		`INSERT INTO genres VALUES (1,'Comedy','comedy'), (2,'Drama','drama')`,
		`INSERT INTO producer_profiles VALUES (3,'Test Studio','Test Company')`,
		`CREATE TEMP TABLE content_types (id bigint PRIMARY KEY, slug text, name text, title text) ON COMMIT DROP`,
		`INSERT INTO content_types VALUES (20, 'web-series', 'Web Series', 'Web Series')`,
		`CREATE TEMP TABLE series (id bigint PRIMARY KEY, content_id bigint UNIQUE REFERENCES contents(id), total_seasons int, total_episodes int, is_ongoing bool) ON COMMIT DROP`,
		`CREATE TEMP TABLE seasons (id bigserial PRIMARY KEY, series_id bigint NOT NULL REFERENCES series(id), season_number int NOT NULL, title text, release_date date, created_at timestamptz, updated_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE episodes (id bigserial PRIMARY KEY, season_id bigint REFERENCES seasons(id), episode_number int, title text, release_date date, created_at timestamptz, updated_at timestamptz) ON COMMIT DROP`,
		`INSERT INTO contents(id, title, slug, content_type, type) VALUES (135, 'Existing', 'existing', 'SERIES', 'SERIES'), (200, 'Mapped', 'mapped', 'SERIES', 'SERIES'), (201, 'Movie', 'movie', 'MOVIE', 'MOVIE'), (202, 'Collision', 'collision', 'SERIES', 'SERIES')`,
		`INSERT INTO series(id,content_id) VALUES (900,200),(202,201)`,
		`INSERT INTO contents(id,title,slug,content_type,type,content_type_id) VALUES (203,'Alias','alias','WEB_SERIES','MOVIE',NULL),(204,'Taxonomy','taxonomy','MOVIE','MOVIE',20)`,
	} {
		if err := tx.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	schema := NewSchemaHelper(tx)
	// The production helper reads public schema metadata; inject known temporary table schemas.
	schema.tableCols = map[string]map[string]bool{
		"contents": {"id": true, "title": true, "slug": true, "content_type": true, "type": true, "content_type_id": true, "status": true, "created_at": true, "updated_at": true, "producer_id": true, "production_name": true},
		"series":   {"id": true, "content_id": true, "total_seasons": true, "total_episodes": true, "is_ongoing": true},
		"seasons":  {"id": true, "series_id": true, "season_number": true, "title": true, "release_date": true, "created_at": true, "updated_at": true},
		"episodes": {"id": true, "season_id": true, "episode_number": true, "title": true, "release_date": true, "created_at": true, "updated_at": true},
	}
	repo := NewCatalogAdminGormRepository(tx, schema)
	ctx := context.Background()
	for _, contentID := range []int64{203, 204} {
		got, err := repo.GetSeries(ctx, contentID)
		if err != nil || got["contentType"] != "SERIES" {
			t.Fatalf("series alias %d: %v %v", contentID, got, err)
		}
	}

	season, err := repo.CreateSeason(ctx, 135, map[string]interface{}{"season_number": 1, "title": "Season 1", "release_date": ""})
	if err != nil {
		t.Fatal(err)
	}
	sid := ToInt64(season["id"])
	if sid == 0 || ToInt64(season["series_id"]) != 135 {
		t.Fatalf("bad created season: %v", season)
	}
	var count int64
	if err := tx.Table("series").Where("id = 135 AND content_id = 135").Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("missing parent: count=%d err=%v", count, err)
	}
	if _, err := repo.CreateSeason(ctx, 135, map[string]interface{}{"season_number": 1}); !errors.Is(err, ErrSeasonNumberConflict) {
		t.Fatalf("duplicate error: %v", err)
	}
	mapped, err := repo.CreateSeason(ctx, 200, map[string]interface{}{"season_number": 1, "title": "Mapped season"})
	if err != nil || ToInt64(mapped["series_id"]) != 900 {
		t.Fatalf("legacy mapping: %v %v", mapped, err)
	}
	rows, err := repo.ListSeasons(ctx, 200)
	if err != nil || len(rows) != 1 || ToInt64(rows[0]["id"]) != ToInt64(mapped["id"]) {
		t.Fatalf("list mapped: %v %v", rows, err)
	}
	if _, err := repo.CreateSeason(ctx, 201, map[string]interface{}{"season_number": 1}); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("movie accepted: %v", err)
	}
	if _, err := repo.CreateSeason(ctx, 202, map[string]interface{}{"season_number": 1}); !errors.Is(err, ErrSeriesMappingConflict) {
		t.Fatalf("collision accepted: %v", err)
	}
	ep, err := repo.CreateEpisode(ctx, sid, map[string]interface{}{"episode_number": 1, "title": "Episode", "release_date": "", "poster_url": "not in schema"})
	if err != nil || ToInt64(ep["id"]) == 0 {
		t.Fatalf("episode insert: %v %v", ep, err)
	}
	created, err := repo.CreateSeries(ctx, map[string]interface{}{"title": "New series", "categories": []string{"Kids"}, "genres": []string{"Comedy"}, "producer": "Test Studio"})
	if err != nil {
		t.Fatal(err)
	}
	id := ToInt64(created["id"])
	if id <= 0 {
		t.Fatal("no new content ID")
	}
	if err := tx.Table("series").Where("id = ? AND content_id = ?", id, id).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("new series parent: %d %v", count, err)
	}
	verify := func(expectedCategory string) {
		t.Helper()
		row, err := repo.GetSeries(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		cats, _ := row["categories"].([]string)
		gens, _ := row["genres"].([]string)
		if len(cats) != 1 || cats[0] != expectedCategory || len(gens) != 1 || gens[0] != "Comedy" || row["producer"] != "Test Studio" || ToInt64(row["producerId"]) != 3 {
			t.Fatalf("missing series metadata: %v", row)
		}
	}
	verify("Kids")
	if err := repo.UpdateSeries(ctx, id, map[string]interface{}{"title": "Updated title"}); err != nil {
		t.Fatal(err)
	}
	verify("Kids")
	if err := repo.UpdateSeries(ctx, id, map[string]interface{}{"categories": []string{"Family"}}); err != nil {
		t.Fatal(err)
	}
	verify("Family")
	if err := repo.UpdateSeries(ctx, id, map[string]interface{}{"categories": []string{"Unknown"}}); !errors.Is(err, ErrSeriesMetadataInvalid) {
		t.Fatalf("unknown taxonomy: %v", err)
	}
	verify("Family")

}
