package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// NotificationWorker is a goroutine-based background worker that processes
// pending notifications asynchronously without blocking the HTTP layer.
type NotificationWorker struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewNotificationWorker creates a new NotificationWorker.
func NewNotificationWorker() *NotificationWorker {
	return &NotificationWorker{
		stopCh: make(chan struct{}),
	}
}

// Start launches the worker goroutine. It can be called safely multiple times;
// subsequent calls are no-ops.
func (w *NotificationWorker) Start() {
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
func (w *NotificationWorker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return
	}
	close(w.stopCh)
	w.wg.Wait()
	w.running = false
}

func (w *NotificationWorker) run() {
	defer w.wg.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			log.Println("[notification-worker] shutting down")
			return
		case <-ticker.C:
			if err := w.processPendingNotifications(context.Background()); err != nil {
				log.Printf("[notification-worker] error: %v", err)
			}
		}
	}
}

// processPendingNotifications is the unit of work run on each tick.
// It runs inside a goroutine and should never block the HTTP handlers.
func (w *NotificationWorker) processPendingNotifications(ctx context.Context) error {
	// In production: fetch pending notifications from DB/queue and dispatch them.
	_ = ctx
	fmt.Println("[notification-worker] processing pending notifications (tick)")
	return nil
}

// Ensure NotificationWorker implements compile-time checks.
var _ = sync.Mutex{}
