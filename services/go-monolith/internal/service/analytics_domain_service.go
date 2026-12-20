package service

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
)

// AnalyticsDomainService aggregates dashboard KPIs, live telemetry, trends, and platform analytics using errgroup.
type AnalyticsDomainService struct {
	repo            repositories.AnalyticsAdminRepository
	async           *async.Dispatcher
	redis           *cache.Store
	trendMu         sync.Mutex
	trendFlight     singleflight.Group
	trendCache      map[string][]repositories.TrendPoint
	trendCacheDay   string
	trendCacheUntil time.Time
}

// NewAnalyticsDomainService creates an AnalyticsDomainService.
func NewAnalyticsDomainService(repo repositories.AnalyticsAdminRepository, asyncDispatcher *async.Dispatcher, redis *cache.Store) *AnalyticsDomainService {
	return &AnalyticsDomainService{repo: repo, async: asyncDispatcher, redis: redis}
}

func probeRedis(ctx context.Context, store *cache.Store) (status string, latencyMs int64, meta string) {
	if store == nil {
		return "DOWN", 0, "Redis client unavailable"
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	start := time.Now()
	err := store.Ping(ctx)
	latencyMs = time.Since(start).Milliseconds()
	if err != nil {
		return "DOWN", latencyMs, "PING failed"
	}
	return "UP", latencyMs, "PING succeeded"
}

// All chart variants share one daily aggregate. UTC day boundaries match
// the previous reporting windows while preventing inconsistent day cutoffs.
func sumTrendWindow(daily map[string]repositories.TrendPoint, start, end time.Time, label string) repositories.TrendPoint {
	point := repositories.TrendPoint{Label: label}
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		row := daily[day.Format("2006-01-02")]
		point.Revenue += row.Revenue
		point.Users += row.Users
		point.Streams += row.Streams
		point.WatchHours += row.WatchHours
	}
	point.Revenue = math.Round(point.Revenue*100) / 100
	point.WatchHours = math.Round(point.WatchHours*100) / 100
	return point
}

func buildDayTrends(daily map[string]repositories.TrendPoint, now time.Time, days, stepDays int, labelFmt string) []repositories.TrendPoint {
	points := (days + stepDays - 1) / stepDays
	out := make([]repositories.TrendPoint, points)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	for i := points - 1; i >= 0; i-- {
		end := tomorrow.AddDate(0, 0, -i*stepDays)
		start := end.AddDate(0, 0, -stepDays)
		out[points-1-i] = sumTrendWindow(daily, start, end, start.Format(labelFmt))
	}
	return out
}

func buildMonthTrends(daily map[string]repositories.TrendPoint, now time.Time) []repositories.TrendPoint {
	out := make([]repositories.TrendPoint, 12)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for i := 11; i >= 0; i-- {
		start := month.AddDate(0, -i, 0)
		out[11-i] = sumTrendWindow(daily, start, start.AddDate(0, 1, 0), start.Format("Jan"))
	}
	return out
}

