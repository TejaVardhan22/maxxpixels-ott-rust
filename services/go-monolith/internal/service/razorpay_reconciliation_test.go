package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type reconciliationTestRepo struct {
	repositories.CommerceAdminRepository
	charges []repositories.RazorpaySubscriptionCharge
}

func (r *reconciliationTestRepo) ApplyRazorpaySubscriptionCharge(_ context.Context, charge repositories.RazorpaySubscriptionCharge) (repositories.RazorpayChargeResult, error) {
	r.charges = append(r.charges, charge)
	return repositories.RazorpayChargeResult{Recorded: true}, nil
}

func TestRazorpayReconciliationChecksCurrentPaymentAndSkipsUnpaidInvoices(t *testing.T) {
	t.Setenv("RAZORPAY_KEY_ID", "test-key")
	t.Setenv("RAZORPAY_KEY_SECRET", "test-secret")
	now := time.Now().UTC().Truncate(time.Second)
	paidThrough := now.AddDate(0, 1, 0)
	invoices := []map[string]any{
		{"id": "inv_refunded", "subscription_id": "sub_test", "payment_id": "pay_refunded", "status": "paid", "amount_paid": 29000, "currency": "INR", "paid_at": now.Unix(), "billing_end": paidThrough.Unix()},
		{"id": "inv_due", "subscription_id": "sub_test", "payment_id": "pay_due", "status": "issued", "amount_due": 29000},
		{"id": "inv_renewal", "subscription_id": "sub_test", "payment_id": "pay_renewal", "status": "paid", "amount_paid": 29000, "currency": "INR", "paid_at": now.Add(-time.Minute).Unix(), "billing_end": paidThrough.Unix()},
		{"id": "inv_initial", "subscription_id": "sub_test", "payment_id": "pay_initial", "status": "paid", "amount_paid": 9900, "currency": "INR", "paid_at": now.AddDate(0, -1, -1).Unix(), "billing_end": now.Add(-time.Hour).Unix()},
	}
	repo := &reconciliationTestRepo{}
	s := &CommerceDomainService{repo: repo, httpClient: &http.Client{Transport: testHTTPTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.Host != "api.razorpay.com" {
			t.Fatalf("unexpected gateway request %s %s", req.Method, req.URL)
		}
		var response any
		switch req.URL.Path {
		case "/v1/invoices":
			if req.URL.Query().Get("subscription_id") != "sub_test" {
				t.Fatal("invoice request missing subscription ID")
			}
			response = map[string]any{"items": invoices}
		case "/v1/payments/pay_renewal":
			response = map[string]any{"id": "pay_renewal", "amount": 29000, "currency": "INR", "status": "captured", "method": "upi"}
		case "/v1/payments/pay_refunded":
			response = map[string]any{"id": "pay_refunded", "status": "refunded"}
		default:
			t.Fatalf("unexpected gateway path %q", req.URL.Path)
		}
		body, err := json.Marshal(response)
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})}}

	count, err := s.reconcileRazorpaySubscription(t.Context(), "sub_test")
	if err != nil || count != 2 {
		t.Fatalf("reconciliation recorded %d payments, err = %v", count, err)
	}
	first, renewal := repo.charges[0], repo.charges[1]
	if !first.Initial || first.PaymentID != "pay_initial" || first.AmountPaise != 9900 || renewal.Initial ||
		renewal.PaymentID != "pay_renewal" || renewal.AmountPaise != 29000 || !renewal.PeriodEnd.Equal(paidThrough) {
		t.Fatalf("unexpected charges: %+v", repo.charges)
	}
}
