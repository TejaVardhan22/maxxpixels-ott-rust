-- +goose Up
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS rent_price NUMERIC(10,2) NOT NULL DEFAULT 0;
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS validity_hours INTEGER NOT NULL DEFAULT 0;
ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS episode_id BIGINT REFERENCES episodes(id);
ALTER TABLE content_purchases ADD COLUMN IF NOT EXISTS episode_id BIGINT REFERENCES episodes(id);
CREATE INDEX IF NOT EXISTS idx_content_purchases_episode_scope ON content_purchases(user_id, content_id, episode_id);
-- +goose Down
-- Intentionally forward-only: dropping the episode scope would turn paid
-- episode rentals into whole-series rentals. Review and migrate entitlements
-- explicitly before any rollback.
SELECT 1;
