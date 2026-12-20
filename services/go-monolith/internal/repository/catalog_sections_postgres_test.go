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
