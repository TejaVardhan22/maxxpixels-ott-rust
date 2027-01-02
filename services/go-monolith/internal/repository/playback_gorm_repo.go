package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type playbackGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
}

// NewPlaybackAdminGormRepository creates a GORM-backed PlaybackAdminRepository.
func NewPlaybackAdminGormRepository(db *gorm.DB, schema *SchemaHelper) repositories.PlaybackAdminRepository {
	return &playbackGormRepo{db: db, schema: schema}
}

func (r *playbackGormRepo) GetContentForPlayback(ctx context.Context, contentID int64) (map[string]interface{}, error) {
	if r.db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	var content map[string]interface{}
	if err := r.db.WithContext(ctx).Table("contents").Where("id=?", contentID).Take(&content).Error; err != nil {
		return nil, err
	}
	return content, nil
}

func (r *playbackGormRepo) GetContentBySlug(ctx context.Context, slug string) (map[string]interface{}, error) {
	var content map[string]interface{}
	if err := r.db.WithContext(ctx).Table("contents").Where("LOWER(slug) = LOWER(?)", slug).Take(&content).Error; err != nil {
		return nil, err
	}
	return content, nil
}

func (r *playbackGormRepo) GetEpisodeForPlayback(ctx context.Context, contentID, episodeID int64) (map[string]interface{}, error) {
	var ep map[string]interface{}
	if err := r.db.WithContext(ctx).Table("episodes e").Select("e.*").
		Joins("JOIN seasons s ON s.id = e.season_id").
		Joins("LEFT JOIN series sr ON sr.id = s.series_id").
		Where("e.id = ? AND COALESCE(sr.content_id, s.series_id) = ?", episodeID, contentID).
		Where("UPPER(COALESCE(NULLIF(to_jsonb(e)->>'status', ''), 'PUBLISHED')) = 'PUBLISHED'").
		Take(&ep).Error; err != nil {
		return nil, err
	}
	return ep, nil
}

func (r *playbackGormRepo) GetMoviePlaybackRow(ctx context.Context, contentID int64) (map[string]interface{}, error) {
	var mvRow map[string]interface{}
	if err := r.db.WithContext(ctx).Table("movies").Where("content_id = ? OR (content_id IS NULL AND id = ?)", contentID, contentID).Take(&mvRow).Error; err != nil {
		return nil, err
	}
	return mvRow, nil
}

func (r *playbackGormRepo) IsAdminUser(ctx context.Context, userID int64) bool {
	var adminCnt int64
	r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=? AND UPPER(r.name) IN ('ADMIN','ROLE_ADMIN','SUPER_ADMIN','ROLE_SUPER_ADMIN')", userID).Scan(&adminCnt)
	return adminCnt > 0
}

const rentalStatus = "UPPER(BTRIM(COALESCE(cp.status,'ACTIVE')))"
const rentalExpiry = "COALESCE(cp.expires_at, cp.valid_until)"
const activeRentalCondition = rentalStatus + " IN ('ACTIVE','PAID','CAPTURED','COMPLETED','SUCCESS') AND (" +
	rentalExpiry + " > NOW() OR (" + rentalExpiry + " IS NULL AND " + rentalStatus + " = 'ACTIVE'))"

// An episode purchase never implies a whole-series entitlement. The JSON
// lookup allows legacy databases to continue reading whole-title rentals
// until the Goose migration is applied.
const wholeRentalScope = "(to_jsonb(cp)->>'episode_id') IS NULL"

func findActiveTVODRental(db *gorm.DB, userID, contentID int64, episodeIDs ...int64) (bool, *time.Time, error) {
	scope := wholeRentalScope
	args := []interface{}{userID, contentID}
	if len(episodeIDs) > 0 && episodeIDs[0] > 0 {
		scope = "(" + wholeRentalScope + " OR (to_jsonb(cp)->>'episode_id')::bigint = ?)"
		args = append(args, episodeIDs[0])
	}
	var rental struct{ ExpiresAt *time.Time }
	result := db.Table("content_purchases cp").Select(rentalExpiry+" AS expires_at").
		Where("cp.user_id = ? AND cp.content_id = ? AND "+activeRentalCondition+" AND "+scope, args...).
		Order(rentalExpiry + " DESC NULLS FIRST").Limit(1).Scan(&rental)
	return result.RowsAffected > 0, rental.ExpiresAt, result.Error
}

