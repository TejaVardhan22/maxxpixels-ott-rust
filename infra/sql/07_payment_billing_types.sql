BEGIN;

ALTER TABLE payments
    ADD COLUMN IF NOT EXISTS provider_subscription_id TEXT,
    ADD COLUMN IF NOT EXISTS billing_type TEXT;

COMMIT;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_payments_provider_payment_id
    ON payments (provider_payment_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_payment_orders_razorpay_subscription_id
    ON payment_orders (subscription_id) WHERE UPPER(provider) = 'RAZORPAY';
