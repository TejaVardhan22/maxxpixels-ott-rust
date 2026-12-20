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
	if err := db.Exec(`INSERT INTO players (id, gamer_uid, user_id, external_id, name)
		VALUES ('91246534-9ce3-4c91-97f2-370437e439ab', ?, '42', 'mpx_42', 'Fixture:Player')`, gamerID).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewService(db, Config{
		JWTSecret: "local-jwt-signing-secret", PFFTenant: "maxxpixels", PFFSecret: "mock-pff-secret",
		RazorpayKeyID: "rzp_test_only", RazorpayKeySecret: secret, RazorpayCurrency: "INR",
		RazorpayWebhookSecret: "mock-webhook-signature-secret", PlayerTTLSeconds: 86400,
		CoinPacks: []CoinPack{{ID: "starter", Coins: 100, AmountINR: 1}},
	})
	var grantCalls, providerCoins int
	legacyGrants := map[string]string{
		"pay_legacy_purchase": "purchase_", "pay_legacy_recharge": "recharge_", "pay_legacy_local_only": "purchase_",
	}
	legacyGranted := make(map[string]bool)
	seenKeys := make(map[string]bool)
	var launchUser, launchDisplayName string
	paymentStatus := "authorized"
	svc.HTTP.CheckRedirect = nil
	svc.HTTP.Transport = testRoundTripper(func(req *http.Request) (*http.Response, error) {
		response := func(status int, payload string) *http.Response {
			return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(payload))}
		}
		if req.URL.String() == "https://api.razorpay.com/v1/payments/"+paymentID {
			key, password, authenticated := req.BasicAuth()
			if req.Method != http.MethodGet || !authenticated || key != "rzp_test_only" || password != secret {
				t.Fatal("Razorpay capture check must be authenticated server-side")
			}
			return response(http.StatusOK, mustJSON(map[string]any{
				"id": paymentID, "order_id": orderID, "currency": "INR", "amount": 100, "status": paymentStatus,
			})), nil
		}
		if req.Method != http.MethodPost {
			t.Fatalf("unexpected external request method %s", req.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		switch req.URL.String() {
		case "https://api.razorpay.com/v1/orders":
			if body["amount"] != float64(100) || body["currency"] != "INR" {
				t.Fatalf("Razorpay order was not created for the configured pack: %v", body)
			}
			return response(http.StatusOK, `{"id":"`+orderID+`","amount":100,"currency":"INR"}`), nil
		case "https://playforfun.in/api/public/coins/grant":
			key := req.Header.Get("Idempotency-Key")
			if req.Header.Get("x-pff-tenant") != "maxxpixels" ||
				req.Header.Get("x-pff-secret") != "mock-pff-secret" || req.Header.Get("Content-Type") != "application/json" {
				t.Fatal("grant request had incorrect headers")
			}
			if prefix, legacy := legacyGrants[key]; legacy {
				if _, hasName := body["displayName"]; hasName || body["reason"] != prefix+key || body["userId"] != launchUser || body["amount"] != float64(100) {
					t.Fatalf("legacy retry changed grant payload: %v", body)
				}
				legacyGranted[key] = true
				return response(http.StatusOK, `{"success":true}`), nil
			}
			grantCalls++
			if key != paymentID || body["userId"] != launchUser || body["amount"] != float64(100) ||
				body["reason"] != "recharge" || len(body) != 3 {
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
	launchDisplayName = launchURL.Query().Get("name")
	if launchDisplayName != "Fixture Player" {
		t.Fatalf("signed launch display name was %q", launchDisplayName)
	}
	order := request(http.MethodPost, "coins/order", `{"packId":"starter"}`, "")
	if order["razorpayOrderId"] != orderID {
		t.Fatalf("unexpected checkout order: %v", order)
	}
	checkout := mustJSON(map[string]string{
		"razorpayOrderId": orderID, "razorpayPaymentId": paymentID,
		"razorpaySignature": ComputeHMACSHA256(secret, orderID+"|"+paymentID),
	})
	awaitingCapture := request(http.MethodPost, "coins/verify", checkout, "")
	if awaitingCapture["paymentStatus"] != "PENDING_CAPTURE" || awaitingCapture["credited"] != false || grantCalls != 0 {
		t.Fatalf("an authorized payment must wait for capture: %v", awaitingCapture)
	}
	var beforeCapture int
	if err := db.Raw(`SELECT COUNT(*) FROM recharges WHERE reference = ?`, paymentID).Row().Scan(&beforeCapture); err != nil || beforeCapture != 0 {
		t.Fatalf("recharge before capture: count=%d err=%v", beforeCapture, err)
	}
	paymentStatus = "captured"
	verified := request(http.MethodPost, "coins/verify", checkout, "")
	if verified["paymentStatus"] != "CAPTURED" || verified["grantStatus"] != grantPending || verified["paymentId"] != paymentID || grantCalls != 0 {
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
	orderPaid := `{"event":"order.paid","payload":{"order":{"entity":{"id":"` + orderID + `"}},"payment":{"entity":{"id":"` + paymentID + `","order_id":"` + orderID + `","amount":100,"currency":"INR"}}}}`
	paidReplay := request(http.MethodPost, "coins/webhook", orderPaid, ComputeHMACSHA256(svc.Config.RazorpayWebhookSecret, orderPaid))
	if paidReplay["paymentId"] != paymentID || paidReplay["alreadyProcessed"] != true {
		t.Fatalf("order.paid must reuse the captured payment reference: %v", paidReplay)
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
		if attempt == 1 {
			if err := db.Exec(`UPDATE players SET name = 'Renamed Player' WHERE gamer_uid = ?`, gamerID).Error; err != nil {
				t.Fatal(err)
			}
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
	if err := db.Exec(`
		INSERT INTO recharges (player_id, coins, source, status, reference, payload)
		SELECT p.id, 100, 'RAZORPAY', 'PENDING_PFF_SYNC', fixture.reference, fixture.payload
		FROM players p CROSS JOIN (VALUES
			('pay_legacy_purchase', jsonb_build_object('pffRetryCount', 1)),
			('pay_legacy_recharge', jsonb_build_object('pffRetryCount', 1, 'pffGrantUserId', ?::text)),
			('pay_legacy_internal_id', jsonb_build_object('pffRetryCount', 1, 'pffGrantUserId', '42'))
		) AS fixture(reference, payload) WHERE p.gamer_uid = ?`, gamerID, gamerID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`
		INSERT INTO coin_orders (player_id, razorpay_order_id, payment_id, pack_id, coins, amount_paise, status, signature_verified)
		SELECT id, 'order_legacy_local_only', 'pay_legacy_local_only', 'starter', 100, 100, 'PAID', TRUE FROM players WHERE gamer_uid = ?`, gamerID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`
		INSERT INTO recharges (player_id, coins, source, status, reference)
		SELECT id, 100, 'RAZORPAY', 'CREDITED', 'pay_legacy_local_only' FROM players WHERE gamer_uid = ?`, gamerID).Error; err != nil {
		t.Fatal(err)
	}
	legacyCaptured := `{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_legacy_local_only","order_id":"order_legacy_local_only","amount":100,"currency":"INR"}}}}`
	recovered := request(http.MethodPost, "coins/webhook", legacyCaptured, ComputeHMACSHA256(svc.Config.RazorpayWebhookSecret, legacyCaptured))
	if recovered["grantStatus"] != grantPending || recovered["alreadyProcessed"] != true || recovered["credited"] != false {
		t.Fatalf("Rust local credit must only requeue the provider grant: %v", recovered)
	}
	svc.retryPendingPFFGrants(ctx, svc.HTTP)
	if len(legacyGranted) != len(legacyGrants) {
		t.Fatalf("not all legacy grants retried: %v", legacyGranted)
	}
	var mismatchedStatus string
	if err := db.Raw("SELECT status FROM recharges WHERE reference = 'pay_legacy_internal_id'").Row().Scan(&mismatchedStatus); err != nil {
		t.Fatal(err)
	}
	if mismatchedStatus != grantPending {
		t.Fatalf("legacy grant using the internal account ID should stay pending, got %s", mismatchedStatus)
	}

}
