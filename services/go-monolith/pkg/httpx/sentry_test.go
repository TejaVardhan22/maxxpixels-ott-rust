package httpx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/golang-jwt/jwt/v5"
)

type transportSpy struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (s *transportSpy) Configure(sentry.ClientOptions) {}

func (s *transportSpy) SendEvent(event *sentry.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func (s *transportSpy) Flush(time.Duration) bool { return true }

func (s *transportSpy) FlushWithContext(context.Context) bool { return true }

func (s *transportSpy) Close() {}

func (s *transportSpy) Events() []*sentry.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*sentry.Event, len(s.events))
	copy(out, s.events)
	return out
}

func TestSentryMiddleware(t *testing.T) {
	spy := &transportSpy{}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:       "http://public@example.com/1",
		Transport: spy,
	}); err != nil {
		t.Fatalf("sentry.Init failed: %v", err)
	}

	const testSecret = "test-jwt-secret"
	mw := SentryMiddleware(testSecret)

	t.Run("recovers panic and captures sentry event", func(t *testing.T) {
		before := len(spy.Events())
		h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("boom test panic")
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/panic-test", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 status, got %d", rec.Code)
		}
		if len(spy.Events()) != before+1 {
			t.Fatalf("expected 1 captured sentry event, got %d", len(spy.Events())-before)
		}
	})

	t.Run("captures 5xx responses without capturing 200 or 404", func(t *testing.T) {
		before := len(spy.Events())

		okH := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, isFlusher := w.(http.Flusher); !isFlusher {
				t.Error("expected sentryResponseWriter to preserve http.Flusher")
			}
			w.WriteHeader(http.StatusOK)
		}))
		notFoundH := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		errH := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		}))

		okRec := httptest.NewRecorder()
		okH.ServeHTTP(okRec, httptest.NewRequest(http.MethodGet, "/health", nil))

		nfRec := httptest.NewRecorder()
		notFoundH.ServeHTTP(nfRec, httptest.NewRequest(http.MethodGet, "/missing", nil))

		if len(spy.Events()) != before {
			t.Fatalf("expected 0 events for 200/404, got %d", len(spy.Events())-before)
		}

		errRec := httptest.NewRecorder()
		errH.ServeHTTP(errRec, httptest.NewRequest(http.MethodPost, "/api/v1/upstream-fail", nil))

		events := spy.Events()
		if len(events) != before+1 {
			t.Fatalf("expected 1 event for 502, got %d", len(events)-before)
		}
		last := events[len(events)-1]
		if last.Tags["http.status_code"] != "502" {
			t.Fatalf("expected http.status_code tag 502, got %q", last.Tags["http.status_code"])
		}
	})

	t.Run("captures attached Go error, response body, and JWT user", func(t *testing.T) {
		before := len(spy.Events())
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": 77,
			"email":   "user77@maxxpixels.com",
		})
		signed, err := tok.SignedString([]byte(testSecret))
		if err != nil {
			t.Fatalf("sign token failed: %v", err)
		}

		// Wrap inside a standard unwrappable writer (statusWriter from audit.go) to prove Unwrap works.
		h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			AttachError(sw, errors.New("db connection refused"))
			sw.Header().Set("Content-Type", "application/json")
			sw.WriteHeader(http.StatusInternalServerError)
			_, _ = sw.Write([]byte(`{"error":"database error"}`))
		}))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/create-order", nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		req.Header.Set("X-Forwarded-For", "203.0.113.10")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		events := spy.Events()
		if len(events) != before+1 {
			t.Fatalf("expected 1 event, got %d", len(events)-before)
		}
		last := events[len(events)-1]
		if len(last.Exception) == 0 || last.Exception[0].Value != "db connection refused" {
			t.Fatalf("expected captured Go exception 'db connection refused', got %+v", last.Exception)
		}
		if last.User.ID != "77" || last.User.Email != "user77@maxxpixels.com" {
			t.Fatalf("expected user 77 / user77@maxxpixels.com, got %+v", last.User)
		}
		if got := last.Contexts["http_error"]["response_body"]; got != `{"error":"database error"}` {
			t.Fatalf("expected response_body context, got %v", got)
		}
	})
}
