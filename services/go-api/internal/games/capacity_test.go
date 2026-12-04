package games

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlayerBurstLeavesCoinCallbackCapacity(t *testing.T) {
	const secret = "test-webhook-key"
	svc := NewService(nil, Config{PlayerConcurrency: 2, RazorpayWebhookSecret: secret})
	handler := svc.Router()
	for range cap(svc.playerSlots) {
		svc.playerSlots <- struct{}{}
	}
	const requests = 400
	var rejected atomic.Int64
	var wg sync.WaitGroup
	for range requests {
		wg.Go(func() {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/games/launch", nil))
			if rec.Code == http.StatusServiceUnavailable && rec.Header().Get("Retry-After") != "" {
				rejected.Add(1)
			}
		})
	}

	// An authorization callback should be acknowledged without a database write.
	const payload = `{"event":"payment.authorized","payload":{"payment":{"entity":{"id":"pay_test","order_id":"order_test"}}}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/games/coins/webhook", strings.NewReader(payload))
	req.Header.Set("x-razorpay-signature", ComputeHMACSHA256(secret, payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	wg.Wait()
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"processed":false`) {
		t.Fatalf("callback did not reach its handler: %d %s", rec.Code, rec.Body.String())
	}
	if got := rejected.Load(); got != requests {
		t.Fatalf("expected %d prompt overload responses, got %d", requests, got)
	}
	<-svc.playerSlots
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/games/launch", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("player route did not recover: %d", rec.Code)
	}
}

type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOTTRequestConcurrencyIsBounded(t *testing.T) {
	const count = 4
	svc := NewService(nil, Config{MainAPIURL: "http://ott.example.test", OTTConcurrency: count})
	started := make(chan struct{}, count)
	release := make(chan struct{})
	svc.HTTP.Transport = testRoundTripper(func(r *http.Request) (*http.Response, error) {
		started <- struct{}{}
		select {
		case <-release:
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"id":1}`))}, nil
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	})
	results := make(chan error, count)
	for range count {
		go func() {
			var body map[string]any
			results <- svc.readMainAPI(context.Background(), "token", "/api/v1/auth/me", &body)
		}()
	}
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for range count {
		select {
		case <-started:
		case <-timer.C:
			close(release)
			t.Fatal("expected calls did not reach the OTT transport")
		}
	}
	var body map[string]any
	for range 100 {
		var busy *AppError
		if err := svc.readMainAPI(context.Background(), "token", "/api/v1/auth/me", &body); !errors.As(err, &busy) || busy.Status != http.StatusServiceUnavailable {
			close(release)
			t.Fatalf("extra demand was not rejected: %v", err)
		}
	}
	close(release)
	for range count {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
}

func TestOTTRequestBudgetRefills(t *testing.T) {
	budget := requestBudget{perSecond: 4, burst: 2}
	now := time.Now()
	if !budget.allow(now) || !budget.allow(now) || budget.allow(now) {
		t.Fatal("unexpected initial burst size")
	}
	if budget.allow(now.Add(249*time.Millisecond)) || !budget.allow(now.Add(250*time.Millisecond)) {
		t.Fatal("request budget did not refill at the configured rate")
	}
}

func TestGamesDoesNotDefaultToOTTDatabase(t *testing.T) {
	t.Setenv("GAMES_DATABASE_URL", " ")
	t.Setenv("DATABASE_URL", "postgres://test@ott.example.test/ott")
	if cfg := LoadConfig(); cfg.GamesDatabaseURL != "" {
		t.Fatal("games used the OTT database as a fallback")
	}
}

func TestGamesRefreshTokensCannotUseAccessRoutes(t *testing.T) {
	svc := NewService(nil, Config{JWTSecret: "test-api-shared-signing-key"})
	refresh, _, err := svc.Tokens.SignRefreshToken(5)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/games/coins/packs", nil)
	req.Header.Set("Authorization", "Bearer "+refresh)
	rec := httptest.NewRecorder()
	svc.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected refresh token rejection, got %d", rec.Code)
	}
}
