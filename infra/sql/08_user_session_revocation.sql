-- Run as the owner of the existing OTT users table before deploying the API.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE public.users ADD COLUMN IF NOT EXISTS sessions_revoked_at TIMESTAMPTZ;

COMMIT;
