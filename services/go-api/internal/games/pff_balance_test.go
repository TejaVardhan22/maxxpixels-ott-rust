package games

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func pffBalanceTestService(handler func(*http.Request) (int, string)) (*Service, *int32) {
	var calls int32
	svc := NewService(nil, Config{PFFTenant: "maxxpixels", PFFSecret: "test-secret"})
	svc.HTTP.Transport = testRoundTripper(func(req *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		status, body := handler(req)
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    req,
		}, nil
	})
	return svc, &calls
}

func TestLivePFFBalance_SuccessHeadersAndCache(t *testing.T) {
	uid := "gamer-12"
	player := &Player{UserID: "12", GamerUID: &uid}
	svc, calls := pffBalanceTestService(func(req *http.Request) (int, string) {
		if req.Method != http.MethodGet || req.URL.Path != pffBalancePath || req.URL.Query().Get("userId") != uid {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		if req.Header.Get("x-pff-tenant") != "maxxpixels" || req.Header.Get("x-pff-secret") != "test-secret" {
			t.Fatalf("missing PFF auth headers")
		}
		if req.Header.Get("Idempotency-Key") != "" {
			t.Fatalf("balance GET must not send Idempotency-Key")
		}
		return 200, `{"success":true,"userId":"gamer-12","balance":1300}`
	})

	bal, notFound, _, ok := svc.LivePFFBalance(context.Background(), player)
	if !ok || notFound || bal != 1300 {
		t.Fatalf("expected live balance 1300, got bal=%d notFound=%v ok=%v", bal, notFound, ok)
	}
	// Second read within TTL is served from cache (protects the shared 60/min limit).
	if bal, _, _, ok := svc.LivePFFBalance(context.Background(), player); !ok || bal != 1300 {
		t.Fatalf("expected cached balance 1300, got %d ok=%v", bal, ok)
	}
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("expected 1 upstream call due to caching, got %d", got)
	}
}

func TestLivePFFBalance_NotFoundAndRateLimitFallBack(t *testing.T) {
	uid := "MPXG99"
	player := &Player{UserID: "99", GamerUID: &uid}
	svc, _ := pffBalanceTestService(func(*http.Request) (int, string) {
		return 404, `{"success":false,"error":"Player not found"}`
	})
	if _, notFound, _, ok := svc.LivePFFBalance(context.Background(), player); ok || !notFound {
		t.Fatalf("expected 404 to report notFound and fall back, ok=%v notFound=%v", ok, notFound)
	}

	otherUID := "MPXG100"
	otherPlayer := &Player{UserID: "100", GamerUID: &otherUID}
	svc, calls := pffBalanceTestService(func(*http.Request) (int, string) {
		return 429, `{"success":false,"error":"Too many requests"}`
	})
	if _, _, _, ok := svc.LivePFFBalance(context.Background(), player); ok {
		t.Fatalf("expected 429 to fall back to local balance")
	}
	// After a 429, further reads back off without calling PlayforFun.
	if _, _, _, ok := svc.LivePFFBalance(context.Background(), otherPlayer); ok {
		t.Fatalf("expected backoff fallback after 429")
	}
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("expected no upstream calls during 429 backoff, got %d", got)
	}

	svc, _ = pffBalanceTestService(func(*http.Request) (int, string) {
		return 200, `{"success":true,"userId":"someone-else","balance":5}`
	})
	if _, _, _, ok := svc.LivePFFBalance(context.Background(), player); ok {
		t.Fatalf("expected mismatched userId response to be rejected")
	}
}

func TestLivePFFBalance_MissingGamerUIDSkipsUpstream(t *testing.T) {
	svc, calls := pffBalanceTestService(func(*http.Request) (int, string) {
		t.Fatal("must not send the internal user ID to PlayforFun")
		return 0, ""
	})
	if _, _, _, ok := svc.LivePFFBalance(context.Background(), &Player{UserID: "1"}); ok {
		t.Fatal("expected the local balance when the gamer UID is missing")
	}
	if got := atomic.LoadInt32(calls); got != 0 {
		t.Fatalf("expected no upstream calls, got %d", got)
	}
}

func TestLivePFFBalance_UnconfiguredSkipsUpstream(t *testing.T) {
	svc := NewService(nil, Config{PFFTenant: "maxxpixels"})
	svc.HTTP.Transport = testRoundTripper(func(*http.Request) (*http.Response, error) {
		t.Fatalf("must not call PlayforFun without a secret")
		return nil, nil
	})
	uid := "MPXG1"
	if _, _, _, ok := svc.LivePFFBalance(context.Background(), &Player{UserID: "1", GamerUID: &uid}); ok {
		t.Fatalf("expected fallback when PFF secret is not configured")
	}
}
