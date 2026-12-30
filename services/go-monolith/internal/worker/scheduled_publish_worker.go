package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"gorm.io/gorm"
)

// ScheduledPublishWorker auto-publishes content whose scheduled_publish_at has arrived.
type ScheduledPublishWorker struct {
	db      *gorm.DB
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

func NewScheduledPublishWorker(db *gorm.DB) *ScheduledPublishWorker {
	return &ScheduledPublishWorker{db: db, stopCh: make(chan struct{})}
}

func (w *ScheduledPublishWorker) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.running { return }
	w.running = true
	w.wg.Add(1)
	go w.run()
}

func (w *ScheduledPublishWorker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running { return }
	close(w.stopCh)
	w.wg.Wait()
	w.running = false
}

func (w *ScheduledPublishWorker) run() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[scheduled-publish-worker] recovered from panic: %v", r)
		}
		w.wg.Done()
	}()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	// run once on startup
	_ = w.publishDue(context.Background())
	for {
		select {
		case <-w.stopCh:
			log.Println("[scheduled-publish-worker] shutting down")
			return
		case <-ticker.C:
			if err := w.publishDue(context.Background()); err != nil {
				log.Printf("[scheduled-publish-worker] error: %v", err)
			}
		}
	}
}

func (w *ScheduledPublishWorker) publishDue(ctx context.Context) error {
	if w.db == nil { return nil }
	now := time.Now().UTC()
	res := w.db.WithContext(ctx).Table("contents").
		Where("UPPER(COALESCE(status,'')) = ?", "SCHEDULED").
		Where("scheduled_publish_at IS NOT NULL").
		Where("scheduled_publish_at <= ?", now).
		Updates(map[string]interface{}{
			"status":       "PUBLISHED",
			"published_at": now,
			"updated_at":   now,
		})
	if res.Error != nil { return res.Error }
	if res.RowsAffected > 0 {
		log.Printf("[scheduled-publish-worker] auto-published %d scheduled content item(s)", res.RowsAffected)
	}
	return nil
}
