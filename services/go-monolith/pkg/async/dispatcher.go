package async

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/newrelic"
)

const defaultTaskTimeout = 30 * time.Second

type task struct {
	name    string
	timeout time.Duration
	run     func(context.Context)
}

// Dispatcher runs best-effort tasks in a fixed worker pool with a bounded queue.
type Dispatcher struct {
	jobs    chan task
	done    chan struct{}
	workers sync.WaitGroup
	mu      sync.RWMutex
	closed  bool
}

func NewDispatcher(maxWorkers int) *Dispatcher {
	if maxWorkers <= 0 {
		maxWorkers = 32
	}
	d := &Dispatcher{jobs: make(chan task, max(64, 4*maxWorkers)), done: make(chan struct{})}
	d.workers.Add(maxWorkers)
	for range maxWorkers {
		go func() {
			defer d.workers.Done()
			for job := range d.jobs {
				runTask(job)
			}
		}()
	}
	return d
}

// Go returns false when the task cannot be queued.
func (d *Dispatcher) Go(name string, fn func(ctx context.Context)) bool {
	return d.GoWithTimeout(name, defaultTaskTimeout, fn)
}

func (d *Dispatcher) GoWithTimeout(name string, timeout time.Duration, fn func(ctx context.Context)) bool {
	if d == nil || fn == nil {
		return false
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return false
	}
	if timeout <= 0 {
		timeout = defaultTaskTimeout
	}
	select {
	case d.jobs <- task{name: name, timeout: timeout, run: fn}:
		return true
	default:
		slog.Warn("background queue is full", "task", name)
		return false
	}
}

func runTask(job task) {
	defer func() {
		if recover() != nil {
			slog.Error("background task panicked", "task", job.name, "stack", string(debug.Stack()))
			if logs := newrelic.FromEnv(); logs != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				if err := logs.Send(ctx, newrelic.NewErrorLog("API", "ERROR", "", 0)); err != nil {
					slog.Warn("New Relic background error delivery failed")
				}
			}
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), job.timeout)
	defer cancel()
	job.run(ctx)
}

// Shutdown stops new submissions and drains accepted jobs until ctx expires.
func (d *Dispatcher) Shutdown(ctx context.Context) error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	if !d.closed {
		d.closed = true
		close(d.jobs)
		go func() {
			d.workers.Wait()
			close(d.done)
		}()
	}
	d.mu.Unlock()
	select {
	case <-d.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
