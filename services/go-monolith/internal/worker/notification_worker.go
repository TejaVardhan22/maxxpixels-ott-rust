package worker

import (
	"context"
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
	process func(context.Context) error
}

// NewNotificationWorker creates a new NotificationWorker.
func NewNotificationWorker(process func(context.Context) error) *NotificationWorker {
	return &NotificationWorker{
		stopCh:  make(chan struct{}),
		process: process,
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
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			err := w.process(ctx)
			cancel()
			if err != nil {
				log.Printf("[notification-worker] error: %v", err)
			}
		}
	}
}
