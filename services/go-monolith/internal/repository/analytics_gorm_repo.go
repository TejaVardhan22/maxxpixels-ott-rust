package repository

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

const paymentEventTime = "COALESCE(paid_at,created_at)"

const netPaidINR = `CASE WHEN UPPER(COALESCE(currency,'INR')) = 'INR'
	THEN GREATEST(COALESCE(amount,0) - COALESCE(refunded_amount,0),0) ELSE 0 END`

type analyticsGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
}

// NewAnalyticsAdminGormRepository creates a GORM-backed AnalyticsAdminRepository.
func NewAnalyticsAdminGormRepository(db *gorm.DB, schema *SchemaHelper) repositories.AnalyticsAdminRepository {
	return &analyticsGormRepo{db: db, schema: schema}
}

func (r *analyticsGormRepo) CountTable(ctx context.Context, table string) int64 {
	var cnt int64
	r.db.WithContext(ctx).Table(table).Count(&cnt)
	return cnt
}

func (r *analyticsGormRepo) CountActiveSubscriptions(ctx context.Context) int64 {
	var activeSubs int64
	r.db.WithContext(ctx).Table("subscriptions").Where(r.schema.SubActiveWhere("")).Distinct("user_id").Count(&activeSubs)
	return activeSubs
}

func (r *analyticsGormRepo) SumMonthlyPaidRevenue(ctx context.Context, paidStatuses []string) float64 {
	var monthlyRevenue float64
	r.db.WithContext(ctx).Table("payments").Where("UPPER(COALESCE(status,'')) IN ? AND "+paymentEventTime+" >= NOW() - INTERVAL '30 days'", paidStatuses).Select("COALESCE(SUM(" + netPaidINR + "),0)").Scan(&monthlyRevenue)
	return math.Round(monthlyRevenue*100) / 100
}

func (r *analyticsGormRepo) CountActiveUsersSince(ctx context.Context, interval string) int64 {
	var cnt int64
	r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM (
		SELECT id AS user_id FROM users WHERE last_login_at >= NOW() - CAST(? AS INTERVAL)
		UNION SELECT user_id FROM watch_history WHERE user_id > 0 AND `+r.schema.WatchHistoryTimeExpr("")+` >= NOW() - CAST(? AS INTERVAL)
	) active_users`, interval, interval).Scan(&cnt)
	return cnt
}

func (r *analyticsGormRepo) SumContentViewCounts(ctx context.Context) int64 {
	var sum int64
	cols := r.schema.TableColumns("content_view_events")
	if cols["content_id"] && cols["event_type"] {
		r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(SUM(GREATEST(COALESCE(c.view_count,0), COALESCE(v.events,0))),0)
			FROM contents c
			LEFT JOIN (
				SELECT content_id, COUNT(*) AS events FROM content_view_events
				WHERE event_type IN ('playback','start') GROUP BY content_id
			) v ON v.content_id = c.id`).Scan(&sum)
		return sum
	}
	r.db.WithContext(ctx).Table("contents").Select("COALESCE(SUM(COALESCE(view_count,0)),0)").Scan(&sum)
	return sum
}

func (r *analyticsGormRepo) SumMonthlyContentViewCounts(ctx context.Context, start, end time.Time) int64 {
	var sum int64
	cols := r.schema.TableColumns("content_view_events")
	if !cols["content_id"] || !cols["created_at"] || !cols["event_type"] {
		return 0
	}
	r.db.WithContext(ctx).Table("content_view_events").
		Where("event_type IN ('playback','start') AND created_at >= ? AND created_at < ?", start, end).
		Count(&sum)
	return sum
}

