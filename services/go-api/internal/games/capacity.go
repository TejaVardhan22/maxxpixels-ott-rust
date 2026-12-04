package games

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/maxxpixels/go-api/pkg/httpx"
)

type requestBudget struct {
	mu        sync.Mutex
	last      time.Time
	available float64
	perSecond float64
	burst     float64
}

func (b *requestBudget) allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last.IsZero() {
		b.available = b.burst
		b.last = now
	} else if now.After(b.last) {
		b.available = min(b.burst, b.available+now.Sub(b.last).Seconds()*b.perSecond)
		b.last = now
	}
	if b.available < 1 {
		return false
	}
	b.available--
	return true
}

func slots(configured, fallback, ceiling int) chan struct{} {
	if configured <= 0 {
		configured = fallback
	}
	return make(chan struct{}, min(configured, ceiling))
}

func (s *Service) limitRequests(capacity chan struct{}, timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case capacity <- struct{}{}:
				defer func() { <-capacity }()
			default:
				w.Header().Set("Retry-After", "2")
				httpx.Error(w, http.StatusServiceUnavailable, "Games service is busy. Try again shortly.", "GAMES_BUSY")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodPost {
				limit := int64(32 << 10)
				if capacity == s.callbackSlots {
					limit = 2 << 20
				}
				if r.ContentLength > limit {
					httpx.Error(w, http.StatusRequestEntityTooLarge, "Request body is too large", "BODY_TOO_LARGE")
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