func (r *playbackGormRepo) HasActiveTVODPurchase(ctx context.Context, userID, contentID int64) (bool, error) {
	active, _, err := findActiveTVODRental(r.db.WithContext(ctx), userID, contentID)
	return active, err
}

func (r *playbackGormRepo) HasActiveEpisodeTVODPurchase(ctx context.Context, userID, contentID, episodeID int64) (bool, error) {
	active, _, err := findActiveTVODRental(r.db.WithContext(ctx), userID, contentID, episodeID)
	return active, err
}

func (r *playbackGormRepo) LookupActiveSubscription(ctx context.Context, userID int64) (map[string]interface{}, error) {
	return lookupActiveSubscription(ctx, r.db, r.schema, userID)
}

func (r *playbackGormRepo) ResolveDefaultProfileID(ctx context.Context, userID int64) int64 {
	if userID <= 0 {
		return 0
	}
	var pid int64
	r.db.WithContext(ctx).Table("profiles").Select("id").Where("user_id = ?", userID).Order("is_default DESC, id ASC").Limit(1).Scan(&pid)
	return pid
}

func (r *playbackGormRepo) CreatePlaybackSession(ctx context.Context, row map[string]interface{}) error {
	clean := r.schema.FilterColumns("playback_sessions", row)
	if len(clean) == 0 {
		return fmt.Errorf("playback session columns unavailable")
	}
	return r.db.WithContext(ctx).Table("playback_sessions").Create(clean).Error
}

func (r *playbackGormRepo) ReservePlaybackSession(ctx context.Context, userID int64, deviceID string, maxStreams int, row map[string]interface{}, now time.Time) (int64, string, error) {
	var active int64
	var sessionID string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user struct{ ID int64 }
		if err := tx.Table("users").Select("id").Where("id = ?", userID).
			Clauses(clause.Locking{Strength: "UPDATE"}).Take(&user).Error; err != nil {
			return err
		}
		repo := playbackGormRepo{db: tx, schema: r.schema}
		activeSessions := tx.Table("playback_sessions").Where("user_id = ? AND UPPER(COALESCE(status,'')) = 'ACTIVE' AND COALESCE(is_active, true)", userID)
		if err := activeSessions.Session(&gorm.Session{}).
			Where("COALESCE(last_heartbeat, last_heartbeat_at, started_at) < ?", now.Add(-3*time.Minute)).
			Updates(map[string]interface{}{"status": "STOPPED", "is_active": false}).Error; err != nil {
			return err
		}
		if maxStreams > 0 {
			var err error
			active, err = repo.CountActivePlaybackSessions(ctx, userID, deviceID, 3*time.Minute)
			if err != nil || active >= int64(maxStreams) {
				return err
			}
		}
		if deviceID != "" {
			// The initial authorization and stitched manifest can request the same playback.
			// Keep one session so each response and the client's heartbeat share its lifetime.
			if err := activeSessions.Session(&gorm.Session{}).Select("session_id").
				Where("device_id = ? AND content_id = ? AND COALESCE(episode_id, 0) = ?", deviceID, row["content_id"], ToInt64(row["episode_id"])).
				Order("started_at DESC").Limit(1).Scan(&sessionID).Error; err != nil {
				return err
			}
			if sessionID != "" {
				return nil
			}
		}
		if err := repo.DeactivateDevicePlaybackSessions(ctx, userID, deviceID, now); err != nil {
			return err
		}
		if err := repo.CreatePlaybackSession(ctx, row); err != nil {
			return err
		}
		sessionID, _ = row["session_id"].(string)
		return nil
	})
	return active, sessionID, err
}

