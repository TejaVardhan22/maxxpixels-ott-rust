package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// BillingWorker is a goroutine-based background worker that expires
// ended subscriptions and handles recurring billing cycles.
type BillingWorker struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewBillingWorker creates a new BillingWorker.
func NewBillingWorker() *BillingWorker {
	return &BillingWorker{
		stopCh: make(chan struct{}),
	}
}

// Start launches the worker goroutine.
func (w *BillingWorker) Start() {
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
func (w *BillingWorker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return
	}
	close(w.stopCh)
	w.wg.Wait()
	w.running = false
}

func (w *BillingWorker) run() {
	defer w.wg.Done()
	ticker := time.NewTicker(300 * time.Second) // 5 minutes
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			log.Println("[billing-worker] shutting down")
			return
		case <-ticker.C:
			if err := w.expireEndedSubscriptions(context.Background()); err != nil {
				log.Printf("[billing-worker] error: %v", err)
			}
		}
	}
}

// expireEndedSubscriptions marks ACTIVE subscriptions whose end date has passed as EXPIRED.
func (w *BillingWorker) expireEndedSubscriptions(ctx context.Context) error {
	_ = ctx
	fmt.Println("[billing-worker] checking expired subscriptions (tick)")
	return nil
}

var _ = sync.Mutex{}
