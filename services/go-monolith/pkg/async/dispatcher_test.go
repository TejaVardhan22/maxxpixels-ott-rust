package async

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestDispatcher_BoundedConcurrency(t *testing.T) {
	d := NewDispatcher(3)
	var active atomic.Int32
	var peak atomic.Int32
	var total atomic.Int32

	const jobs = 20
	for i := 0; i < jobs; i++ {
		d.Go("bounded-job", func(ctx context.Context) {
			cur := active.Add(1)
			for {
				prev := peak.Load()
				if cur <= prev || peak.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			active.Add(-1)
			total.Add(1)
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	if got := total.Load(); got != jobs {
		t.Fatalf("expected %d completed jobs, got %d", jobs, got)
	}
	if gotPeak := peak.Load(); gotPeak > 3 || gotPeak < 1 {
		t.Fatalf("expected peak concurrency between 1 and 3, got %d", gotPeak)
	}
}

func TestDispatcher_PanicRecovery(t *testing.T) {
	d := NewDispatcher(2)
	var completed atomic.Bool

	d.Go("panic-job", func(ctx context.Context) {
		panic("boom in background task")
	})
	d.Go("normal-job", func(ctx context.Context) {
		time.Sleep(10 * time.Millisecond)
		completed.Store(true)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	if !completed.Load() {
		t.Fatalf("expected normal job to complete even after sibling panic")
	}
}

func TestDispatcher_ShutdownDrainsAndRejectsNew(t *testing.T) {
	d := NewDispatcher(2)
	var inFlightDone atomic.Bool
	var afterShutdownRan atomic.Bool

	d.Go("slow-job", func(ctx context.Context) {
		time.Sleep(30 * time.Millisecond)
		inFlightDone.Store(true)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}
	if !inFlightDone.Load() {
		t.Fatalf("expected Shutdown to wait for in-flight task")
	}

	// Submitting after Shutdown should be ignored without panicking.
	d.Go("post-shutdown-job", func(ctx context.Context) {
		afterShutdownRan.Store(true)
	})
	time.Sleep(20 * time.Millisecond)
	if afterShutdownRan.Load() {
		t.Fatalf("expected post-shutdown task to be rejected")
	}
}

func TestDispatcherRejectsWhenQueueIsFull(t *testing.T) {
	d := NewDispatcher(1)
	started := make(chan struct{})
	release := make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	defer func() {
		close(release)
		if err := d.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	if !d.Go("blocking-test-job", func(ctx context.Context) {
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
		}
	}) {
		t.Fatal("first job was rejected")
	}
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("worker did not pick up the first job")
	}
	for range cap(d.jobs) {
		if !d.Go("queued-test-job", func(context.Context) {}) {
			t.Fatal("job was rejected while queue had room")
		}
	}
	if d.Go("overflow-test-job", func(context.Context) {}) {
		t.Fatal("job was accepted after the queue filled")
	}
}
