package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestMonitoringMiddleware(t *testing.T) {
	var events []ServerErrorRecord
	SetServerErrorRecorder(func(event ServerErrorRecord) { events = append(events, event) })
	t.Cleanup(func() { SetServerErrorRecorder(nil) })
	const testSecret = "test-jwt-secret"
	mw := MonitoringMiddleware(testSecret)

	t.Run("recovers panic and captures monitoring event", func(t *testing.T) {
		before := len(events)
		h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("boom test panic")
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/panic-test", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 status, got %d", rec.Code)
		}
		if len(events) != before+1 {
			t.Fatalf("expected 1 captured monitoring event, got %d", len(events)-before)
		}
	})

	t.Run("captures 5xx responses without capturing 200 or 404", func(t *testing.T) {
		before := len(events)

		okH := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, isFlusher := w.(http.Flusher); !isFlusher {
				t.Error("expected monitoringResponseWriter to preserve http.Flusher")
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

		if len(events) != before {
			t.Fatalf("expected 0 events for 200/404, got %d", len(events)-before)
		}

		errRec := httptest.NewRecorder()
		errH.ServeHTTP(errRec, httptest.NewRequest(http.MethodPost, "/api/v1/upstream-fail", nil))

		if len(events) != before+1 {
			t.Fatalf("expected 1 event for 502, got %d", len(events)-before)
		}
		last := events[len(events)-1]
		if last.Status != 502 {
			t.Fatalf("expected http.status_code tag 502, got %d", last.Status)
		}
	})

	t.Run("captures attached Go error, response body, and JWT user", func(t *testing.T) {
		before := len(events)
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

		if len(events) != before+1 {
			t.Fatalf("expected 1 event, got %d", len(events)-before)
		}
		last := events[len(events)-1]
		if last.RawError != "db connection refused" {
			t.Fatalf("expected attached Go error, got %q", last.RawError)
		}
		if last.UserID != "77" || last.UserEmail != "user77@maxxpixels.com" {
			t.Fatalf("expected JWT actor, got %+v", last)
		}
		if last.Message != "database error" {
			t.Fatalf("expected local error summary, got %q", last.Message)
		}

	})
}
