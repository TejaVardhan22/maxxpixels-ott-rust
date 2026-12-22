package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestActiveTVODRentalPostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_TVOD_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_TVOD_TEST_DATABASE_URL for a disposable PostgreSQL database")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Database != "maxx_tvod_test" {
		t.Fatal("integration test requires a disposable maxx_tvod_test database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	if err := tx.Exec(`CREATE TEMP TABLE content_purchases (
		user_id BIGINT, content_id BIGINT, status TEXT, expires_at TIMESTAMPTZ, valid_until TIMESTAMPTZ, episode_id BIGINT)`).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	past, soon, later := now.Add(-time.Hour), now.Add(time.Hour), now.Add(2*time.Hour)
	for _, row := range [][]interface{}{
		{42, 7, "ACTIVE", past, nil},
		{42, 7, "ACTIVE", soon, nil},
		{42, 7, " COMPLETED ", nil, later},
		{42, 8, "ACTIVE", past, nil},
		{42, 9, "REFUNDED", later, nil},
		{42, 10, "PAID", nil, nil},
	} {
		if err := tx.Exec("INSERT INTO content_purchases(user_id,content_id,status,expires_at,valid_until) VALUES (?, ?, ?, ?, ?)", row...).Error; err != nil {
			t.Fatal(err)
		}
	}
	checkout := &commerceGormRepo{db: tx}
	playback := &playbackGormRepo{db: tx}
	for _, tc := range []struct {
		userID, contentID int64
		active            bool
	}{
		{42, 7, true}, {43, 7, false}, {42, 8, false}, {42, 9, false}, {42, 10, false},
	} {
		active, expiry, err := checkout.GetActiveTVODRental(context.Background(), tc.userID, tc.contentID)
		if err != nil || active != tc.active {
			t.Fatalf("rental %v returned %v, %v", tc, active, err)
		}
		if active && (expiry == nil || !expiry.Equal(later)) {
			t.Fatalf("expected the latest active expiry, got %v", expiry)
		}
		if playbackActive, err := playback.HasActiveTVODPurchase(context.Background(), tc.userID, tc.contentID); err != nil || playbackActive != active {
			t.Fatalf("playback disagrees with checkout for %v: %v, %v", tc, playbackActive, err)
		}
	}

	if err := tx.Exec("INSERT INTO content_purchases VALUES (?, ?, ?, ?, ?, ?)", 42, 11, "ACTIVE", later, nil, 101).Error; err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		contentID, episodeID int64
		want                 bool
	}{
		{11, 0, false}, {11, 101, true}, {11, 102, false}, {7, 200, true},
	} {
		active, _, err := findActiveTVODRental(tx, 42, tc.contentID, tc.episodeID)
		if err != nil || active != tc.want {
			t.Fatalf("scoped rental %+v: got %v, %v", tc, active, err)
		}
	}
}
