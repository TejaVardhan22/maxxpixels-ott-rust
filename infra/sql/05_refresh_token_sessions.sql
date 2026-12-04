-- Run as the owner of the existing OTT refresh_tokens table.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE public.refresh_tokens
    ADD COLUMN IF NOT EXISTS session_id TEXT,
    ADD COLUMN IF NOT EXISTS token_hash TEXT,
    ADD COLUMN IF NOT EXISTS device_id TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_session_id
    ON public.refresh_tokens (session_id) WHERE session_id IS NOT NULL;

COMMIT;