// GetDailyTrends scans each source once for the entire reporting period.
// All metrics remain unrounded until the requested chart bucket is assembled.
func (r *analyticsGormRepo) GetDailyTrends(ctx context.Context, paidStatuses []string, start, end time.Time) (map[string]repositories.TrendPoint, error) {
	whTime := r.schema.WatchHistoryTimeExpr("")
	watchCols := r.schema.TableColumns("watch_history")
	seconds := []string{"0"}
	for _, col := range []string{"watched_seconds", "watched_duration_seconds", "position_seconds"} {
		if watchCols[col] {
			seconds = append(seconds, "COALESCE("+col+",0)")
		}
	}
	watchSeconds := "GREATEST(" + strings.Join(seconds, ",") + ")"
	// Timestamp columns are interpreted consistently in UTC, including
	// historical timestamp-without-time-zone columns (DB session timezone UTC).
	day := func(expr string) string {
		return "TO_CHAR(CAST(" + expr + " AS timestamptz) AT TIME ZONE 'UTC', 'YYYY-MM-DD')"
	}
	type dailyRow struct {
		Day        string
		Revenue    float64
		Users      int64
		Streams    int64
		WatchHours float64
	}
	rows := make([]dailyRow, 0)
	query := `SELECT day, SUM(revenue) AS revenue, SUM(users)::bigint AS users,
		SUM(streams)::bigint AS streams, SUM(watch_hours) AS watch_hours FROM (
		SELECT ` + day(paymentEventTime) + ` AS day, COALESCE(SUM(` + netPaidINR + `),0) AS revenue,
			0::bigint AS users, 0::bigint AS streams, 0::numeric AS watch_hours
		FROM payments WHERE UPPER(COALESCE(status,'')) IN ? AND ` + paymentEventTime + ` >= ? AND ` + paymentEventTime + ` < ? GROUP BY 1
		UNION ALL SELECT ` + day("created_at") + `, 0, COUNT(*), 0, 0
		FROM users WHERE created_at >= ? AND created_at < ? GROUP BY 1
		UNION ALL SELECT ` + day("started_at") + `, 0, 0, COUNT(*), 0
		FROM playback_sessions WHERE started_at >= ? AND started_at < ? GROUP BY 1
		UNION ALL SELECT ` + day(whTime) + `, 0, 0, 0,
		COALESCE(SUM(` + watchSeconds + `),0)/3600.0
		FROM watch_history WHERE ` + whTime + ` >= ? AND ` + whTime + ` < ? GROUP BY 1
	) daily GROUP BY day ORDER BY day`
	if err := r.db.WithContext(ctx).Raw(query, paidStatuses, start, end, start, end, start, end, start, end).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]repositories.TrendPoint, len(rows))
	for _, row := range rows {
		out[row.Day] = repositories.TrendPoint{Revenue: row.Revenue, Users: row.Users, Streams: row.Streams, WatchHours: row.WatchHours}
	}
	return out, nil
}

func (r *analyticsGormRepo) GetDeviceBreakdown(ctx context.Context) []repositories.DeviceBreakdownItem {
	devCols := r.schema.TableColumns("devices")
	devExpr := "'UNKNOWN'"
	switch {
	case devCols["platform"] && devCols["device_type"]:
		devExpr = "UPPER(COALESCE(NULLIF(TRIM(platform),''), NULLIF(TRIM(device_type),''), 'UNKNOWN'))"
	case devCols["platform"]:
		devExpr = "UPPER(COALESCE(NULLIF(TRIM(platform),''), 'UNKNOWN'))"
	case devCols["device_type"]:
		devExpr = "UPPER(COALESCE(NULLIF(TRIM(device_type),''), 'UNKNOWN'))"
	}

	type rawRow struct {
		Platform string `gorm:"column:platform"`
		Count    int64  `gorm:"column:count"`
	}
	raw := make([]rawRow, 0)
	_ = r.db.WithContext(ctx).Raw(`
		SELECT platform, SUM(cnt)::bigint AS count FROM (
			SELECT ` + devExpr + ` AS platform, COUNT(*) AS cnt FROM devices GROUP BY 1
			UNION ALL
			SELECT UPPER(COALESCE(NULLIF(TRIM(device_type),''), 'WEB')) AS platform, COUNT(*) AS cnt FROM playback_sessions GROUP BY 1
		) t
		GROUP BY platform
		ORDER BY count DESC
		LIMIT 6
	`).Scan(&raw).Error

	var total int64
	for _, row := range raw {
		total += row.Count
	}
	out := make([]repositories.DeviceBreakdownItem, 0, len(raw))
	for _, row := range raw {
		if row.Count <= 0 {
			continue
		}
		pct := 0.0
		if total > 0 {
			pct = math.Round(float64(row.Count)*10000.0/float64(total)) / 100.0
		}
		out = append(out, repositories.DeviceBreakdownItem{
			Platform:       row.Platform,
			Device:         row.Platform,
			Count:          row.Count,
			Percentage:     pct,
			ActiveSessions: row.Count,
		})
	}
	return out
}