func (r *playbackGormRepo) UpdatePlaybackSession(ctx context.Context, userID int64, sessionTok string, updates map[string]interface{}) (int64, error) {
	if r.db == nil || sessionTok == "" {
		return 0, gorm.ErrRecordNotFound
	}
	clean := r.schema.FilterColumns("playback_sessions", updates)
	if len(clean) == 0 {
		return 0, fmt.Errorf("playback session columns unavailable")
	}
	query := r.db.WithContext(ctx).Table("playback_sessions").
		Where("(session_id = ? OR session_token = ?) AND COALESCE(user_id, 0) = ?", sessionTok, sessionTok, userID)
	if clean["status"] == "ACTIVE" {
		query = query.Where("UPPER(COALESCE(status,'')) = 'ACTIVE' AND COALESCE(is_active, true)")
	}
	result := query.Updates(clean)
	if result.Error != nil {
		return 0, result.Error
	}
	if result.RowsAffected == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	var contentID int64
	if err := r.db.WithContext(ctx).Table("playback_sessions").Select("content_id").
		Where("(session_id = ? OR session_token = ?) AND COALESCE(user_id, 0) = ?", sessionTok, sessionTok, userID).
		Limit(1).Scan(&contentID).Error; err != nil {
		return 0, err
	}
	return contentID, nil
}

