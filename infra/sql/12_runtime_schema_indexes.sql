-- Run as the owner of the existing OTT tables, not the API runtime role.
-- Do not wrap this file in BEGIN/COMMIT: CONCURRENTLY needs its own transaction.
-- If existing webhook event IDs are duplicated, the unique index will fail;
-- investigate the duplicates rather than deleting payment events automatically.
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_webhook_events_provider_event
    ON public.webhook_events(provider, event_id)
    WHERE event_id IS NOT NULL AND event_id <> '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_app_error_logs_created
    ON public.app_error_logs(created_at DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_app_error_logs_app
    ON public.app_error_logs(app);