func (r *analyticsGormRepo) GetDashboardTopContent(ctx context.Context) []repositories.TopContentItem {
	topContent := make([]repositories.TopContentItem, 0)
	r.db.WithContext(ctx).Raw(`
		SELECT c.id, c.title, COALESCE(c.content_type,'MOVIE') as content_type,
		       COALESCE(c.view_count,0) as total_views,
		       GREATEST(
		           COALESCE((SELECT SUM(GREATEST(COALESCE(wh.watched_seconds,0), COALESCE(wh.watched_duration_seconds,0), COALESCE(wh.position_seconds,0)))/3600.0 FROM watch_history wh WHERE wh.content_id=c.id), 0),
		           COALESCE((SELECT SUM(COALESCE(ps.current_position_seconds,0))/3600.0 FROM playback_sessions ps WHERE ps.content_id=c.id), 0)
		       )::float as watch_hours,
		       COALESCE((SELECT SUM(COALESCE(cp.amount_paid, cp.price, 0)) FROM content_purchases cp WHERE cp.content_id=c.id AND UPPER(COALESCE(cp.status,'ACTIVE')) IN ('ACTIVE','COMPLETED','PAID','SUCCESS')), 0)::float as total_revenue,
		       COALESCE(c.age_rating, 'U/A 13+') as rating
		FROM contents c ORDER BY c.view_count DESC NULLS LAST, c.id DESC LIMIT 6`).Scan(&topContent)
	return topContent
}

func (r *analyticsGormRepo) GetAnalyticsTopContent(ctx context.Context) []repositories.TopContentItem {
	topContent := make([]repositories.TopContentItem, 0)
	r.db.WithContext(ctx).Raw(`
		SELECT c.id, c.title, COALESCE(c.content_type,'MOVIE') as content_type,
		       COALESCE(c.view_count,0) as total_views,
		       GREATEST(COALESCE((SELECT COUNT(DISTINCT COALESCE(NULLIF(wh.user_id::text,'0'), NULLIF(wh.profile_id::text,'0'), 'wh-'||wh.id::text)) FROM watch_history wh WHERE wh.content_id=c.id),0), 0) as unique_views,
		       ROUND(GREATEST(
		           COALESCE((SELECT SUM(GREATEST(COALESCE(wh.watched_seconds,0),COALESCE(wh.watched_duration_seconds,0),COALESCE(wh.position_seconds,0)))/3600.0 FROM watch_history wh WHERE wh.content_id=c.id),0),
		           COALESCE((SELECT SUM(COALESCE(ps.current_position_seconds,0))/3600.0 FROM playback_sessions ps WHERE ps.content_id=c.id),0)
		       )::numeric, 2)::float as watch_hours,
		       COALESCE((SELECT SUM(COALESCE(cp.amount_paid, cp.price, 0)) FROM content_purchases cp WHERE cp.content_id=c.id AND UPPER(COALESCE(cp.status,'ACTIVE')) IN ('ACTIVE','COMPLETED','PAID','SUCCESS')), 0)::float as total_revenue,
		       (UPPER(COALESCE(c.access_type,'')) = 'AVOD') as ads_eligible
		FROM contents c ORDER BY c.view_count DESC NULLS LAST LIMIT 10`).Scan(&topContent)
	return topContent
}

