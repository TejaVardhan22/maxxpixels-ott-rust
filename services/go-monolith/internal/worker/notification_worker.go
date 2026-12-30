package worker

import (
	"context"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/newrelic"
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
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[notification-worker] recovered from panic: %v", r)
		}
		w.wg.Done()
	}()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	var lastReported time.Time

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
				if time.Since(lastReported) >= 30*time.Second {
					category := "INTERNAL"
					if errors.Is(err, context.DeadlineExceeded) {
						category = "TIMEOUT"
					} else if strings.Contains(err.Error(), "SQLSTATE") {
						category = "DATABASE"
					}
					if reportErr := newrelic.ReportWorkerError(context.Background(), "notification-worker", category); reportErr != nil {
						log.Printf("[notification-worker] %v", reportErr)
					}
					lastReported = time.Now()
				}
			} else {
				lastReported = time.Time{}
			}
		}
	}
}
