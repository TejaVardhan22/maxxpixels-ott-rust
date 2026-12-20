package httpx

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimitStore is satisfied by *cache.Store (Redis) or nil (uses built-in memory fallback).
type RateLimitStore interface {
	AllowRate(ctx context.Context, key string, limit int64, window time.Duration) (bool, int64, error)
}

type RateLimitConfig struct {
	Disabled         bool
	GeneralPerMinute int64
	AuthPerMinute    int64
	PaymentPerMinute int64
}

type memBucket struct {
	count   int64
	resetAt time.Time
}

type memoryRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*memBucket
}

func newMemoryRateLimiter() *memoryRateLimiter {
	return &memoryRateLimiter{buckets: make(map[string]*memBucket)}
}

func (m *memoryRateLimiter) allow(key string, limit int64, window time.Duration) (bool, int64) {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.buckets) >= 10000 {
		for k, b := range m.buckets {
			if now.After(b.resetAt) {
				delete(m.buckets, k)
			}
		}
	}

	b, ok := m.buckets[key]
	if !ok || now.After(b.resetAt) {
		if !ok && len(m.buckets) >= 10000 {
			return false, 0
		}
		b = &memBucket{count: 0, resetAt: now.Add(window)}
		m.buckets[key] = b
	}
	b.count++
	rem := limit - b.count
	if rem < 0 {
		rem = 0
	}
	return b.count <= limit, rem
}

// NewRateLimiter checks Redis first and keeps a bounded local fallback for outages.
func NewRateLimiter(store RateLimitStore) func(context.Context, string, int64, time.Duration) (bool, int64) {
	fallback := newMemoryRateLimiter()
	return func(ctx context.Context, key string, limit int64, window time.Duration) (bool, int64) {
		if store != nil {
			allowed, remaining, err := store.AllowRate(ctx, key, limit, window)
			if err == nil {
				return allowed, remaining
			}
		}
		return fallback.allow(key, limit, window)
	}
}

// RateLimitMiddleware enforces per-IP, per-tier rate limits using Redis with in-memory fallback.
func RateLimitMiddleware(store RateLimitStore, cfg RateLimitConfig) func(http.Handler) http.Handler {
	if cfg.GeneralPerMinute <= 0 {
		cfg.GeneralPerMinute = 600
	}
	if cfg.AuthPerMinute <= 0 {
		cfg.AuthPerMinute = 30
	}
	if cfg.PaymentPerMinute <= 0 {
		cfg.PaymentPerMinute = 30
	}
	allow := NewRateLimiter(store)
	window := time.Minute

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.Disabled {
				next.ServeHTTP(w, r)
				return
			}
			p := strings.ToLower(r.URL.Path)
			if p == "/health" || p == "/healthz" || p == "/ping" || p == "/metrics" || p == "/prometheus" ||
				strings.HasSuffix(p, "/health") || strings.Contains(p, "/webhook") {
				next.ServeHTTP(w, r)
				return
			}

			tier := "general"
			limit := cfg.GeneralPerMinute
			switch {
			case strings.HasPrefix(p, "/api/v1/playback/media/"):
				tier = "media"
				limit = 10 * cfg.GeneralPerMinute
			case strings.Contains(p, "/auth/login") || strings.Contains(p, "/auth/portal-login") || strings.Contains(p, "/auth/register") || strings.Contains(p, "/auth/signup") ||
				strings.Contains(p, "/auth/send-otp") || strings.Contains(p, "/auth/verify-otp") ||
				strings.Contains(p, "/auth/firebase-verify") || strings.Contains(p, "/auth/email-change") ||
				strings.Contains(p, "/auth/forgot-password") || strings.Contains(p, "/auth/otp/") ||
				strings.Contains(p, "/auth/resend-otp") || strings.Contains(p, "/producer/collect/") || strings.HasSuffix(p, "/producer/submit") ||
				strings.Contains(p, "/auth/verify-pin") || strings.Contains(p, "/auth/tv") ||
				strings.Contains(p, "/refund/"):
				tier = "auth"
				limit = cfg.AuthPerMinute
			case strings.Contains(p, "/storage/upload"), strings.Contains(p, "/storage/direct-upload-token"), strings.Contains(p, "/logs/client-error"):
				tier = "upload-write"
				limit = cfg.AuthPerMinute
			case strings.Contains(p, "/payments/") || strings.Contains(p, "/orders") ||
				strings.Contains(p, "/subscriptions/checkout") || strings.Contains(p, "/coins/order") || strings.Contains(p, "/coupons/validate"):
				tier = "payment"
				limit = cfg.PaymentPerMinute
			}

			ip := clientIP(r)
			key := tier + ":" + ip

			allowed, remaining := allow(r.Context(), key, limit, window)

			w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(limit, 10))
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
			if !allowed {
				w.Header().Set("Retry-After", "60")
				Error(w, http.StatusTooManyRequests, "Too many requests — please slow down and retry shortly", "RATE_LIMIT_EXCEEDED")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return xff
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

// ClientIP returns the client address after TrustedProxy has normalized forwarding headers.
func ClientIP(r *http.Request) string { return clientIP(r) }
