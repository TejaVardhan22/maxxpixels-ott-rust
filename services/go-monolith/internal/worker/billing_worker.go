package worker

import (
	"context"
	"log"
	"sync"
	"time"
)

// BillingWorker reconciles Razorpay charges independently of webhook delivery.
type BillingWorker struct {
	mu        sync.Mutex
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	reconcile func(context.Context, int64) (int64, bool, error)
}

// NewBillingWorker creates a new BillingWorker.
func NewBillingWorker(reconcile func(context.Context, int64) (int64, bool, error)) *BillingWorker {
	return &BillingWorker{reconcile: reconcile}
}

// Start launches the worker goroutine.
func (w *BillingWorker) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.wg.Add(1)
	go w.run(ctx)
}

// Stop signals the worker goroutine to shut down and waits for it to exit.
func (w *BillingWorker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancel == nil {
		return
	}
	w.cancel()
	w.wg.Wait()
	w.cancel = nil
}

func (w *BillingWorker) run(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[billing-worker] recovered from panic: %v", r)
		}
		w.wg.Done()
	}()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	var cursor int64

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			batchCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
			next, more, err := w.reconcile(batchCtx, cursor)
			cancel()
			if err != nil && ctx.Err() == nil {
				log.Printf("[billing-worker] Razorpay reconciliation: %v", err)
			}
			cursor = next
			if more {
				timer.Reset(15 * time.Second)
			} else {
				timer.Reset(5 * time.Minute)
			}
		}
	}
}
