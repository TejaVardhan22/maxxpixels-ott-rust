package repository

import (
	"context"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestListContentSubmissionsProductionSchema(t *testing.T) {
	dsn := os.Getenv("MAXX_SCHEMA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_SCHEMA_TEST_DATABASE_URL to a disposable PostgreSQL database")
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
		`CREATE TEMP TABLE producer_submissions (id bigint PRIMARY KEY, production_name text, producer_email text, status text, aadhaar_number text) ON COMMIT DROP`,
		`INSERT INTO producer_submissions VALUES (1, 'Studio One', 'studio@example.test', 'SUBMITTED', 'private'), (2, 'Studio Two', 'other@example.test', 'APPROVED', NULL)`,
	} {
		if err := tx.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	repo := NewProducerAdminGormRepository(tx, NewSchemaHelper(tx), nil)
	rows, err := repo.ListContentSubmissions(context.Background(), "ALL")
	if err != nil || len(rows) != 2 {
		t.Fatalf("expected two submissions, got %d: %v", len(rows), err)
	}
	rows, err = repo.ListContentSubmissions(context.Background(), "submitted")
	if err != nil || len(rows) != 1 {
		t.Fatalf("expected one filtered submission, got %d: %v", len(rows), err)
	}
	row := rows[0]
	if row["producerEmail"] != "studio@example.test" || row["studioName"] != "Studio One" || row["aadhaarNumber"] != nil || row["aadhaar_number"] != nil {
		t.Fatal("submission contact data or KYC redaction incorrect")
	}
	if err := tx.Exec(`ALTER TABLE producer_submissions DROP COLUMN production_name`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ListContentSubmissions(context.Background(), "ALL"); err == nil {
		t.Fatal("database failure was incorrectly reported as success")
	}
}