func (r *analyticsGormRepo) GetPaymentWindowStats(ctx context.Context, paidStatuses []string) (totalPayments, successPayments, failedPayments int64, totalCollected float64) {
	var metrics repositories.DashboardLiveMetrics
	r.db.WithContext(ctx).Raw(`SELECT COUNT(*) AS payment_count,
		COUNT(*) FILTER (WHERE UPPER(status) IN ?) AS successful,
		COUNT(*) FILTER (WHERE UPPER(status) IN ('FAILED','FAILURE','ERROR')) AS failed,
		COALESCE(SUM(`+netPaidINR+`) FILTER (WHERE UPPER(status) IN ?),0) AS monthly_revenue
		FROM payments WHERE `+paymentEventTime+` >= NOW() - INTERVAL '30 days'`, paidStatuses, paidStatuses).Scan(&metrics)
	return metrics.PaymentCount, metrics.Successful, metrics.Failed, metrics.MonthlyRevenue
}

func (r *analyticsGormRepo) CountSubscriptionsByStatus(ctx context.Context, status string) int64 {
	var cnt int64
	r.db.WithContext(ctx).Table("subscriptions s").Where(r.schema.SubEffectiveStatus("s")+" = ?", status).Count(&cnt)
	return cnt
}

func (r *analyticsGormRepo) CountReturningUsers30d(ctx context.Context) int64 {
	whTime := r.schema.WatchHistoryTimeExpr("")
	sources := `SELECT user_id, (` + whTime + ` AT TIME ZONE 'UTC')::date AS view_day FROM watch_history
		WHERE user_id > 0 AND ` + whTime + ` >= NOW() - INTERVAL '30 days'`
	if r.schema.TableColumns("content_view_events")["viewer_key"] {
		sources += ` UNION ALL SELECT user_id, (created_at AT TIME ZONE 'UTC')::date FROM content_view_events
			WHERE event_type = 'playback' AND user_id > 0 AND created_at >= NOW() - INTERVAL '30 days'`
	}
	var cnt int64
	r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM (
		SELECT user_id FROM (` + sources + `) viewer_days GROUP BY user_id HAVING COUNT(DISTINCT view_day) > 1
	) returning_users`).Scan(&cnt)
	return cnt
}

func (r *analyticsGormRepo) CountPendingContentApprovals(ctx context.Context) int64 {
	var cnt int64
	r.db.WithContext(ctx).Table("contents").Where("UPPER(COALESCE(status,'')) IN ('PENDING','REVIEW','DRAFT')").Count(&cnt)
	return cnt
}

func (r *analyticsGormRepo) CountConcurrentStreams(ctx context.Context) int64 {
	var cnt int64
	r.db.WithContext(ctx).Table("playback_sessions").
		Where(r.activePlaybackWhere("")).
		Count(&cnt)
	return cnt
}

func (r *analyticsGormRepo) playbackHeartbeat(prefix string) string {
	columns := r.schema.TableColumns("playback_sessions")
	parts := []string{prefix + "started_at"}
	for _, col := range []string{"last_heartbeat", "last_heartbeat_at"} {
		if columns[col] {
			parts = append(parts, prefix+col)
		}
	}
	return "GREATEST(" + strings.Join(parts, ",") + ")"
}

func (r *analyticsGormRepo) activePlaybackWhere(prefix string) string {
	where := "UPPER(" + prefix + "status) = 'ACTIVE' AND " + r.playbackHeartbeat(prefix) + " >= NOW() - INTERVAL '3 minutes'"
	if r.schema.TableColumns("playback_sessions")["is_active"] {
		where += " AND COALESCE(" + prefix + "is_active, true)"
	}
	return where
}

func (r *analyticsGormRepo) CountUniqueViews24h(ctx context.Context) int64 {
	var cnt int64
	r.db.WithContext(ctx).Raw(r.uniqueViewers24hSQL()).Scan(&cnt)
	return cnt
}

func (r *analyticsGormRepo) uniqueViewers24hSQL() string {
	legacy := `SELECT 'user:' || user_id::text FROM watch_history WHERE user_id > 0 AND ` +
		r.schema.WatchHistoryTimeExpr("") + ` >= NOW() - INTERVAL '24 hours'`
	if !r.schema.TableColumns("content_view_events")["viewer_key"] {
		return `SELECT COUNT(*) FROM (SELECT DISTINCT * FROM (` + legacy + `) legacy) viewers`
	}
	return `SELECT COUNT(*) FROM (` + legacy + ` UNION
		SELECT CASE WHEN user_id > 0 THEN 'user:' || user_id::text ELSE 'viewer:' || viewer_key END
		FROM content_view_events WHERE event_type = 'playback' AND created_at >= NOW() - INTERVAL '24 hours'
	) viewers`
}

func (r *analyticsGormRepo) ReadDashboardLive(ctx context.Context) (repositories.DashboardLiveMetrics, error) {
	var metrics repositories.DashboardLiveMetrics
	autopay := "0"
	if r.schema.TableColumns("payments")["billing_type"] {
		autopay = `COUNT(*) FILTER (WHERE billing_type = 'AUTOPAY_RENEWAL' AND UPPER(status) IN ('SUCCESS','CAPTURED','PAID','COMPLETED'))`
	}
	lastPaymentChange := "NULL::timestamptz"
	if r.schema.TableColumns("dashboard_events")["applied_at"] {
		lastPaymentChange = `(SELECT applied_at FROM dashboard_events WHERE kind = 'payment.changed' AND applied_at IS NOT NULL ORDER BY applied_at DESC LIMIT 1)`
	}
	db := r.db.WithContext(ctx).Clauses(dbresolver.Write)
	err := db.Raw(`
		SELECT (SELECT COALESCE(SUM(view_count),0) FROM contents) AS total_views,
		       (` + r.uniqueViewers24hSQL() + `) AS unique_views24h,
		       (SELECT COUNT(*) FROM playback_sessions WHERE ` + r.activePlaybackWhere("") + `) AS concurrent_streams,
		       COUNT(*) AS payment_count,
		       COUNT(*) FILTER (WHERE UPPER(status) IN ('SUCCESS','CAPTURED','PAID','COMPLETED')) AS successful,
		       COUNT(*) FILTER (WHERE UPPER(status) IN ('FAILED','FAILURE','ERROR')) AS failed,
		       COALESCE(SUM(` + netPaidINR + `) FILTER (WHERE UPPER(status) IN ('SUCCESS','CAPTURED','PAID','COMPLETED')),0) AS monthly_revenue,
		       ` + autopay + ` AS autopay_renewals, ` + lastPaymentChange + ` AS last_payment_change
		FROM payments WHERE ` + paymentEventTime + ` >= NOW() - INTERVAL '30 days'`).Scan(&metrics).Error
	if err != nil {
		return metrics, err
	}
	err = db.Raw(`SELECT id, title, COALESCE(content_type,'MOVIE') AS content_type,
		COALESCE(view_count,0) AS total_views, COALESCE(age_rating,'') AS rating
		FROM contents ORDER BY view_count DESC NULLS LAST, id DESC LIMIT 6`).Scan(&metrics.TopViews).Error
	return metrics, err
}

func (r *analyticsGormRepo) SumWatchHours24h(ctx context.Context) float64 {
	whTime := r.schema.WatchHistoryTimeExpr("")
	var total float64
	r.db.WithContext(ctx).Raw("SELECT COALESCE(SUM(GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0))),0)/3600.0 FROM watch_history WHERE " + whTime + " >= NOW() - INTERVAL '24 hours'").Scan(&total)
	return math.Round(total*100) / 100
}

func (r *analyticsGormRepo) AvgWatchCompletion(ctx context.Context) float64 {
	var avg float64
	r.db.WithContext(ctx).Raw("SELECT COALESCE(AVG(LEAST(100, GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0)) * 100.0 / NULLIF(COALESCE(NULLIF(duration_seconds,0), total_duration_seconds), 0))), 0) FROM watch_history WHERE COALESCE(NULLIF(duration_seconds,0), total_duration_seconds, 0) > 0").Scan(&avg)
	return math.Round(avg*100) / 100
}

func (r *analyticsGormRepo) GetWeeklyWatchDay(ctx context.Context, dayStart, dayEnd time.Time) (hours float64, streams int64) {
	whTime := r.schema.WatchHistoryTimeExpr("")
	r.db.WithContext(ctx).Raw("SELECT COALESCE(SUM(GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0))),0)/3600.0 FROM watch_history WHERE "+whTime+" >= ? AND "+whTime+" < ?", dayStart, dayEnd).Scan(&hours)
	r.db.WithContext(ctx).Table("playback_sessions").Where("started_at >= ? AND started_at < ?", dayStart, dayEnd).Count(&streams)
	return math.Round(hours*100) / 100, streams
}

func (r *analyticsGormRepo) ListLiveStreams(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	if r.db == nil {
		return []map[string]interface{}{}, nil
	}
	psCols := r.schema.TableColumns("playback_sessions")
	heartbeat := r.playbackHeartbeat("ps.")
	selectCols := "ps.id, ps.user_id, ps.content_id, COALESCE(ps.session_id,'') as session_id, COALESCE(ps.current_position_seconds,0) as current_position_seconds, COALESCE(ps.total_duration_seconds,0) as total_duration_seconds, COALESCE(c.title,'') as title, COALESCE(u.full_name, u.email, '') as user_name, COALESCE(u.email,'') as user_email, COALESCE(ps.device_type,'WEB') as device_type, COALESCE(ps.status,'') as status, ps.started_at, " + heartbeat + " AS last_heartbeat"
	if psCols["quality"] {
		selectCols += ", COALESCE(ps.quality,'Auto') as quality"
	}
	if psCols["device_name"] {
		selectCols += ", COALESCE(ps.device_name, ps.device_type, 'WEB') as device_name"
	}
	streams := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("playback_sessions ps").
		Select(selectCols).
		Joins("LEFT JOIN contents c ON c.id = ps.content_id").
		Joins("LEFT JOIN users u ON u.id = ps.user_id").
		Where(r.activePlaybackWhere("ps.")).
		Order("ps.started_at DESC").Limit(limit).Find(&streams).Error
	for i := range streams {
		streams[i] = NormalizeRow(streams[i])
		if _, ok := streams[i]["quality"]; !ok {
			streams[i]["quality"] = "Auto"
		}
		if _, ok := streams[i]["deviceName"]; !ok {
			streams[i]["deviceName"] = streams[i]["deviceType"]
		}
	}
	return streams, err
}

func (r *analyticsGormRepo) ListGeoRows(ctx context.Context, withUserFallback bool) []repositories.GeoStatItem {
	geoRows := make([]repositories.GeoStatItem, 0)
	r.db.WithContext(ctx).Raw(`
		SELECT country, COUNT(DISTINCT user_id) as users, COUNT(*) as views FROM (
			SELECT wh.user_id,
				CASE
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+91%' OR COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '91%' OR COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '0%' THEN 'India'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+1%' THEN 'United States'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+44%' THEN 'United Kingdom'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+971%' THEN 'UAE'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+61%' THEN 'Australia'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+65%' THEN 'Singapore'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') LIKE '+81%' THEN 'Japan'
					WHEN COALESCE(NULLIF(u.phone,''), u.phone_number, '') = '' THEN 'Unknown'
					ELSE 'Other'
				END as country
			FROM watch_history wh LEFT JOIN users u ON u.id = wh.user_id
		) t GROUP BY country ORDER BY views DESC LIMIT 10`).Scan(&geoRows)
	if withUserFallback && len(geoRows) == 0 {
		r.db.WithContext(ctx).Raw(`
			SELECT CASE
				WHEN COALESCE(NULLIF(phone,''), phone_number, '') LIKE '+91%' OR COALESCE(NULLIF(phone,''), phone_number, '') LIKE '91%' OR COALESCE(NULLIF(phone,''), phone_number, '') LIKE '0%' THEN 'India'
				WHEN COALESCE(NULLIF(phone,''), phone_number, '') LIKE '+1%' THEN 'United States'
				WHEN COALESCE(NULLIF(phone,''), phone_number, '') = '' THEN 'Unknown'
				ELSE 'Other' END as country, COUNT(*) as users, 0 as views
			FROM users GROUP BY country ORDER BY users DESC LIMIT 10`).Scan(&geoRows)
	}
	return geoRows
}

func (r *analyticsGormRepo) GetDatabaseSizeBytes(ctx context.Context) int64 {
	var dbSizeBytes int64
	r.db.WithContext(ctx).Raw("SELECT pg_database_size(current_database())").Scan(&dbSizeBytes)
	return dbSizeBytes
}

func (r *analyticsGormRepo) CheckDBHealth(ctx context.Context) bool {
	return r.db.WithContext(ctx).Exec("SELECT 1").Error == nil
}

func (r *analyticsGormRepo) SumTVODMonthlyRevenue(ctx context.Context) float64 {
	var tvodRev float64
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(COALESCE(cp.amount_paid, cp.price, 0)), 0)
		FROM content_purchases cp
		WHERE UPPER(COALESCE(cp.status,'ACTIVE')) IN ('ACTIVE','COMPLETED','PAID','SUCCESS')
		  AND cp.purchased_at >= NOW() - INTERVAL '30 days'
	`).Scan(&tvodRev)
	return tvodRev
}

