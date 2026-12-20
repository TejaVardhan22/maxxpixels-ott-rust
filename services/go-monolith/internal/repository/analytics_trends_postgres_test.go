package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Uses isolated temporary tables to verify SQL totals without touching live data.
func TestDailyTrendsPostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_ANALYTICS_TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	for _, sql := range []string{
		`CREATE TEMP TABLE payments (status text,currency text,amount numeric,refunded_amount numeric,paid_at timestamptz,created_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE users (created_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE playback_sessions (started_at timestamptz) ON COMMIT DROP`,
		`CREATE TEMP TABLE watch_history (last_watched_at timestamptz,position_seconds int) ON COMMIT DROP`,
		`INSERT INTO payments VALUES ('PAID','INR',100,20,'2026-12-20 00:01+00','2026-12-19 23:59+00'),('FAILED','INR',1000,0,NULL,'2026-12-20 12:00+00'),('PAID','USD',50,0,NULL,'2026-12-20 12:00+00')`,
		`INSERT INTO users VALUES ('2026-12-20 00:00+00'),('2026-12-20 23:59+00'),('2026-12-21 00:00+00')`,
		`INSERT INTO playback_sessions VALUES ('2026-12-20 10:00+00'),('2026-12-20 11:00+00')`,
		`INSERT INTO watch_history VALUES ('2026-12-20 10:30+00',1800),('2026-12-20 11:30+00',900)`,
	} {
		if err := tx.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	schema := NewSchemaHelper(tx)
	schema.tableCols["watch_history"] = map[string]bool{"last_watched_at": true, "position_seconds": true}
	repo := NewAnalyticsAdminGormRepository(tx, schema)
	start := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	data, err := repo.GetDailyTrends(context.Background(), []string{"PAID"}, start, start.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	point := data["2026-12-20"]
	if len(data) != 1 || point.Revenue != 80 || point.Users != 2 || point.Streams != 2 || point.WatchHours != 0.75 {
		t.Fatalf("unexpected chart totals: %#v", data)
	}
}
