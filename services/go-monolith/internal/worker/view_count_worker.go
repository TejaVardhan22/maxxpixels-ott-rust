package worker

import (
	"context"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/cache"
	"gorm.io/gorm"
)

const viewCountBufferKey = "views:buffer"

// ViewCountWorker periodically flushes buffered Redis view counts into PostgreSQL contents.view_count.
type ViewCountWorker struct {
	db      *gorm.DB
	redis   *cache.Store
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewViewCountWorker creates a lifecycle-managed Redis -> PostgreSQL view count flusher.
func NewViewCountWorker(db *gorm.DB, redis *cache.Store) *ViewCountWorker {
	return &ViewCountWorker{
		db:    db,
		redis: redis,
	}
}

// Start launches the background flush loop every 5 seconds. Safe to call when Redis/DB is nil.
func (w *ViewCountWorker) Start() {
	if w == nil || w.db == nil || w.redis == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.running {
		return
	}
	w.stopCh = make(chan struct{})
	w.running = true
	w.wg.Add(1)
	go w.run()
}

// Stop signals the worker to stop, waits for exit, and performs a final flush.
func (w *ViewCountWorker) Stop() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if !w.running {
		w.mu.Unlock()
		return
	}
	close(w.stopCh)
	w.mu.Unlock()

	w.wg.Wait()

	w.mu.Lock()
	w.running = false
	w.mu.Unlock()
}

func (w *ViewCountWorker) run() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[view-count-worker] recovered from panic: %v", r)
		}
		w.wg.Done()
	}()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			w.flushOnce()
			log.Println("[view-count-worker] shutting down")
			return
		case <-ticker.C:
			w.flushOnce()
		}
	}
}

func (w *ViewCountWorker) flushOnce() {
	if w.db == nil || w.redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	drained, err := w.redis.HGetAllAndDel(ctx, viewCountBufferKey)
	if err != nil || len(drained) == 0 {
		return
	}
	for idStr, deltaStr := range drained {
		cid, err1 := strconv.ParseInt(idStr, 10, 64)
		delta, err2 := strconv.ParseInt(deltaStr, 10, 64)
		if err1 != nil || err2 != nil || cid <= 0 || delta <= 0 {
			continue
		}
		if err := w.db.WithContext(ctx).Exec(
			"UPDATE contents SET view_count = COALESCE(view_count, 0) + ? WHERE id = ?",
			delta, cid,
		).Error; err != nil {
			// Re-buffer on transient DB error so zero views are lost.
			_, _ = w.redis.HIncrBy(ctx, viewCountBufferKey, idStr, delta)
		}
	}
}
