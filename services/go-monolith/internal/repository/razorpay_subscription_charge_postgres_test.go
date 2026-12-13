package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRazorpayChargeRequiresLocalOrderPostgres(t *testing.T) {
	dsn := os.Getenv("MAXX_RAZORPAY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAXX_RAZORPAY_TEST_DATABASE_URL for a disposable PostgreSQL database")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Database != "maxx_razorpay_test" {
		t.Fatal("integration test requires a disposable maxx_razorpay_test database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	now := time.Now().UTC().Truncate(time.Second)
	for _, ddl := range []string{
		`CREATE TABLE payment_orders (
			id BIGSERIAL PRIMARY KEY, order_id TEXT UNIQUE NOT NULL, user_id BIGINT NOT NULL,
			plan_id BIGINT, order_type TEXT, provider TEXT, status TEXT, subscription_id TEXT,
			amount NUMERIC(10,2), original_amount NUMERIC(10,2), final_amount NUMERIC(10,2),
			discount_amount NUMERIC(10,2), currency TEXT, created_at TIMESTAMPTZ, updated_at TIMESTAMPTZ)`,
		`CREATE TABLE payments (
			id BIGSERIAL PRIMARY KEY, payment_order_id BIGINT NOT NULL REFERENCES payment_orders(id),
			provider_payment_id TEXT UNIQUE, payment_id TEXT NOT NULL, provider_subscription_id TEXT,
			billing_type TEXT, order_id TEXT, provider_order_id TEXT, transaction_id TEXT, payment_method TEXT,
			user_id BIGINT NOT NULL, provider TEXT, amount NUMERIC(10,2), currency TEXT, status TEXT,
			paid_at TIMESTAMPTZ, created_at TIMESTAMPTZ)`,
		`CREATE TABLE subscriptions (
			id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL, plan_id BIGINT NOT NULL, status TEXT,
			razorpay_subscription_id TEXT, end_date TIMESTAMPTZ, updated_at TIMESTAMPTZ)`,
		`CREATE TABLE plans (id BIGINT PRIMARY KEY, currency TEXT)`,
		`INSERT INTO plans (id, currency) VALUES (7, 'INR')`,
		`INSERT INTO payment_orders (order_id, user_id, plan_id, provider, status, subscription_id, currency)
			VALUES ('checkout', 42, 7, 'RAZORPAY', 'PAID', 'sub_fixture', 'INR')`,
		`INSERT INTO subscriptions (user_id, plan_id, status, razorpay_subscription_id)
			VALUES (42, 7, 'ACTIVE', 'sub_fixture'), (43, 7, 'ACTIVE', 'sub_legacy')`,
	} {
		if err := tx.Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}

	repo := &commerceGormRepo{db: tx, schema: NewSchemaHelper(tx)}
	periodEnd := now.AddDate(0, 1, 0)
	charge := repositories.RazorpaySubscriptionCharge{
		SubscriptionID: "sub_fixture", PaymentID: "pay_fixture", AmountPaise: 14901,
		PaidAt: now, PeriodEnd: periodEnd, Currency: "INR",
	}
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		result, err := repo.ApplyRazorpaySubscriptionCharge(ctx, charge)
		if err != nil || result.Recorded != (i == 0) {
			t.Fatalf("renewal delivery %d: %v, %v", i, result, err)
		}
	}
	legacy := charge
	legacy.SubscriptionID, legacy.PaymentID, legacy.Failed = "sub_legacy", "pay_legacy", true
	if _, err := repo.ApplyRazorpaySubscriptionCharge(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	legacy.Failed = false
	if _, err := repo.ApplyRazorpaySubscriptionCharge(ctx, legacy); err != nil {
		t.Fatal(err)
	}

	var rows []struct {
		PaymentID, OrderID, OrderStatus, BillingType string
		PlanID                                       int64
		Amount                                       float64
	}
	if err := tx.Raw(`
		SELECT p.payment_id, o.order_id, o.status AS order_status, p.billing_type, o.plan_id, p.amount
		FROM payments p JOIN payment_orders o ON o.id = p.payment_order_id
		ORDER BY p.payment_id`).Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected one payment per charge, got %+v", rows)
	}
	for _, row := range rows {
		if row.OrderID != "razorpay_charge_"+row.PaymentID || row.OrderStatus != "PAID" ||
			row.BillingType != "AUTOPAY_RENEWAL" || row.PlanID != 7 || row.Amount != 149.01 {
			t.Fatalf("unexpected payment or order: %+v", row)
		}
	}
	var paidThrough int64
	if err := tx.Table("subscriptions").Where("end_date = ?", periodEnd).Count(&paidThrough).Error; err != nil || paidThrough != 2 {
		t.Fatalf("expected both paid-through dates to advance, count=%d error=%v", paidThrough, err)
	}
	var checkoutStatus string
	if err := tx.Table("payment_orders").Select("status").Where("order_id = 'checkout'").Scan(&checkoutStatus).Error; err != nil || checkoutStatus != "PAID" {
		t.Fatalf("checkout was modified: %q, %v", checkoutStatus, err)
	}
}
