package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestAdminLogoutAllPostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_LOGOUT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_LOGOUT_TEST_DATABASE_URL for PostgreSQL integration testing")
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
		`CREATE TEMP TABLE users (id bigint PRIMARY KEY, sessions_revoked_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE refresh_tokens (user_id bigint) ON COMMIT DROP`,
		`CREATE TEMP TABLE devices (user_id bigint, is_active bool, revoked_at timestamptz, updated_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE playback_sessions (user_id bigint, status text, is_active bool) ON COMMIT DROP`,
		`INSERT INTO users (id) VALUES (1), (2)`,
		`INSERT INTO refresh_tokens VALUES (1), (2)`,
		`INSERT INTO devices (user_id, is_active) VALUES (1, true), (2, true)`,
		`INSERT INTO playback_sessions VALUES (1, 'ACTIVE', true), (2, 'ACTIVE', true)`,
	} {
		if err := tx.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	repo := NewAdminOpsGormRepository(tx, NewSchemaHelper(tx), nil)
	ctx := context.Background()
	check := func(query string, want int) {
		t.Helper()
		var count int
		if err := tx.Raw(query).Scan(&count).Error; err != nil || count != want {
			t.Fatalf("%s: count = %d, want %d, error %v", query, count, want, err)
		}
	}
	if err := repo.RevokeAdminUserDevices(ctx, 1); err != nil {
		t.Fatal(err)
	}
	check(`SELECT count(*) FROM users WHERE id = 1 AND sessions_revoked_at IS NOT NULL`, 1)
	check(`SELECT count(*) FROM refresh_tokens WHERE user_id = 1`, 0)
	check(`SELECT count(*) FROM devices WHERE user_id = 1 AND NOT is_active AND revoked_at IS NOT NULL`, 1)
	check(`SELECT count(*) FROM playback_sessions WHERE user_id = 1 AND status = 'STOPPED' AND NOT is_active`, 1)
	check(`SELECT count(*) FROM refresh_tokens WHERE user_id = 2`, 1)
	check(`SELECT count(*) FROM devices WHERE user_id = 2 AND is_active`, 1)
	check(`SELECT count(*) FROM playback_sessions WHERE user_id = 2 AND status = 'ACTIVE' AND is_active`, 1)

	if err := tx.Exec(`ALTER TABLE playback_sessions ADD CHECK (user_id <> 2 OR status = 'ACTIVE')`).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.RevokeAdminUserDevices(ctx, 2); err == nil {
		t.Fatal("reported success despite a playback update failure")
	}
	check(`SELECT count(*) FROM users WHERE id = 2 AND sessions_revoked_at IS NULL`, 1)
	check(`SELECT count(*) FROM refresh_tokens WHERE user_id = 2`, 1)
	check(`SELECT count(*) FROM devices WHERE user_id = 2 AND is_active`, 1)
	if err := repo.RevokeAdminUserDevices(ctx, 999); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("missing account returned %v", err)
	}
}
