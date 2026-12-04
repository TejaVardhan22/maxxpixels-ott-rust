BEGIN;

CREATE TABLE IF NOT EXISTS public.content_view_events (
    event_id TEXT PRIMARY KEY,
    content_id BIGINT NOT NULL,
    user_id BIGINT,
    viewer_key TEXT NOT NULL,
    session_id TEXT,
    event_type VARCHAR(32) DEFAULT 'start',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.dashboard_events (
    id BIGSERIAL PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('content.view', 'payment.changed')),
    event_key TEXT UNIQUE,
    content_id BIGINT,
    user_id BIGINT,
    viewer_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ,
    applied_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS dashboard_events_unpublished ON public.dashboard_events (id) WHERE published_at IS NULL;
CREATE INDEX IF NOT EXISTS dashboard_events_unapplied ON public.dashboard_events (id) WHERE applied_at IS NULL;
CREATE INDEX IF NOT EXISTS dashboard_events_payments_applied ON public.dashboard_events (applied_at DESC)
    WHERE kind = 'payment.changed' AND applied_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_content_view_events_playback_time ON public.content_view_events (created_at)
    WHERE event_type = 'playback';

CREATE OR REPLACE FUNCTION public.queue_dashboard_payment_change() RETURNS TRIGGER
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF (NEW.status, NEW.amount, NEW.refunded_amount, NEW.currency, NEW.paid_at)
           IS NOT DISTINCT FROM (OLD.status, OLD.amount, OLD.refunded_amount, OLD.currency, OLD.paid_at) THEN
            RETURN NEW;
        END IF;
    END IF;
    INSERT INTO public.dashboard_events (kind) VALUES ('payment.changed');
    RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS dashboard_payment_change ON public.payments;
CREATE TRIGGER dashboard_payment_change
AFTER INSERT OR UPDATE OF status, amount, refunded_amount, currency, paid_at ON public.payments
FOR EACH ROW EXECUTE FUNCTION public.queue_dashboard_payment_change();

DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'maxxpixels_ott_runtime') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON public.dashboard_events TO maxxpixels_ott_runtime;
        GRANT USAGE, SELECT ON SEQUENCE public.dashboard_events_id_seq TO maxxpixels_ott_runtime;
        GRANT SELECT, INSERT ON public.content_view_events TO maxxpixels_ott_runtime;
    END IF;
END
$$;

COMMIT;
