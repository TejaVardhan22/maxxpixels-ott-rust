package httpx

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// CacheStore is satisfied by *cache.Store.
type CacheStore interface {
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
}

type cacheRecorder struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (r *cacheRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *cacheRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = 200
	}
	r.buf.Write(b)
	return r.ResponseWriter.Write(b)
}

func (r *cacheRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// CacheMiddleware caches GET 200 responses for selected public/performance paths in Redis.
func CacheMiddleware(store CacheStore) func(http.Handler) http.Handler {
	ttlFor := func(path string) (time.Duration, bool) {
		p := strings.ToLower(path)
		switch {
		case p == "/health" || p == "/ping" || strings.Contains(p, "/health"):
			return 0, false
		case strings.Contains(p, "/settings/public"), strings.Contains(p, "/settings/ui"):
			return 5 * time.Minute, true
		case strings.Contains(p, "/catalog/"), strings.Contains(p, "/cms/banners"), strings.Contains(p, "/banners"):
			return 60 * time.Second, true
		case strings.Contains(p, "/categories"), strings.Contains(p, "/genres"), strings.Contains(p, "/languages"), strings.Contains(p, "/content-types"):
			return 5 * time.Minute, true
		case strings.Contains(p, "/home"), strings.Contains(p, "/sections"), strings.Contains(p, "/landing"):
			return 60 * time.Second, true
		default:
			return 0, false
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if store == nil || r.Method != http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}
			// Skip authenticated/admin/user-specific requests
			if r.Header.Get("Authorization") != "" || strings.Contains(strings.ToLower(r.URL.Path), "/admin") || strings.Contains(strings.ToLower(r.URL.Path), "/me") {
				next.ServeHTTP(w, r)
				return
			}
			ttl, ok := ttlFor(r.URL.Path)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			cleanPath := strings.Trim(strings.ReplaceAll(strings.ToLower(r.URL.Path), "/", "_"), "_")
			if cleanPath == "" {
				cleanPath = "root"
			}
			h := sha1.Sum([]byte(r.URL.Path + "?" + r.URL.RawQuery))
			key := "cache:" + cleanPath + ":" + hex.EncodeToString(h[:])
			if cached, hit := store.Get(r.Context(), key); hit && cached != "" {
				w.Header().Set("X-Cache", "HIT")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(cached))
				return
			}

			w.Header().Set("X-Cache", "MISS")
			rec := &cacheRecorder{ResponseWriter: w, status: 200}
			next.ServeHTTP(rec, r)
			if rec.status == http.StatusOK && rec.buf.Len() > 0 && rec.buf.Len() < 1<<20 {
				_ = store.Set(r.Context(), key, rec.buf.String(), ttl)
			}
		})
	}
}
