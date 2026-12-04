package dashboardevents

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const viewStream = "dashboard:views:pending"

var enqueueView = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) ~= 0 then return 0 end
redis.call('XADD', KEYS[2], '*', 'view', ARGV[1])
redis.call('SET', KEYS[1], '1', 'EX', 900)
return 1
`)

type bufferedView struct {
	EventKey  string    `json:"event_key"`
	ContentID int64     `json:"content_id"`
	UserID    int64     `json:"user_id"`
	ViewerKey string    `json:"viewer_key"`
	CreatedAt time.Time `json:"created_at"`
}

// RecordPlayback buffers a view atomically with its Redis deduplication key.
// PostgreSQL uses the same event key if a Redis write has an ambiguous result.
func (s *Store) RecordPlayback(ctx context.Context, contentID, userID int64, viewer string, now time.Time) (bool, error) {
	if s.redis != nil {
		view := bufferedView{
			EventKey: viewEventKey(contentID, viewer, now), ContentID: contentID,
			UserID: userID, ViewerKey: viewer, CreatedAt: now,
		}
		payload, err := json.Marshal(view)
		if err != nil {
			return false, err
		}
		cacheCtx, cancel := context.WithTimeout(ctx, 60*time.Millisecond)
		count, err := enqueueView.Run(cacheCtx, s.redis, []string{fmt.Sprintf("view:queued:%d:%s", contentID, viewer), viewStream}, payload).Int()
		cancel()
		if err == nil {
			return count == 1, nil
		}
	}
	err := s.QueueView(ctx, contentID, userID, viewer, now)
	return err == nil, err
}

func viewEventKey(contentID int64, viewer string, now time.Time) string {
	return fmt.Sprintf("view:%d:%s:%d", contentID, viewer, now.Unix()/900)
}

func (s *Store) flushViews(ctx context.Context, limit int64) (int, error) {
	if s.redis == nil {
		return 0, nil
	}
	messages, err := s.redis.XRangeN(ctx, viewStream, "-", "+", limit).Result()
	if err != nil || len(messages) == 0 {
		return 0, err
	}
	ids := make([]string, 0, len(messages))
	views := make([]bufferedView, 0, len(messages))
	for _, message := range messages {
		ids = append(ids, message.ID)
		payload, _ := message.Values["view"].(string)
		var view bufferedView
		if json.Unmarshal([]byte(payload), &view) == nil && view.ContentID > 0 && view.EventKey != "" && !view.CreatedAt.IsZero() {
			views = append(views, view)
		}
	}
	if len(views) > 0 {
		payload, err := json.Marshal(views)
		if err != nil {
			return 0, err
		}
		if err := s.db.WithContext(ctx).Exec(`
			INSERT INTO dashboard_events (kind, event_key, content_id, user_id, viewer_key, created_at)
			SELECT 'content.view', v.event_key, v.content_id, NULLIF(v.user_id,0), v.viewer_key, v.created_at
			FROM jsonb_to_recordset(?::jsonb) AS v(event_key text, content_id bigint, user_id bigint, viewer_key text, created_at timestamptz)
			JOIN contents c ON c.id = v.content_id
			ON CONFLICT (event_key) DO NOTHING`, string(payload)).Error; err != nil {
			return 0, err
		}
	}
	// Other workers can read the same Redis entries. The database deduplicates any replays.
	return len(messages), s.redis.XDel(ctx, viewStream, ids...).Err()
}
