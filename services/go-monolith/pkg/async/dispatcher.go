package async

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
)

const defaultTaskTimeout = 30 * time.Second

// Dispatcher runs background tasks in bounded, panic-safe goroutines with graceful shutdown.
type Dispatcher struct {
	sem    chan struct{}
	wg     sync.WaitGroup
	mu     sync.RWMutex
	closed bool
}

// NewDispatcher creates a bounded async task dispatcher. Defaults to 32 concurrent workers if maxWorkers <= 0.
func NewDispatcher(maxWorkers int) *Dispatcher {
	if maxWorkers <= 0 {
		maxWorkers = 32
	}
	return &Dispatcher{
		sem: make(chan struct{}, maxWorkers),
	}
}

// Go executes fn asynchronously with a default 30-second timeout context.
func (d *Dispatcher) Go(name string, fn func(ctx context.Context)) {
	d.GoWithTimeout(name, defaultTaskTimeout, fn)
}

// GoWithTimeout executes fn asynchronously with the specified timeout, acquiring a worker slot.
func (d *Dispatcher) GoWithTimeout(name string, timeout time.Duration, fn func(ctx context.Context)) {
	if d == nil || fn == nil {
		return
	}
	d.mu.RLock()
	if d.closed {
		d.mu.RUnlock()
		return
	}
	d.wg.Add(1)
	d.mu.RUnlock()

	if timeout <= 0 {
		timeout = defaultTaskTimeout
	}

	go func() {
		defer d.wg.Done()
		d.sem <- struct{}{}
		defer func() {
			<-d.sem
			if r := recover(); r != nil {
				slog.Error("async task panicked", "task", name, "recover", r, "stack", string(debug.Stack()))
				err, ok := r.(error)
				if !ok {
					err = fmt.Errorf("async panic in %s: %v", name, r)
				}
				sentry.WithScope(func(scope *sentry.Scope) {
					scope.SetTag("async.task", name)
					scope.SetLevel(sentry.LevelError)
					sentry.CaptureException(err)
				})
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		fn(ctx)
	}()
}

// Shutdown stops accepting new tasks and waits until all active tasks finish or ctx expires.
func (d *Dispatcher) Shutdown(ctx context.Context) error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil
	}
	d.closed = true
	d.mu.Unlock()

	done := make(chan struct{})
	go func() {
		d.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
