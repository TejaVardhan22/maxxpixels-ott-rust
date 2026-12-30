package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// EventWorker is a goroutine-based background worker that processes
// async events (analytics aggregation, notifications, cache invalidation).
type EventWorker struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewEventWorker creates a new EventWorker.
func NewEventWorker() *EventWorker {
	return &EventWorker{
		stopCh: make(chan struct{}),
	}
}

// Start launches the worker goroutine.
func (w *EventWorker) Start() {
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
func (w *EventWorker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return
	}
	close(w.stopCh)
	w.wg.Wait()
	w.running = false
}

func (w *EventWorker) run() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[event-worker] recovered from panic: %v", r)
		}
		w.wg.Done()
	}()
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			log.Println("[event-worker] shutting down")
			return
		case <-ticker.C:
			if err := w.processAsyncEvents(context.Background()); err != nil {
				log.Printf("[event-worker] error: %v", err)
			}
		}
	}
}

// processAsyncEvents is the unit of work run on each tick inside a goroutine.
func (w *EventWorker) processAsyncEvents(ctx context.Context) error {
	_ = ctx
	fmt.Println("[event-worker] processing async events (tick)")
	return nil
}

var _ = sync.Mutex{}
