package dashboardevents

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

//go:embed schema.sql
var schema string

type Store struct {
	db    *gorm.DB
	redis *redis.Client
}

func (s *Store) UseRedis(client *redis.Client) {
	s.redis = client
}

func Open(ctx context.Context, db *gorm.DB, install bool) (*Store, error) {
	if db == nil {
		return nil, fmt.Errorf("database is unavailable")
	}
	if install {
		if err := db.WithContext(ctx).Exec(schema).Error; err != nil {
			return nil, err
		}
	}
	var available bool
	if err := db.WithContext(ctx).Clauses(dbresolver.Write).Raw(`SELECT to_regclass('public.dashboard_events') IS NOT NULL AND to_regclass('public.content_view_events') IS NOT NULL`).Scan(&available).Error; err != nil {
		return nil, err
	}
	if !available {
		return nil, fmt.Errorf("dashboard event schema is missing")
	}
	return &Store{db: db}, nil
}

// QueueView shares a database deduplication key across API replicas and request retries.
func (s *Store) QueueView(ctx context.Context, contentID, userID int64, viewer string, now time.Time) error {
	key := viewEventKey(contentID, viewer, now)
	return s.db.WithContext(ctx).Exec(`
		INSERT INTO dashboard_events (kind, event_key, content_id, user_id, viewer_key, created_at)
		SELECT 'content.view', ?, id, NULLIF(?::bigint, 0), ?, ? FROM contents WHERE id = ?
		ON CONFLICT (event_key) DO NOTHING`, key, userID, viewer, now, contentID).Error
}

type pendingEvent struct {
	ID        int64
	Kind      string
	ContentID *int64
}

func (s *Store) unpublished(ctx context.Context, limit int) ([]pendingEvent, error) {
	var events []pendingEvent
	err := s.db.WithContext(ctx).Table("dashboard_events").Select("id, kind, content_id").
		Where("published_at IS NULL").Order("id").Limit(limit).Find(&events).Error
	return events, err
}

func (s *Store) markPublished(ctx context.Context, ids []int64) error {
	return s.db.WithContext(ctx).Table("dashboard_events").Where("id IN ? AND published_at IS NULL", ids).
		Update("published_at", gorm.Expr("NOW()")).Error
}

func (s *Store) apply(ctx context.Context, ids []int64, fallbackBefore time.Time, limit int) (int64, error) {
	filter := "id IN ?"
	args := []interface{}{ids}
	if ids == nil {
		filter, args = "created_at <= ?", []interface{}{fallbackBefore}
	}
	// The lock, view insert, counter increments and completion marker are part of one statement.
	// PostgreSQL replays or parallel consumers can only increment for newly inserted views.
	result := s.db.WithContext(ctx).Exec(`
		WITH picked AS MATERIALIZED (
			SELECT * FROM dashboard_events WHERE applied_at IS NULL AND `+filter+`
			ORDER BY id LIMIT ? FOR UPDATE SKIP LOCKED
		), views AS (
			INSERT INTO content_view_events (event_id, content_id, user_id, viewer_key, event_type, created_at)
			SELECT event_key, content_id, user_id, viewer_key, 'playback', created_at FROM picked WHERE kind = 'content.view'
			ON CONFLICT (event_id) DO NOTHING RETURNING content_id
		), increments AS (
			SELECT content_id, COUNT(*) AS views FROM views GROUP BY content_id
		), counters AS (
			UPDATE contents c SET view_count = COALESCE(c.view_count, 0) + i.views
			FROM increments i WHERE c.id = i.content_id
		)
		UPDATE dashboard_events SET applied_at = NOW() WHERE id IN (SELECT id FROM picked)`, append(args, limit)...)
	return result.RowsAffected, result.Error
}

func (s *Store) prune(ctx context.Context, kafkaEnabled bool) error {
	return s.db.WithContext(ctx).Exec(`DELETE FROM dashboard_events WHERE id IN (
		SELECT id FROM dashboard_events WHERE applied_at < NOW() - INTERVAL '7 days'
		AND (published_at IS NOT NULL OR NOT ?::boolean) ORDER BY id LIMIT 5000
	)`, kafkaEnabled).Error
}