func (r *analyticsGormRepo) SumAdsMonthlyRevenue(ctx context.Context) float64 {
	var adsRev float64
	r.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(COALESCE(revenue_paise, 0)), 0) / 100.0 FROM ad_events WHERE created_at >= NOW() - INTERVAL '30 days'`).Scan(&adsRev)
	return adsRev
}

func (r *analyticsGormRepo) CountDistinctPayingUsers(ctx context.Context, paidStatuses []string) int64 {
	var cnt int64
	r.db.WithContext(ctx).Table("payments").Where("UPPER(COALESCE(status,'')) IN ?", paidStatuses).Distinct("user_id").Count(&cnt)
	return cnt
}

func (r *analyticsGormRepo) ListClientPlatformViews(ctx context.Context) ([]map[string]interface{}, error) {
	clientRows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT UPPER(COALESCE(NULLIF(device_type,''), 'WEB')) AS client,
		       COUNT(*) AS total_views,
		       COUNT(*) FILTER (WHERE started_at >= NOW() - INTERVAL '24 hours') AS views_24h,
		       COUNT(*) FILTER (WHERE UPPER(COALESCE(status,'')) = 'ACTIVE' AND COALESCE(last_heartbeat, started_at) >= NOW() - INTERVAL '5 minutes') AS active_streams
		FROM playback_sessions
		GROUP BY 1
		ORDER BY total_views DESC
	`).Scan(&clientRows).Error
	for i := range clientRows {
		clientRows[i] = NormalizeRow(clientRows[i])
	}
	return clientRows, err
}

