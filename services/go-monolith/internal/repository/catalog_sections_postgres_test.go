package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCMSSectionVisibilityAndDeletePostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_CMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_CMS_TEST_DATABASE_URL to run PostgreSQL integration test")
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
		`CREATE TEMP TABLE sections (id bigint PRIMARY KEY, is_active boolean NOT NULL, updated_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE section_items (id bigint PRIMARY KEY, section_id bigint REFERENCES sections(id), content_id bigint) ON COMMIT DROP`,
		`CREATE TEMP TABLE section_constraints (section_id bigint REFERENCES sections(id)) ON COMMIT DROP`,
		`INSERT INTO sections VALUES (1, true, NULL), (2, true, NULL)`,
		`INSERT INTO section_items VALUES (1,1,101), (2,2,102)`,
		`INSERT INTO section_constraints VALUES (2)`,
	} {
		if err := tx.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	schema := NewSchemaHelper(tx)
	// SchemaHelper inspects public tables, while this isolated test uses temporary tables.
	schema.tableCols["sections"] = map[string]bool{"id": true, "is_active": true, "updated_at": true}
	repo := NewCatalogAdminGormRepository(tx, schema)
	ctx := context.Background()
	check := func(query string, want int) {
		t.Helper()
		var count int
		if err := tx.Raw(query).Scan(&count).Error; err != nil || count != want {
			t.Fatalf("%s: count %d, want %d, error %v", query, count, want, err)
		}
	}
	if err := repo.UpdateTableRow(ctx, "sections", 1, map[string]interface{}{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	check(`SELECT count(*) FROM sections WHERE id=1 AND NOT is_active`, 1)
	check(`SELECT count(*) FROM section_items WHERE section_id=1`, 1)
	if err := repo.DeleteTableRow(ctx, "sections", 1); err != nil {
		t.Fatal(err)
	}
	check(`SELECT count(*) FROM sections WHERE id=1`, 0)
	check(`SELECT count(*) FROM section_items WHERE section_id=1`, 0)
	if err := repo.DeleteTableRow(ctx, "sections", 2); err == nil {
		t.Fatal("expected foreign key failure")
	}
	check(`SELECT count(*) FROM sections WHERE id=2`, 1)
	check(`SELECT count(*) FROM section_items WHERE section_id=2`, 1)
	if err := repo.DeleteTableRow(ctx, "sections", 999); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("missing row: %v", err)
	}
}

func TestCMSPortalAttachmentsPostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_CMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_CMS_TEST_DATABASE_URL to run PostgreSQL integration test")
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
		`CREATE TEMP TABLE sections (id bigint PRIMARY KEY, slug text, title text, section_type text, is_active boolean DEFAULT TRUE, display_order int, updated_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE contents (id bigint PRIMARY KEY, title text, status text, original_language_code text) ON COMMIT DROP`,
		`CREATE TEMP TABLE section_items (id bigserial PRIMARY KEY, section_id bigint REFERENCES sections(id), content_id bigint REFERENCES contents(id), display_order int) ON COMMIT DROP`,
		`CREATE TEMP TABLE languages (code text, name text) ON COMMIT DROP`,
		`INSERT INTO sections VALUES (1,'cms-kannada-picks','Kannada','CURATED',TRUE,1,NULL),(2,'cms-all-indian-picks','Indian','CURATED',TRUE,1,NULL),(3,'cms-kannada-new','New','CURATED',TRUE,2,NULL)`,
		`INSERT INTO contents VALUES (10,'Kannada title','PUBLISHED','kn'),(20,'Telugu title','PUBLISHED','te'),(30,'Draft','DRAFT','kn')`,
	} {
		if err := tx.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	schema := NewSchemaHelper(tx)
	schema.tableCols["sections"] = map[string]bool{"id": true, "slug": true, "updated_at": true, "display_order": true}
	schema.tableCols["section_items"] = map[string]bool{"id": true, "section_id": true, "content_id": true, "display_order": true}
	repo := NewCatalogAdminGormRepository(tx, schema)
	ctx := context.Background()
	add := func(section, content int64) error {
		_, err := repo.AddSectionItem(ctx, section, map[string]interface{}{"content_id": content})
		return err
	}
	if err := add(1, 10); err != nil {
		t.Fatal(err)
	}
	if err := add(1, 10); !errors.Is(err, ErrSectionDuplicate) {
		t.Fatalf("duplicate: %v", err)
	}
	if err := add(1, 20); !errors.Is(err, ErrSectionLanguage) {
		t.Fatalf("wrong portal: %v", err)
	}
	if err := add(1, 30); !errors.Is(err, ErrSectionUnpublished) {
		t.Fatalf("draft: %v", err)
	}
	if err := add(2, 20); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateTableRow(ctx, "sections", 1, map[string]interface{}{"slug": "cms-all-indian-moved"}); !errors.Is(err, ErrSectionLanguage) {
		t.Fatalf("move with wrong language: %v", err)
	}
	if err := repo.ReorderSections(ctx, []int64{3, 1}); err != nil {
		t.Fatal(err)
	}
	if err := repo.ReorderSections(ctx, []int64{1, 2}); !errors.Is(err, ErrSectionLanguage) {
		t.Fatalf("mixed order: %v", err)
	}
	items, err := repo.ListPublicSectionItems(ctx, 2, "non-kannada")
	if err != nil || len(items) != 1 || ToInt64(items[0]["id"]) != 20 {
		t.Fatalf("Indian detail: %v %v", items, err)
	}
}