// Dashboard and Analytics share a short-lived, successful chart snapshot.
// Concurrent requests coalesce; live metrics continue to use their own endpoints.
func (s *AnalyticsDomainService) loadTrends(ctx context.Context, paidStatuses []string, now time.Time) (map[string][]repositories.TrendPoint, error) {
	day := now.Format("2006-01-02")
	readCache := func() map[string][]repositories.TrendPoint {
		s.trendMu.Lock()
		defer s.trendMu.Unlock()
		if s.trendCacheDay == day && time.Now().Before(s.trendCacheUntil) {
			return s.trendCache
		}
		return nil
	}
	if cached := readCache(); cached != nil {
		return cached, nil
	}
	ch := s.trendFlight.DoChan(day, func() (interface{}, error) {
		if cached := readCache(); cached != nil {
			return cached, nil
		}
		workCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		data, err := s.computeTrends(workCtx, paidStatuses, now)
		if err != nil {
			return nil, err
		}
		s.trendMu.Lock()
		s.trendCache, s.trendCacheDay, s.trendCacheUntil = data, day, time.Now().Add(30*time.Second)
		s.trendMu.Unlock()
		return data, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-ch:
		if result.Err != nil {
			return nil, result.Err
		}
		return result.Val.(map[string][]repositories.TrendPoint), nil
	}
}

func (s *AnalyticsDomainService) computeTrends(ctx context.Context, paidStatuses []string, now time.Time) (map[string][]repositories.TrendPoint, error) {
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	start := month.AddDate(0, -11, 0)
	end := month.AddDate(0, 1, 0)
	daily, err := s.repo.GetDailyTrends(ctx, paidStatuses, start, end)
	if err != nil {
		return nil, fmt.Errorf("load analytics trends: %w", err)
	}
	return map[string][]repositories.TrendPoint{
		"7d": buildDayTrends(daily, now, 7, 1, "Mon"), "30d": buildDayTrends(daily, now, 30, 1, "02 Jan"),
		"90d": buildDayTrends(daily, now, 90, 7, "02 Jan"), "12m": buildMonthTrends(daily, now),
	}, nil
}

// GetDashboard returns the complete Admin Dashboard payload with parallel DB aggregations.
func (s *AnalyticsDomainService) GetDashboard(ctx context.Context) (map[string]interface{}, error) {
	paidStatuses := []string{"SUCCESS", "CAPTURED", "PAID", "COMPLETED"}

	var (
		totalUsers, totalContent, activeSubs, totalBanners, totalGenres, totalCategories int64
		monthlyRevenue                                                                   float64
		dailyActiveUsers, weeklyActiveUsers, monthlyActiveUsers                          int64
		totalViews, monthlyViews                                                         int64
		trends7d, trends30d, trends90d, trends12m                                        []repositories.TrendPoint
		devRows                                                                          []repositories.DeviceBreakdownItem
		topContent                                                                       []repositories.TopContentItem
		totalPayments, successPayments, failedPayments                                   int64
		totalCollected                                                                   float64
		cancelledSubs, expiredSubs, returningUsers30d, pendingApprovals                  int64
		concurrentStreams, uniqueViews24h                                                int64
		totalWatchHoursToday, avgCompletion, tvodRev, adsRev                             float64
		weeklyWatchHours                                                                 []map[string]interface{}
		liveStreams                                                                      []map[string]interface{}
		geoRows                                                                          []repositories.GeoStatItem
		dbSizeBytes, payingUsers, dbLatency                                              int64
		dbHealthy                                                                        bool
		redisStatus                                                                      string
		redisLatency                                                                     int64
		redisMeta                                                                        string
	)

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)

	g.Go(func() error { totalUsers = s.repo.CountTable(gctx, "users"); return nil })
	g.Go(func() error { totalContent = s.repo.CountTable(gctx, "contents"); return nil })
	g.Go(func() error { activeSubs = s.repo.CountActiveSubscriptions(gctx); return nil })
	g.Go(func() error { totalBanners = s.repo.CountTable(gctx, "banners"); return nil })
	g.Go(func() error { totalGenres = s.repo.CountTable(gctx, "genres"); return nil })
	g.Go(func() error { totalCategories = s.repo.CountTable(gctx, "categories"); return nil })
	g.Go(func() error { monthlyRevenue = s.repo.SumMonthlyPaidRevenue(gctx, paidStatuses); return nil })
	g.Go(func() error { dailyActiveUsers = s.repo.CountActiveUsersSince(gctx, "1 day"); return nil })
	g.Go(func() error { weeklyActiveUsers = s.repo.CountActiveUsersSince(gctx, "7 days"); return nil })
	g.Go(func() error { monthlyActiveUsers = s.repo.CountActiveUsersSince(gctx, "30 days"); return nil })
	g.Go(func() error { totalViews = s.repo.SumContentViewCounts(gctx); return nil })
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	g.Go(func() error {
		monthlyViews = s.repo.SumMonthlyContentViewCounts(gctx, monthStart, now.Add(time.Nanosecond))
		return nil
	})

	g.Go(func() error {
		trends, err := s.loadTrends(gctx, paidStatuses, now)
		if err != nil {
			return err
		}
		trends7d, trends30d, trends90d, trends12m = trends["7d"], trends["30d"], trends["90d"], trends["12m"]
		return nil
	})

	g.Go(func() error { devRows = s.repo.GetDeviceBreakdown(gctx); return nil })
	g.Go(func() error { topContent = s.repo.GetDashboardTopContent(gctx); return nil })
	g.Go(func() error {
		totalPayments, successPayments, failedPayments, totalCollected = s.repo.GetPaymentWindowStats(gctx, paidStatuses)
		return nil
	})
	g.Go(func() error { cancelledSubs = s.repo.CountSubscriptionsByStatus(gctx, "CANCELLED"); return nil })
	g.Go(func() error { expiredSubs = s.repo.CountSubscriptionsByStatus(gctx, "EXPIRED"); return nil })
	g.Go(func() error { returningUsers30d = s.repo.CountReturningUsers30d(gctx); return nil })
	g.Go(func() error { pendingApprovals = s.repo.CountPendingContentApprovals(gctx); return nil })
	g.Go(func() error { concurrentStreams = s.repo.CountConcurrentStreams(gctx); return nil })
	g.Go(func() error { uniqueViews24h = s.repo.CountUniqueViews24h(gctx); return nil })
	g.Go(func() error { totalWatchHoursToday = s.repo.SumWatchHours24h(gctx); return nil })
	g.Go(func() error { avgCompletion = s.repo.AvgWatchCompletion(gctx); return nil })
	g.Go(func() error { tvodRev = s.repo.SumTVODMonthlyRevenue(gctx); return nil })
	g.Go(func() error { adsRev = s.repo.SumAdsMonthlyRevenue(gctx); return nil })
	g.Go(func() error { payingUsers = s.repo.CountDistinctPayingUsers(gctx, paidStatuses); return nil })
	g.Go(func() error { liveStreams, _ = s.repo.ListLiveStreams(gctx, 10); return nil })
	g.Go(func() error { geoRows = s.repo.ListGeoRows(gctx, true); return nil })
	g.Go(func() error { dbSizeBytes = s.repo.GetDatabaseSizeBytes(gctx); return nil })
	g.Go(func() error {
		start := time.Now()
		dbHealthy = s.repo.CheckDBHealth(gctx)
		dbLatency = time.Since(start).Milliseconds()
		return nil
	})
	g.Go(func() error {
		redisStatus, redisLatency, redisMeta = probeRedis(gctx, s.redis)
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	weeklyWatchHours = make([]map[string]interface{}, 0, len(trends7d))
	for _, point := range trends7d {
		weeklyWatchHours = append(weeklyWatchHours, map[string]interface{}{"day": point.Label, "label": point.Label, "hours": point.WatchHours, "watchHours": point.WatchHours, "streams": point.Streams})
	}

	var arpu, arppu float64
	if totalUsers > 0 {
		arpu = math.Round(monthlyRevenue/float64(totalUsers)*100) / 100
	}
	if activeSubs > 0 {
		arppu = math.Round(monthlyRevenue/float64(activeSubs)*100) / 100
	}
	successRate := 0.0
	if totalPayments > 0 {
		successRate = math.Round(float64(successPayments)*100/float64(totalPayments)*100) / 100
	}
	churnRate := 0.0
	totalSubsAll := activeSubs + cancelledSubs + expiredSubs
	if totalSubsAll > 0 {
		churnRate = math.Round(float64(cancelledSubs+expiredSubs)*100/float64(totalSubsAll)*100) / 100
	}
	retention30d := 0.0
	if totalUsers > 0 {
		retention30d = math.Round(float64(returningUsers30d)*100/float64(totalUsers)*100) / 100
	}
	signupToPaid := 0.0
	if totalUsers > 0 {
		signupToPaid = math.Round(float64(payingUsers)*100/float64(totalUsers)*100) / 100
	}

	svodRev := monthlyRevenue - tvodRev
	if svodRev < 0 {
		svodRev = monthlyRevenue
	}
	revAttr := map[string]interface{}{
		"monthly": map[string]interface{}{
			"svod":  math.Round(svodRev*100) / 100,
			"tvod":  math.Round(tvodRev*100) / 100,
			"ads":   math.Round(adsRev*100) / 100,
			"total": math.Round((svodRev+tvodRev+adsRev)*100) / 100,
		},
	}

	storageUsedGb := math.Round(float64(dbSizeBytes)/(1024*1024*1024)*100) / 100
	storageTotalGb := 100.0
	var stat syscall.Statfs_t
	if err := syscall.Statfs("/", &stat); err == nil {
		storageTotalGb = math.Round(float64(stat.Blocks*uint64(stat.Bsize))/(1024*1024*1024)*100) / 100
		diskUsed := math.Round(float64((stat.Blocks-stat.Bfree)*uint64(stat.Bsize))/(1024*1024*1024)*100) / 100
		if diskUsed > storageUsedGb {
			storageUsedGb = diskUsed
		}
	}

	topMarkets := make([]map[string]interface{}, 0, len(geoRows))
	for _, gr := range geoRows {
		topMarkets = append(topMarkets, map[string]interface{}{"market": gr.Country, "eventsOrUsers": gr.Views, "users": gr.Users, "views": gr.Views})
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	infraTelemetry := []map[string]interface{}{
		{"serviceName": "PostgreSQL", "meta": fmt.Sprintf("latency=%dms db=%.2fGB disk=%.1f/%.1fGB", dbLatency, float64(dbSizeBytes)/(1024*1024*1024), storageUsedGb, storageTotalGb), "status": map[bool]string{true: "Healthy", false: "Down"}[dbHealthy], "statusClass": map[bool]string{true: "green", false: "red"}[dbHealthy], "latencyMs": dbLatency},
		{"serviceName": "Redis", "meta": redisMeta, "status": redisStatus, "statusClass": map[string]string{"UP": "green", "DOWN": "red", "Healthy": "green"}[redisStatus], "latencyMs": redisLatency},
		{"serviceName": "Go Monolith", "meta": fmt.Sprintf("goroutines=%d heap=%.1fMB", runtime.NumGoroutine(), math.Round(float64(mem.Alloc)/(1024*1024)*100)/100), "status": "Operational", "statusClass": "green", "goroutines": runtime.NumGoroutine(), "heapMb": math.Round(float64(mem.Alloc)/(1024*1024)*100) / 100},
	}

	return map[string]interface{}{
		"totalUsers":              totalUsers,
		"activeSubscribers":       activeSubs,
		"monthlyRevenue":          monthlyRevenue,
		"totalContent":            totalContent,
		"pendingApprovals":        pendingApprovals,
		"concurrentStreams":       concurrentStreams,
		"storageUsedGb":           storageUsedGb,
		"storageTotalGb":          storageTotalGb,
		"avgCompletionRate":       avgCompletion,
		"dailyActiveUsers":        dailyActiveUsers,
		"weeklyActiveUsers":       weeklyActiveUsers,
		"monthlyActiveUsers":      monthlyActiveUsers,
		"totalWatchHoursToday":    totalWatchHoursToday,
		"totalViews":              totalViews,
		"monthlyViews":            monthlyViews,
		"uniqueViews24h":          uniqueViews24h,
		"totalBanners":            totalBanners,
		"totalGenres":             totalGenres,
		"totalCategories":         totalCategories,
		"arpu":                    arpu,
		"arppu":                   arppu,
		"revenueAttribution":      revAttr,
		"paymentMetrics":          map[string]interface{}{"successRate": successRate, "totalCollected": totalCollected, "successful": successPayments, "failed": failedPayments, "total": totalPayments},
		"subscriptionMetrics":     map[string]interface{}{"churnRate": churnRate, "cancelled": cancelledSubs, "expired": expiredSubs, "active": activeSubs},
		"engagementMetrics":       map[string]interface{}{"retentionRate30d": retention30d, "returningUsers30d": returningUsers30d},
		"funnelMetrics":           map[string]interface{}{"visitors": totalUsers, "registered": totalUsers, "subscribed": activeSubs, "activeViewers": returningUsers30d, "payingUsers": payingUsers, "signupToPaidRate": signupToPaid},
		"geoMetrics":              map[string]interface{}{"topCountries": geoRows, "topMarkets": topMarkets},
		"liveStreams":             liveStreams,
		"timeSeriesTrends":        map[string]interface{}{"7d": trends7d, "30d": trends30d, "90d": trends90d, "12m": trends12m},
		"weeklyWatchHours":        weeklyWatchHours,
		"deviceBreakdown":         devRows,
		"topContent":              topContent,
		"infrastructureTelemetry": infraTelemetry,
	}, nil
}

// GetLiveAnalytics returns concurrent active streams, 24h unique viewers, and per-client views.
func (s *AnalyticsDomainService) GetLiveAnalytics(ctx context.Context) map[string]interface{} {
	var (
		concurrent     int64
		uniqueViews24h int64
		streams        []map[string]interface{}
		clientRows     []map[string]interface{}
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { concurrent = s.repo.CountConcurrentStreams(gctx); return nil })
	g.Go(func() error { uniqueViews24h = s.repo.CountUniqueViews24h(gctx); return nil })
	g.Go(func() error { streams, _ = s.repo.ListLiveStreams(gctx, 20); return nil })
	g.Go(func() error { clientRows, _ = s.repo.ListClientPlatformViews(gctx); return nil })
	_ = g.Wait()

	return map[string]interface{}{
		"activeUsers":       concurrent,
		"activeStreams":     streams,
		"concurrentStreams": concurrent,
		"uniqueViews24h":    uniqueViews24h,
		"viewsByClient":     clientRows,
		"events":            []interface{}{},
	}
}

func (s *AnalyticsDomainService) GetDashboardLive(ctx context.Context) (map[string]interface{}, error) {
	metrics, err := s.repo.ReadDashboardLive(ctx)
	if err != nil {
		return nil, err
	}
	result := map[string]interface{}{"metrics": metrics, "updatedAt": time.Now().UTC()}
	if streams, err := s.repo.ListLiveStreams(ctx, 20); err == nil {
		result["activeStreams"] = streams
	}
	return result, nil
}

// GetAnalytics returns comprehensive timeframe analytics using parallel goroutines.
func (s *AnalyticsDomainService) GetAnalytics(ctx context.Context, tf string) (map[string]interface{}, error) {
	if strings.TrimSpace(tf) == "" {
		tf = "30d"
	}
	paidStatuses := []string{"SUCCESS", "CAPTURED", "PAID", "COMPLETED"}

	var (
		totalUsers, activeSubs, totalContent                       int64
		monthlyRevenue                                             float64
		dailyActiveUsers, weeklyActiveUsers, monthlyActiveUsers    int64
		totalViews, monthlyViews                                   int64
		uniqueViews24h, concurrentStreams                          int64
		totalWatchHoursToday, avgCompletion                        float64
		trends7d, trends30d, trends90d, trends12m                  []repositories.TrendPoint
		devRows                                                    []repositories.DeviceBreakdownItem
		topContent                                                 []repositories.TopContentItem
		totalPayments, successPayments, failedPayments             int64
		totalCollected                                             float64
		cancelledSubs, expiredSubs, payingUsers, returningUsers30d int64
		tvodRev, adsRev                                            float64
		geoRows                                                    []repositories.GeoStatItem
		refundedPayments, pendingPayments                          int64
		refundAmount, avgSessionMinutes                            float64
		failureReasons, byContentType                              []map[string]interface{}
	)

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)

	g.Go(func() error { totalUsers = s.repo.CountTable(gctx, "users"); return nil })
	g.Go(func() error { totalContent = s.repo.CountTable(gctx, "contents"); return nil })
	g.Go(func() error { activeSubs = s.repo.CountActiveSubscriptions(gctx); return nil })
	g.Go(func() error { monthlyRevenue = s.repo.SumMonthlyPaidRevenue(gctx, paidStatuses); return nil })
	g.Go(func() error { dailyActiveUsers = s.repo.CountActiveUsersSince(gctx, "1 day"); return nil })
	g.Go(func() error { weeklyActiveUsers = s.repo.CountActiveUsersSince(gctx, "7 days"); return nil })
	g.Go(func() error { monthlyActiveUsers = s.repo.CountActiveUsersSince(gctx, "30 days"); return nil })
	g.Go(func() error { totalViews = s.repo.SumContentViewCounts(gctx); return nil })
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	g.Go(func() error {
		monthlyViews = s.repo.SumMonthlyContentViewCounts(gctx, monthStart, now.Add(time.Nanosecond))
		return nil
	})
	g.Go(func() error { uniqueViews24h = s.repo.CountUniqueViews24h(gctx); return nil })
	g.Go(func() error { totalWatchHoursToday = s.repo.SumWatchHours24h(gctx); return nil })
	g.Go(func() error { avgCompletion = s.repo.AvgWatchCompletion(gctx); return nil })
	g.Go(func() error { concurrentStreams = s.repo.CountConcurrentStreams(gctx); return nil })
	g.Go(func() error {
		trends, err := s.loadTrends(gctx, paidStatuses, now)
		if err != nil {
			return err
		}
		trends7d, trends30d, trends90d, trends12m = trends["7d"], trends["30d"], trends["90d"], trends["12m"]
		return nil
	})
	g.Go(func() error { devRows = s.repo.GetDeviceBreakdown(gctx); return nil })
	g.Go(func() error { topContent = s.repo.GetAnalyticsTopContent(gctx); return nil })
	g.Go(func() error {
		totalPayments, successPayments, failedPayments, totalCollected = s.repo.GetPaymentWindowStats(gctx, paidStatuses)
		return nil
	})
	g.Go(func() error { cancelledSubs = s.repo.CountSubscriptionsByStatus(gctx, "CANCELLED"); return nil })
	g.Go(func() error { expiredSubs = s.repo.CountSubscriptionsByStatus(gctx, "EXPIRED"); return nil })
	g.Go(func() error { payingUsers = s.repo.CountDistinctPayingUsers(gctx, paidStatuses); return nil })
	g.Go(func() error { returningUsers30d = s.repo.CountReturningUsers30d(gctx); return nil })
	g.Go(func() error { tvodRev = s.repo.SumTVODMonthlyRevenue(gctx); return nil })
	g.Go(func() error { adsRev = s.repo.SumAdsMonthlyRevenue(gctx); return nil })
	g.Go(func() error { geoRows = s.repo.ListGeoRows(gctx, false); return nil })
	g.Go(func() error {
		refundedPayments, refundAmount, pendingPayments, failureReasons, avgSessionMinutes, byContentType = s.repo.GetExtraAnalyticsStats(gctx)
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	arpu, arppu := 0.0, 0.0
	if totalUsers > 0 {
		arpu = math.Round(monthlyRevenue/float64(totalUsers)*100) / 100
	}
	if activeSubs > 0 {
		arppu = math.Round(monthlyRevenue/float64(activeSubs)*100) / 100
	}
	successRate := 0.0
	if totalPayments > 0 {
		successRate = math.Round(float64(successPayments)*100/float64(totalPayments)*100) / 100
	}
	churnRate := 0.0
	totalSubsAll := activeSubs + cancelledSubs + expiredSubs
	if totalSubsAll > 0 {
		churnRate = math.Round(float64(cancelledSubs+expiredSubs)*100/float64(totalSubsAll)*100) / 100
	}
	signupToPaid := 0.0
	if totalUsers > 0 {
		signupToPaid = math.Round(float64(payingUsers)*100/float64(totalUsers)*100) / 100
	}
	retention30d := 0.0
	signupToActiveRate := 0.0
	if totalUsers > 0 {
		retention30d = math.Round(float64(returningUsers30d)*100/float64(totalUsers)*100) / 100
		signupToActiveRate = retention30d
	}
	svodRev := monthlyRevenue - tvodRev
	if svodRev < 0 {
		svodRev = monthlyRevenue
	}
	topMarkets := make([]map[string]interface{}, 0, len(geoRows))
	for _, gr := range geoRows {
		topMarkets = append(topMarkets, map[string]interface{}{"market": gr.Country, "eventsOrUsers": gr.Views, "users": gr.Users, "views": gr.Views})
	}

	return map[string]interface{}{
		"timeframe":  tf,
		"totalUsers": totalUsers, "activeSubscribers": activeSubs, "totalContent": totalContent,
		"monthlyRevenue": monthlyRevenue, "arpu": arpu, "arppu": arppu,
		"dailyActiveUsers": dailyActiveUsers, "weeklyActiveUsers": weeklyActiveUsers, "monthlyActiveUsers": monthlyActiveUsers,
		"totalViews": totalViews, "monthlyViews": monthlyViews, "uniqueViews24h": uniqueViews24h, "totalWatchHoursToday": totalWatchHoursToday,
		"avgCompletionRate": avgCompletion, "concurrentStreams": concurrentStreams,
		"timeSeriesTrends": map[string]interface{}{"7d": trends7d, "30d": trends30d, "90d": trends90d, "12m": trends12m},
		"deviceBreakdown":  devRows, "topContent": topContent,
		"revenueAttribution":  map[string]interface{}{"monthly": map[string]interface{}{"svod": math.Round(svodRev*100) / 100, "tvod": math.Round(tvodRev*100) / 100, "ads": math.Round(adsRev*100) / 100, "total": math.Round((svodRev+tvodRev+adsRev)*100) / 100}},
		"subscriptionMetrics": map[string]interface{}{"churnRate": churnRate, "cancelled": cancelledSubs, "expired": expiredSubs, "active": activeSubs},
		"paymentMetrics":      map[string]interface{}{"successRate": successRate, "totalCollected": math.Round(totalCollected*100) / 100, "successful": successPayments, "success": successPayments, "failed": failedPayments, "pending": pendingPayments, "refunded": refundedPayments, "refundAmount": refundAmount, "failureReasons": failureReasons, "total": totalPayments},
		"funnelMetrics":       map[string]interface{}{"visitors": totalUsers, "registered": totalUsers, "subscribed": activeSubs, "activeViewers": returningUsers30d, "payingUsers": payingUsers, "signupToPaidRate": signupToPaid, "signupToActiveRate": signupToActiveRate},
		"geoMetrics":          map[string]interface{}{"topCountries": geoRows, "topMarkets": topMarkets},
		"engagementMetrics":   map[string]interface{}{"retentionRate30d": retention30d, "returningUsers30d": returningUsers30d, "avgSessionDurationMinutes": avgSessionMinutes, "bufferRatioPercentage": 0.0},
		"contentEngagement":   map[string]interface{}{"totalViews": totalViews, "uniqueViews24h": uniqueViews24h, "avgCompletionRate": avgCompletion, "byContentType": byContentType},
	}, nil
}

// RecordAnalyticsEvent persists an analytics event asynchronously via the bounded dispatcher.
func (s *AnalyticsDomainService) RecordAnalyticsEvent(contentID int64, title, eventType string) {
	now := time.Now().UTC()
	if s.async != nil {
		s.async.Go("analytics.record_event", func(bg context.Context) {
			_ = s.repo.InsertAnalyticsEvent(bg, contentID, title, eventType, now)
		})
		return
	}
	_ = s.repo.InsertAnalyticsEvent(context.Background(), contentID, title, eventType, now)
}

// GetInvestorDashboard aggregates portfolio & featured project stats for investor portal screens.
func (s *AnalyticsDomainService) GetInvestorDashboard(ctx context.Context) (map[string]interface{}, error) {
	return s.repo.GetInvestorDashboard(ctx)
}