func (r *analyticsGormRepo) InsertAnalyticsEvent(ctx context.Context, contentID int64, title, eventType string, now time.Time) error {
	if r.db == nil {
		return nil
	}
	return r.db.WithContext(ctx).Exec("INSERT INTO analytics_events(content_id,content_title,event_type,created_at) VALUES (?,?,?,?)", contentID, title, eventType, now).Error
}

func (r *analyticsGormRepo) GetInvestorDashboard(ctx context.Context) (map[string]interface{}, error) {
	if r.db == nil {
		return map[string]interface{}{
			"total_investment": 0, "expected_returns": 0,
			"active_projects": 0, "total_investors": 0,
			"projects": []map[string]interface{}{},
		}, nil
	}
	var totalInvestors int64
	_ = r.db.WithContext(ctx).Table("producer_profiles").Count(&totalInvestors).Error
	var rows []map[string]interface{}
	_ = r.db.WithContext(ctx).Table("contents").
		Select("id, COALESCE(title,'') as title, COALESCE(poster_url,'') as poster_url, COALESCE(view_count,0) as view_count").
		Where("UPPER(COALESCE(status,'PUBLISHED')) = 'PUBLISHED'").
		Order("is_featured DESC NULLS LAST, view_count DESC NULLS LAST, id DESC").
		Limit(20).Scan(&rows).Error
	projects := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		n := NormalizeRow(row)
		views := ToInt64(n["viewCount"])
		target := float64(500000)
		collected := float64(views * 5)
		if collected > target {
			collected = target
		}
		pct := int64((collected / target) * 100)
		projects = append(projects, map[string]interface{}{
			"id":                  n["id"],
			"title":               n["title"],
			"target_amount":       target,
			"collected_amount":    collected,
			"progress_percentage": pct,
			"roi":                 "12% - 18% Est.",
			"poster_url":          n["posterUrl"],
		})
	}
	var totalRevenue float64
	_ = r.db.WithContext(ctx).Table("payments").Select("COALESCE(SUM(COALESCE(amount,0)),0)").Where("UPPER(COALESCE(status,'')) IN ('PAID','CAPTURED','SUCCESS','COMPLETED')").Scan(&totalRevenue).Error
	return map[string]interface{}{
		"total_investment": totalRevenue,
		"expected_returns": totalRevenue * 1.15,
		"active_projects":  len(projects),
		"total_investors":  totalInvestors,
		"projects":         projects,
	}, nil
}

