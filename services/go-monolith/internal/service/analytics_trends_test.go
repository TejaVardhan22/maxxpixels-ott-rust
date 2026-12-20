package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

func TestTrendRollupsPreserveRangesAndTotals(t *testing.T) {
	now := time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC)
	daily := map[string]repositories.TrendPoint{
		"2026-12-20": {Revenue: 12.345, Users: 2, Streams: 3, WatchHours: 1.235},
		"2026-12-19": {Revenue: 1.234, Users: 1, Streams: 1, WatchHours: 0.234},
		"2026-12-14": {Revenue: 4, Users: 2},
		"2026-12-13": {Revenue: 10},
		"2026-11-30": {Revenue: 7},
		"2026-01-01": {Revenue: 8},
		"2025-12-31": {Revenue: 999},
	}
	seven := buildDayTrends(daily, now, 7, 1, "Mon")
	if len(seven) != 7 || seven[0].Revenue != 4 || seven[6].Revenue != 12.35 || seven[6].Users != 2 {
		t.Fatalf("bad 7 day chart: %#v", seven)
	}
	weekly := buildDayTrends(daily, now, 90, 7, "02 Jan")
	last := weekly[len(weekly)-1]
	if len(weekly) != 13 || last.Revenue != 17.58 || last.WatchHours != 1.47 || last.Users != 5 || last.Streams != 4 {
		t.Fatalf("bad weekly chart: %#v", last)
	}
	months := buildMonthTrends(daily, now)
	if len(months) != 12 || months[0].Revenue != 8 || months[10].Revenue != 7 || months[11].Revenue != 27.58 {
		t.Fatalf("bad monthly chart: %#v", months)
	}
}

type dailyTrendRepo struct {
	repositories.AnalyticsAdminRepository
	calls atomic.Int64
	fail  atomic.Bool
}

func (r *dailyTrendRepo) GetDailyTrends(ctx context.Context, _ []string, _, _ time.Time) (map[string]repositories.TrendPoint, error) {
	r.calls.Add(1)
	if r.fail.Load() {
		return nil, errors.New("unavailable")
	}
	select {
	case <-time.After(10 * time.Millisecond):
		return map[string]repositories.TrendPoint{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestTrendsCoalesceAndCacheSuccessfulRequests(t *testing.T) {
	repo := &dailyTrendRepo{}
	svc := NewAnalyticsDomainService(repo, nil, nil)
	var wg sync.WaitGroup
	now := time.Now().UTC()
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, err := svc.loadTrends(context.Background(), []string{"PAID"}, now)
			if err != nil || len(data["7d"]) != 7 {
				t.Errorf("load trends: %v", err)
			}
		}()
	}
	wg.Wait()
	if calls := repo.calls.Load(); calls != 1 {
		t.Fatalf("expected one aggregate, got %d", calls)
	}
	if _, err := svc.loadTrends(context.Background(), []string{"PAID"}, now); err != nil {
		t.Fatal(err)
	}
	if repo.calls.Load() != 1 {
		t.Fatal("fresh cache was not used")
	}
}

func TestTrendFailureIsNotCached(t *testing.T) {
	repo := &dailyTrendRepo{}
	repo.fail.Store(true)
	svc := NewAnalyticsDomainService(repo, nil, nil)
	now := time.Now().UTC()
	if _, err := svc.loadTrends(context.Background(), nil, now); err == nil {
		t.Fatal("expected error")
	}
	repo.fail.Store(false)
	if _, err := svc.loadTrends(context.Background(), nil, now); err != nil {
		t.Fatal(err)
	}
	if repo.calls.Load() != 2 {
		t.Fatal("failed aggregate was cached")
	}
}