func (r *playbackGormRepo) GetUserActivePlanLimits(ctx context.Context, userID int64) repositories.DevicePlanLimits {
	var plan repositories.DevicePlanLimits
	if r.db != nil && userID > 0 {
		r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(p.name,'AVOD') as name,
			       COALESCE(p.max_devices,5) as max_devices,
			       COALESCE(p.max_concurrent_streams,2) as max_concurrent_streams,
			       COALESCE(p.max_profiles,5) as max_profiles,
			       COALESCE(p.max_resolution,'HD') as max_resolution
			FROM subscriptions s JOIN plans p ON p.id=s.plan_id
			WHERE s.user_id=? AND `+r.schema.SubActiveWhere("s")+`
			ORDER BY s.id DESC LIMIT 1
		`, userID).Scan(&plan)
	}
	if plan.MaxDevices <= 0 {
		plan.Name = "AVOD"
		plan.MaxDevices = 1
		plan.MaxConcurrentStreams = 1
		plan.MaxProfiles = 1
		plan.MaxResolution = "HD"
	}
	if plan.MaxConcurrentStreams <= 0 {
		plan.MaxConcurrentStreams = 1
	}
	return plan
}

func (r *playbackGormRepo) IsUserDeviceRevoked(ctx context.Context, userID int64, deviceID string) bool {
	if r.db == nil || userID <= 0 || strings.TrimSpace(deviceID) == "" {
		return false
	}
	var cnt int64
	r.db.WithContext(ctx).Table("devices").
		Where("user_id = ? AND device_id = ? AND is_active = false", userID, strings.TrimSpace(deviceID)).
		Count(&cnt)
	return cnt > 0
}

func (r *playbackGormRepo) CountActivePlaybackSessions(ctx context.Context, userID int64, excludeDeviceID string, staleWindow time.Duration) (int64, error) {
	if r.db == nil || userID <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().Add(-staleWindow)
	q := r.db.WithContext(ctx).Table("playback_sessions").
		Where("user_id = ? AND UPPER(COALESCE(status,'')) = 'ACTIVE' AND COALESCE(is_active, true) = true AND COALESCE(last_heartbeat, last_heartbeat_at, started_at) >= ?", userID, cutoff)
	if ex := strings.TrimSpace(excludeDeviceID); ex != "" {
		q = q.Where("COALESCE(device_id,'') <> ?", ex)
	}
	var cnt int64
	err := q.Count(&cnt).Error
	return cnt, err
}

func (r *playbackGormRepo) DeactivateDevicePlaybackSessions(ctx context.Context, userID int64, deviceID string, now time.Time) error {
	if r.db == nil || userID <= 0 || strings.TrimSpace(deviceID) == "" {
		return nil
	}
	return r.db.WithContext(ctx).Table("playback_sessions").
		Where("user_id = ? AND device_id = ? AND UPPER(COALESCE(status,'')) = 'ACTIVE'", userID, strings.TrimSpace(deviceID)).
		Updates(map[string]interface{}{"status": "STOPPED", "is_active": false}).Error
}

func (r *playbackGormRepo) GetPlaybackSessionMeta(ctx context.Context, sessionTok string) (userID int64, deviceID string, isActive bool, episodeID int64, durationSeconds int64) {
	if r.db == nil || strings.TrimSpace(sessionTok) == "" {
		return 0, "", false, 0, 0
	}
	var row struct {
		EpisodeID       int64
		DurationSeconds int64
		UserID          int64
		DeviceID        string
		IsActive        bool
		Status          string
	}
	r.db.WithContext(ctx).Table("playback_sessions").
		Select("COALESCE(user_id,0) as user_id, COALESCE(device_id,'') as device_id, COALESCE(is_active, true) as is_active, UPPER(COALESCE(status,'')) as status, COALESCE(episode_id,0) as episode_id, COALESCE(total_duration_seconds,0) as duration_seconds").
		Where("session_id = ? OR session_token = ?", sessionTok, sessionTok).
		Limit(1).Scan(&row)
	return row.UserID, strings.TrimSpace(row.DeviceID), row.IsActive && row.Status != "STOPPED", row.EpisodeID, row.DurationSeconds
}

func (r *playbackGormRepo) PlaybackMediaAllowed(ctx context.Context, sessionID string, userID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("playback_sessions ps").Joins("JOIN users u ON u.id = ps.user_id").
		Where("ps.session_id = ? AND ps.user_id = ? AND UPPER(ps.status) = 'ACTIVE' AND COALESCE(ps.is_active, true)", sessionID, userID).
		Where("UPPER(TRIM(COALESCE(u.status,''))) NOT IN ('BLOCKED','SUSPENDED','DEACTIVATED','DELETED','DISABLED','INACTIVE','BANNED')").
		Where(`NOT EXISTS (SELECT 1 FROM devices d WHERE d.user_id = ps.user_id AND d.device_id = ps.device_id
			AND (d.is_active = false OR d.revoked_at >= ps.started_at))`).Count(&count).Error
	return count > 0, err
}

func (r *playbackGormRepo) PlaybackEntitlementDenial(ctx context.Context, sessionID string, userID int64) (string, error) {
	const contentMode = `UPPER(COALESCE(NULLIF(BTRIM(c.monetization),''), NULLIF(BTRIM(c.access_type),''),
		CASE WHEN c.is_premium THEN 'SVOD' ELSE 'AVOD' END))`
	const mode = `CASE WHEN ` + contentMode + ` IN ('AVOD','FREE') THEN
		CASE WHEN UPPER(e.access_type) = 'TVOD' THEN 'TVOD'
			WHEN e.is_premium OR UPPER(e.access_type) IN ('SVOD','PREMIUM') THEN 'SVOD'
			ELSE 'AVOD' END
		ELSE ` + contentMode + ` END`
	var result struct{ Denial string }
	query := r.db.WithContext(ctx).Raw(`SELECT CASE `+mode+`
		WHEN 'AVOD' THEN ''
		WHEN 'TVOD' THEN CASE WHEN EXISTS (SELECT 1 FROM content_purchases cp
			WHERE cp.user_id = ps.user_id AND cp.content_id = ps.content_id AND `+activeRentalCondition+` AND (`+wholeRentalScope+` OR (to_jsonb(cp)->>'episode_id')::bigint = ps.episode_id))
			THEN '' ELSE 'TVOD_RENTAL_REQUIRED' END
		ELSE CASE WHEN EXISTS (SELECT 1 FROM subscriptions s WHERE s.user_id = ps.user_id AND `+r.schema.SubActiveWhere("s")+`)
			THEN '' ELSE 'SUBSCRIPTION_REQUIRED' END
		END AS denial
		FROM playback_sessions ps JOIN contents c ON c.id = ps.content_id
		LEFT JOIN episodes e ON e.id = ps.episode_id
		WHERE (ps.session_id = ? OR ps.session_token = ?) AND COALESCE(ps.user_id, 0) = ? LIMIT 1`, sessionID, sessionID, userID).Scan(&result)
	if query.Error != nil {
		return "", query.Error
	}
	if query.RowsAffected == 0 {
		return "PLAYBACK_SESSION_ENDED", nil
	}
	return result.Denial, nil
}

func (r *playbackGormRepo) GetWatchHistoryResumePosition(ctx context.Context, userID, contentID, episodeID int64) int64 {
	var resumePos int64
	r.db.WithContext(ctx).Table("watch_history").
		Select("COALESCE(position_seconds, 0)").
		Where("user_id = ? AND content_id = ? AND COALESCE(episode_id,0) = ? AND COALESCE(completed,false) = false", userID, contentID, episodeID).
		Order("last_watched_at DESC NULLS LAST, id DESC").Limit(1).Scan(&resumePos)
	return resumePos
}

func (r *playbackGormRepo) UpsertWatchHistory(ctx context.Context, uid, pid, contentID, episodeID, posSecs, durSecs int64, pct float64, completed bool, now time.Time) error {
	if uid <= 0 || contentID <= 0 || r.db == nil {
		return nil
	}
	var existing struct {
		ID             int64
		EpisodeID      int64
		WatchedSeconds int64
	}
	// Migration 0005 defines one row per profile/title. Save the last watched episode
	// on that row instead of attempting a second insert that violates its unique index.
	q := r.db.WithContext(ctx).Table("watch_history").Select("id, COALESCE(episode_id, 0) as episode_id, COALESCE(watched_seconds, 0) as watched_seconds").Where("user_id = ? AND content_id = ?", uid, contentID)
	if pid > 0 {
		q = q.Where("profile_id = ?", pid)
	}
	if err := q.Order("last_watched_at DESC NULLS LAST, id DESC").Limit(1).Scan(&existing).Error; err != nil {
		return err
	}

	watched := posSecs
	if existing.EpisodeID == episodeID && existing.WatchedSeconds > watched {
		watched = existing.WatchedSeconds
	}
	row := map[string]interface{}{
		"position_seconds":         posSecs,
		"progress_seconds":         posSecs,
		"watched_seconds":          watched,
		"watched_duration_seconds": watched,
		"percentage":               pct,
		"completed":                completed,
		"is_completed":             completed,
		"last_watched_at":          now,
		"episode_id":               nil,
	}
	if episodeID > 0 {
		row["episode_id"] = episodeID
	}
	if durSecs > 0 {
		row["duration_seconds"] = durSecs
		row["total_duration_seconds"] = durSecs
	}
	if existing.ID > 0 {
		clean := r.schema.FilterColumns("watch_history", row)
		if len(clean) > 0 {
			return r.db.WithContext(ctx).Table("watch_history").Where("id = ?", existing.ID).Updates(clean).Error
		}
		return nil
	}
	row["user_id"] = uid
	if pid > 0 {
		row["profile_id"] = pid
	}
	row["content_id"] = contentID
	if episodeID > 0 {
		row["episode_id"] = episodeID
	}
	row["created_at"] = now
	clean := r.schema.FilterColumns("watch_history", row)
	if len(clean) > 0 {
		return r.db.WithContext(ctx).Table("watch_history").Create(clean).Error
	}
	return nil
}

func (r *playbackGormRepo) DeleteWatchHistory(ctx context.Context, userID, contentID int64) error {
	if userID <= 0 || contentID <= 0 || r.db == nil {
		return nil
	}
	return r.db.WithContext(ctx).Table("watch_history").Where("user_id = ? AND (content_id = ? OR id = ?)", userID, contentID, contentID).Delete(nil).Error
}

func (r *playbackGormRepo) ListContinueWatching(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT wh.content_id AS id, wh.id AS watch_history_id, wh.content_id, wh.episode_id,
		       COALESCE(wh.position_seconds, wh.watched_seconds, 0) AS position_seconds,
		       COALESCE(wh.position_seconds, wh.watched_seconds, 0) AS progress_seconds,
		       COALESCE(wh.duration_seconds, c.duration_seconds, 0) AS duration_seconds,
		       wh.last_watched_at,
		       wh.last_watched_at AS updated_at,
		       COALESCE(c.title, '') AS title,
		       COALESCE(c.title, '') AS name,
		       COALESCE(c.poster_url, '') AS poster_url,
		       COALESCE(c.poster_url, '') AS thumbnail,
		       COALESCE(c.backdrop_url, '') AS backdrop_url,
		       COALESCE(c.landscape_image_url, c.backdrop_url, c.poster_url, '') AS landscape,
		       COALESCE(c.landscape_image_url, '') AS landscape_image_url,
		       COALESCE(c.content_type, c.type, 'MOVIE') AS content_type,
		       COALESCE(c.type, c.content_type, 'MOVIE') AS type,
		       COALESCE(c.original_language_code, '') AS original_language_code,
		       COALESCE(c.slug, '') AS slug
		FROM watch_history wh
		LEFT JOIN contents c ON c.id = wh.content_id
		WHERE wh.user_id = ? AND (wh.completed IS NULL OR wh.completed = false)
		ORDER BY wh.last_watched_at DESC NULLS LAST, wh.id DESC
		LIMIT 50
	`, userID).Scan(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *playbackGormRepo) DirectIncrementViewCount(ctx context.Context, contentID int64) error {
	return r.db.WithContext(ctx).Exec("UPDATE contents SET view_count = COALESCE(view_count, 0) + 1 WHERE id = ?", contentID).Error
}

func (r *playbackGormRepo) ListWatchlist(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT w.id AS watchlist_id, w.content_id, w.profile_id, w.created_at AS added_at,
		       c.*
		FROM watchlist w
		JOIN contents c ON c.id = w.content_id
		WHERE w.user_id = ?
		ORDER BY w.created_at DESC, w.id DESC
		LIMIT 200
	`, userID).Scan(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
		if cid := ToInt64(rows[i]["contentId"]); cid > 0 {
			rows[i]["id"] = cid
		}
	}
	return rows, err
}

func (r *playbackGormRepo) AddToWatchlist(ctx context.Context, userID, profileID, contentID int64, now time.Time) error {
	if userID <= 0 || contentID <= 0 || r.db == nil {
		return nil
	}
	var cnt int64
	r.db.WithContext(ctx).Table("watchlist").Where("user_id = ? AND content_id = ?", userID, contentID).Count(&cnt)
	if cnt > 0 {
		return nil
	}
	row := map[string]interface{}{
		"user_id":    userID,
		"content_id": contentID,
		"created_at": now,
	}
	if profileID > 0 {
		row["profile_id"] = profileID
	}
	clean := r.schema.FilterColumns("watchlist", row)
	if len(clean) == 0 {
		return fmt.Errorf("table columns unavailable")
	}
	return r.db.WithContext(ctx).Table("watchlist").Create(clean).Error
}

func (r *playbackGormRepo) RemoveFromWatchlist(ctx context.Context, userID, contentID int64) error {
	if userID <= 0 || contentID <= 0 || r.db == nil {
		return nil
	}
	return r.db.WithContext(ctx).Table("watchlist").Where("user_id = ? AND content_id = ?", userID, contentID).Delete(nil).Error
}
