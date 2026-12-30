package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// AnalyticsWorker is a goroutine-based background worker that aggregates
// view/playback analytics asynchronously without blocking the HTTP layer.
type AnalyticsWorker struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewAnalyticsWorker creates a new AnalyticsWorker.
func NewAnalyticsWorker() *AnalyticsWorker {
	return &AnalyticsWorker{
		stopCh: make(chan struct{}),
	}
}

// Start launches the worker goroutine.
func (w *AnalyticsWorker) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.running {
		return
	}
	w.running = true
	w.wg.Add(1)
	go w.run()
}

// Stop signals the worker goroutine to shut down and waits for it to exit.
func (w *AnalyticsWorker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return
	}
	close(w.stopCh)
	w.wg.Wait()
	w.running = false
}

func (w *AnalyticsWorker) run() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[analytics-worker] recovered from panic: %v", r)
		}
		w.wg.Done()
	}()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			log.Println("[analytics-worker] shutting down")
			return
		case <-ticker.C:
			if err := w.aggregateAnalytics(context.Background()); err != nil {
				log.Printf("[analytics-worker] error: %v", err)
			}
		}
	}
}

// aggregateAnalytics is the unit of work run on each tick inside a goroutine.
func (w *AnalyticsWorker) aggregateAnalytics(ctx context.Context) error {
	_ = ctx
	fmt.Println("[analytics-worker] aggregating view/playback analytics (tick)")
	return nil
}

var _ = sync.Mutex{}
