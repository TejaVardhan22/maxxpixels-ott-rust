BEGIN;

CREATE TABLE IF NOT EXISTS push_preferences (
    user_id BIGINT PRIMARY KEY,
    releases BOOLEAN NOT NULL DEFAULT TRUE,
    promotions BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS push_release_reminders (
    user_id BIGINT NOT NULL,
    content_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, content_id)
);

CREATE TABLE IF NOT EXISTS push_campaigns (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    image_url TEXT NOT NULL DEFAULT '',
    content_id BIGINT,
    category TEXT NOT NULL,
    audience TEXT NOT NULL,
    target_user_id BIGINT,
    language TEXT NOT NULL DEFAULT '',
    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expanded_at TIMESTAMPTZ,
    reminder_key TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS push_campaign_recipients (
    campaign_id BIGINT NOT NULL REFERENCES push_campaigns(id),
    user_id BIGINT NOT NULL,
    inbox_id BIGINT,
    state TEXT NOT NULL DEFAULT 'queued',
    attempts INT NOT NULL DEFAULT 0,
    accepted INT NOT NULL DEFAULT 0,
    failed INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    opened_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ,
    PRIMARY KEY (campaign_id, user_id)
);

ALTER TABLE push_campaign_recipients ADD COLUMN IF NOT EXISTS received_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_push_campaign_due ON push_campaigns (scheduled_at, id) WHERE expanded_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_push_recipients_due ON push_campaign_recipients (next_attempt_at) WHERE state IN ('queued', 'sending');
CREATE UNIQUE INDEX IF NOT EXISTS idx_push_recipient_inbox ON push_campaign_recipients (inbox_id) WHERE inbox_id IS NOT NULL;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maxxpixels_ott_runtime') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON push_preferences, push_release_reminders, push_campaigns, push_campaign_recipients TO maxxpixels_ott_runtime;
        GRANT USAGE, SELECT ON SEQUENCE push_campaigns_id_seq TO maxxpixels_ott_runtime;
    END IF;
END $$;

COMMIT;
