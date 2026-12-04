package repository

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/maxxpixels/go-monolith/pkg/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPortalAuthenticatorPostgresRLS(t *testing.T) {
	dsn := os.Getenv("MAXX_AUTH_RLS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_AUTH_RLS_TEST_DATABASE_URL for a disposable PostgreSQL database")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Database != "maxx_portal_rls_test" {
		t.Fatal("integration test requires a disposable maxx_portal_rls_test database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var bypass bool
	if err := db.Raw("SELECT rolbypassrls OR rolsuper FROM pg_roles WHERE rolname = current_user").Scan(&bypass).Error; err != nil || bypass {
		t.Fatal("integration test requires a non-superuser without BYPASSRLS")
	}
	if err := db.AutoMigrate(&models.PortalAuthenticator{}); err != nil {
		t.Fatal(err)
	}
	if err := EnsurePortalAuthenticatorRLS(db); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	store := NewPortalAuthenticatorStore(db)
	if ok, err := store.EnrollPortalAuthenticator(ctx, 101, []byte("synthetic-fixture"), 5); err != nil || !ok {
		t.Fatalf("scoped enrollment failed: %v", err)
	}
	if secret, err := store.GetPortalAuthenticator(ctx, 101); err != nil || string(secret) != "synthetic-fixture" {
		t.Fatalf("scoped read failed: %v", err)
	}
	if secret, err := store.GetPortalAuthenticator(ctx, 102); err != nil || secret != nil {
		t.Fatalf("read across accounts was not denied: %v", err)
	}
	if ok, err := store.ConsumePortalAuthenticatorCounter(ctx, 101, 6); err != nil || !ok {
		t.Fatalf("scoped counter update failed: %v", err)
	}
	var visible int64
	if err := db.Model(&models.PortalAuthenticator{}).Count(&visible).Error; err != nil || visible != 0 {
		t.Fatalf("unscoped read returned %d rows: %v", visible, err)
	}
	if err := db.Create(&models.PortalAuthenticator{UserID: 102, Secret: []byte("fixture")}).Error; err == nil {
		t.Fatal("unscoped insert was allowed")
	}
}
