package games

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCoinRechargeRetriesAgainstMockProvider(t *testing.T) {
	dsn := os.Getenv("MAXX_GAMES_RECHARGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_GAMES_RECHARGE_TEST_DATABASE_URL for a disposable PostgreSQL database")
	}
	parsed, err := pgx.ParseConfig(dsn)
	if err != nil || parsed.Database != "maxx_games_recharge_test" || parsed.Host != "127.0.0.1" {
		t.Fatal("test requires a disposable local maxx_games_recharge_test database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	const (
		gamerID   = "MPXGLOCALFIXTURE"
		orderID   = "order_local_recharge"
		paymentID = "pay_local_recharge"
		secret    = "mock-razorpay-signature-secret"
	)
	if err := db.Exec(`INSERT INTO players (id, gamer_uid, user_id, external_id)
		VALUES ('91246534-9ce3-4c91-97f2-370437e439ab', ?, '42', 'mpx_42')`, gamerID).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewService(db, Config{
		JWTSecret: "local-jwt-signing-secret", PFFTenant: "maxxpixels", PFFSecret: "mock-pff-secret",
		RazorpayKeyID: "rzp_test_only", RazorpayKeySecret: secret, RazorpayCurrency: "INR",
		RazorpayWebhookSecret: "mock-webhook-signature-secret", PlayerTTLSeconds: 86400,
		CoinPacks: []CoinPack{{ID: "starter", Coins: 100, AmountINR: 1}},
	})
	var grantCalls, providerCoins int
	seenKeys := make(map[string]bool)
	launchUser := ""
	svc.HTTP.CheckRedirect = nil
	svc.HTTP.Transport = testRoundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			t.Fatalf("unexpected external request method %s", req.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		response := func(status int, payload string) *http.Response {
			return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(payload))}
		}
		switch req.URL.String() {
		case "https://api.razorpay.com/v1/orders":
			if body["amount"] != float64(100) || body["currency"] != "INR" {
				t.Fatalf("Razorpay order was not created for the configured pack: %v", body)
			}
			return response(http.StatusOK, `{"id":"`+orderID+`","amount":100,"currency":"INR"}`), nil
		case "https://playforfun.in/api/public/coins/grant":
			grantCalls++
			key := req.Header.Get("Idempotency-Key")
			if key != paymentID || req.Header.Get("x-pff-tenant") != "maxxpixels" ||
				req.Header.Get("x-pff-secret") != "mock-pff-secret" || req.Header.Get("Content-Type") != "application/json" {
				t.Fatal("grant request had incorrect headers")
			}
			if body["userId"] != launchUser || body["amount"] != float64(100) || body["reason"] != "recharge_"+paymentID {
				t.Fatalf("incorrect grant payload %v", body)
			}
			switch grantCalls {
			case 1:
				redirect := response(http.StatusTemporaryRedirect, "")
				redirect.Header.Set("Location", "https://www.playforfun.in/api/public/coins/grant")
				return redirect, nil
			case 2:
				return response(http.StatusOK, `{"success":false}`), nil
			}
			if !seenKeys[key] {
				providerCoins += 100
				seenKeys[key] = true
				return nil, context.DeadlineExceeded
			}
			return response(http.StatusOK, `{"success":true}`), nil
		default:
			t.Fatalf("unexpected external URL: %s", req.URL)
			return nil, nil
		}
	})
	token, err := svc.Tokens.SignAccessToken(42, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	router := svc.Router()
	request := func(method, path, body, signature string) map[string]any {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/games/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-razorpay-signature", signature)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", path, res.Code, res.Body.String())
		}
		var envelope struct{ Data map[string]any }
		if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		return envelope.Data
	}
	launch := request(http.MethodGet, "playforfun/launch", "", "")
	launchURL, err := url.Parse(probeStr(launch, "launchUrl"))
	if err != nil || launchURL.Query().Get("user") != gamerID {
		t.Fatalf("launch user does not match the gamer: %v", err)
	}
	launchUser = launchURL.Query().Get("user")
	order := request(http.MethodPost, "coins/order", `{"packId":"starter"}`, "")
	if order["razorpayOrderId"] != orderID {
		t.Fatalf("unexpected checkout order: %v", order)
	}
	checkout := mustJSON(map[string]string{
		"razorpayOrderId": orderID, "razorpayPaymentId": paymentID,
		"razorpaySignature": ComputeHMACSHA256(secret, orderID+"|"+paymentID),
	})
	verified := request(http.MethodPost, "coins/verify", checkout, "")
	if verified["grantStatus"] != grantPending || verified["paymentId"] != paymentID || grantCalls != 0 {
		t.Fatalf("checkout must return after queuing the grant: %v; calls=%d", verified, grantCalls)
	}
	select {
	case <-svc.pffGrantWake:
	default:
		t.Fatal("checkout did not wake the grant worker")
	}
	webhook := `{"event":"payment.captured","payload":{"payment":{"entity":{"id":"` + paymentID + `","order_id":"` + orderID + `","amount":100,"currency":"INR"}}}}`
	duplicate := request(http.MethodPost, "coins/webhook", webhook, ComputeHMACSHA256(svc.Config.RazorpayWebhookSecret, webhook))
	if duplicate["alreadyProcessed"] != true || duplicate["grantStatus"] != grantPending {
		t.Fatalf("duplicate checkout and webhook did not share the same grant: %v", duplicate)
	}
	for attempt := 1; attempt <= 4; attempt++ {
		svc.retryPendingPFFGrants(ctx, svc.HTTP)
		var status string
		if err := db.Raw(`SELECT status FROM recharges WHERE reference = ?`, paymentID).Row().Scan(&status); err != nil {
			t.Fatal(err)
		}
		want := grantPending
		if attempt == 4 {
			want = grantSynced
		}
		if status != want || grantCalls != attempt {
			t.Fatalf("attempt %d: status=%s calls=%d, want %s", attempt, status, grantCalls, want)
		}
		if err := db.Exec(`UPDATE recharges SET payload = payload || jsonb_build_object('pffLastRetryAt', now() - interval '6 minutes') WHERE reference = ?`, paymentID).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc.retryPendingPFFGrants(ctx, svc.HTTP)
	replay := request(http.MethodPost, "coins/verify", checkout, "")
	if replay["grantStatus"] != grantSynced || replay["alreadyProcessed"] != true || grantCalls != 4 || providerCoins != 100 {
		t.Fatalf("incorrect result after replay: %v; calls=%d vendor coins=%d", replay, grantCalls, providerCoins)
	}
	var localCoins, ledgerEntries int
	if err := db.Raw(`SELECT coins, (SELECT COUNT(*) FROM coin_transactions WHERE reference = ?) FROM players WHERE gamer_uid = ?`, paymentID, gamerID).Row().Scan(&localCoins, &ledgerEntries); err != nil {
		t.Fatal(err)
	}
	if localCoins != 100 || ledgerEntries != 1 {
		t.Fatalf("local wallet contains %d coins and %d ledger entries", localCoins, ledgerEntries)
	}
}