func (r *analyticsGormRepo) GetExtraAnalyticsStats(ctx context.Context) (refunded int64, refundAmount float64, pendingPayments int64, failureReasons []map[string]interface{}, avgSessionMinutes float64, byContentType []map[string]interface{}) {
	failureReasons = []map[string]interface{}{}
	byContentType = []map[string]interface{}{}
	if r.db == nil {
		return
	}
	var refAgg struct {
		Cnt int64
		Amt float64
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) as cnt,
		       COALESCE(SUM(COALESCE(NULLIF(refunded_amount,0), amount, 0)), 0) as amt
		FROM payments
		WHERE UPPER(COALESCE(status,'')) IN ('REFUNDED','REFUND')
	`).Scan(&refAgg).Error
	refunded = refAgg.Cnt
	refundAmount = math.Round(refAgg.Amt*100) / 100

	_ = r.db.WithContext(ctx).Table("payments").
		Where("UPPER(COALESCE(status,'')) IN ('PENDING','CREATED','INITIATED')").
		Count(&pendingPayments).Error

	payCols := r.schema.TableColumns("payments")
	if payCols["failure_reason"] || payCols["error_description"] || len(payCols) == 0 {
		reasonExpr := "COALESCE(NULLIF(TRIM(failure_reason),''), NULLIF(TRIM(error_description),''), 'Payment failed')"
		if !payCols["failure_reason"] && payCols["error_description"] {
			reasonExpr = "COALESCE(NULLIF(TRIM(error_description),''), 'Payment failed')"
		}
		var frRows []struct {
			Reason string
			Cnt    int64
		}
		if err := r.db.WithContext(ctx).Raw(
			"SELECT " + reasonExpr + " as reason, COUNT(*) as cnt FROM payments WHERE UPPER(COALESCE(status,'')) IN ('FAILED','ERROR') GROUP BY 1 ORDER BY cnt DESC LIMIT 5",
		).Scan(&frRows).Error; err == nil {
			for _, row := range frRows {
				failureReasons = append(failureReasons, map[string]interface{}{
					"reason": row.Reason,
					"count":  row.Cnt,
				})
			}
		}
	}

	var avgSecs float64
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(AVG(GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0))), 0)
		FROM watch_history
		WHERE GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0)) > 0
	`).Scan(&avgSecs).Error
	if avgSecs == 0 {
		_ = r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(AVG(COALESCE(current_position_seconds,0)), 0)
			FROM playback_sessions
			WHERE COALESCE(current_position_seconds,0) > 0
		`).Scan(&avgSecs).Error
	}
	avgSessionMinutes = math.Round((avgSecs/60.0)*10) / 10

	var ctRows []struct {
		ContentType string
		Views       int64
		Titles      int64
	}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT UPPER(COALESCE(NULLIF(TRIM(content_type),''), 'MOVIE')) as content_type,
		       COALESCE(SUM(COALESCE(view_count,0)), 0) as views,
		       COUNT(*) as titles
		FROM contents
		GROUP BY 1
		ORDER BY views DESC
	`).Scan(&ctRows).Error; err == nil {
		for _, row := range ctRows {
			byContentType = append(byContentType, map[string]interface{}{
				"contentType": row.ContentType,
				"views":       row.Views,
				"titles":      row.Titles,
			})
		}
	}
	return
}
