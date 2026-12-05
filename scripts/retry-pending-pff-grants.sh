#!/usr/bin/env bash
set -euo pipefail

case "${1:---check}" in
  --check) enqueue=false ;;
  --retry) enqueue=true ;;
  *) echo "Usage: bash $0 [--check|--retry]" >&2; exit 2 ;;
esac
if (( $# > 1 )); then
  echo "Usage: bash $0 [--check|--retry]" >&2
  exit 2
fi

if [[ "$enqueue" == true ]]; then
  docker exec maxx-games sh -c '
    test -n "${PLAYFORFUN_TENANT_ID:-maxxpixels}" &&
    test -n "${PLAYFORFUN_SECRET:-${PFF_SECRET:-}}" &&
    wget -q -T 5 -O /dev/null "http://127.0.0.1:${GAMES_SERVICE_PORT:-${PORT:-8090}}/health"
  ' || { echo 'The Games worker or its PlayForFun configuration is unavailable.' >&2; exit 1; }
fi

docker exec -i -u postgres maxxpixels-postgres \
  psql -X -v ON_ERROR_STOP=1 -P pager=off -U postgres -d maxxpixels_games -v enqueue="$enqueue" <<'SQL'
WITH pending AS (
  SELECT r.id, r.reference, r.source, r.coins, r.payload,
         COALESCE(NULLIF(BTRIM(r.payload->>'pffGrantUserId'), ''),
                  NULLIF(BTRIM(p.gamer_uid), ''), NULLIF(BTRIM(p.user_id), '')) AS gamer_id,
         r.source = 'SUBSCRIPTION' OR EXISTS (
           SELECT 1 FROM coin_orders o
           WHERE o.payment_id = r.reference AND o.player_id = r.player_id AND o.coins = r.coins
             AND o.status = 'PAID' AND o.signature_verified
         ) AS verified,
         COALESCE(r.payload->>'pffRetryCount', '0') AS retry_text,
         COALESCE(NULLIF(r.payload->>'pffLastRetryAt', ''), '-infinity') AS attempt_text
  FROM recharges r
  LEFT JOIN players p ON p.id = r.player_id
  WHERE r.status = 'PENDING_PFF_SYNC'
), reviewed AS (
  SELECT pending.*,
         CASE WHEN pg_input_is_valid(retry_text, 'integer') THEN retry_text::int END AS attempts,
         CASE WHEN pg_input_is_valid(attempt_text, 'timestamp with time zone') THEN attempt_text::timestamptz END AS last_attempt
  FROM pending
), classified AS (
  SELECT reviewed.*,
         CASE
           WHEN source NOT IN ('RAZORPAY', 'SUBSCRIPTION') THEN 'Unsupported source'
           WHEN NULLIF(BTRIM(reference), '') IS NULL OR coins <= 0 OR gamer_id IS NULL THEN 'Missing grant details'
           WHEN NOT verified THEN 'Paid order not verified'
           WHEN attempts IS NULL OR attempts < 0 OR last_attempt IS NULL THEN 'Invalid retry metadata'
           WHEN last_attempt >= now() - interval '5 minutes' THEN 'Retry cooldown'
           WHEN attempts < 5 THEN 'Worker retry scheduled'
           ELSE 'Retry limit reached'
         END AS action
  FROM reviewed
), claimed AS (
  SELECT r.id
  FROM recharges r JOIN classified c ON c.id = r.id
  WHERE :'enqueue'::boolean AND c.action = 'Retry limit reached' AND r.status = 'PENDING_PFF_SYNC'
    AND r.payload IS NOT DISTINCT FROM c.payload
  FOR UPDATE OF r SKIP LOCKED
), queued AS (
  UPDATE recharges r
  SET payload = r.payload || jsonb_build_object('pffRetryCount', 4, 'pffBatchRequeuedAt', now())
  FROM claimed c
  WHERE r.id = c.id
  RETURNING r.id
)
SELECT c.reference, c.source, c.coins, c.attempts,
       NULLIF(c.last_attempt, '-infinity'::timestamptz) AS last_attempt,
       CASE
         WHEN q.id IS NOT NULL THEN 'One more worker attempt enabled'
         WHEN :'enqueue'::boolean AND c.action = 'Retry limit reached' THEN 'Record changed or busy'
         ELSE c.action
       END AS action,
       COALESCE(
         substring(c.payload->>'pffGrantError' FROM 'HTTP [0-9]{3}'),
         CASE
           WHEN c.payload->>'pffGrantError' ~* 'timeout|deadline exceeded' THEN 'Timeout'
           WHEN COALESCE(c.payload->>'pffGrantError', '') <> '' THEN 'Other error'
         END
       ) AS last_error
FROM classified c
LEFT JOIN queued q ON q.id = c.id
ORDER BY c.id;

SELECT reference, source, coins, status, payload->>'pffBatchRequeuedAt' AS batch_requeued_at
FROM recharges
WHERE status = 'SYNCED'
  AND CASE WHEN pg_input_is_valid(payload->>'pffBatchRequeuedAt', 'timestamp with time zone')
        THEN (payload->>'pffBatchRequeuedAt')::timestamptz >= now() - interval '1 day'
        ELSE false END
ORDER BY id;
SQL
