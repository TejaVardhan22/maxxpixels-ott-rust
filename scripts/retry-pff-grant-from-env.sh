#!/usr/bin/env bash
set +x
set -euo pipefail

order_id=order_U7vYuVyv9H4BHf
payment_id=pay_U7vZ4svagoFEZh
expected_coins=100
grant_url=https://playforfun.in/api/public/coins/grant

query() {
  docker exec -i -u postgres maxxpixels-postgres \
    psql -XAtq -F '|' -v ON_ERROR_STOP=1 -U postgres -d maxxpixels_games \
      -v order_id="$order_id" -v payment_id="$payment_id" -v expected_coins="$expected_coins"
}

command -v curl >/dev/null
command -v python3 >/dev/null
row=$(query <<'SQL'
SELECT r.status, json_strip_nulls(json_build_object(
  'userId', COALESCE(NULLIF(BTRIM(r.payload->>'pffGrantUserId'), ''),
                     NULLIF(BTRIM(p.gamer_uid), ''), NULLIF(BTRIM(p.user_id), '')),
  'amount', r.coins,
  'reason', COALESCE(r.payload->>'pffGrantReason', CASE
    WHEN r.payload->>'pffGrantUserId' IS NOT NULL THEN 'recharge_' || r.reference
    ELSE 'purchase_' || r.reference END),
  'displayName', CASE
    WHEN r.payload->>'pffGrantReason' IS NOT NULL THEN r.payload->>'pffGrantDisplayName'
    WHEN r.payload->>'pffGrantUserId' IS NULL
     AND COALESCE((r.payload->>'pffRetryCount')::int, 0) = 0
     AND COALESCE(r.payload->>'pffGrantError', '') = '' THEN
      COALESCE(NULLIF(BTRIM(REPLACE(p.name, ':', ' ')), ''), NULLIF(p.display_name, ''), 'maxpx_player')
    END
))
FROM recharges AS r
JOIN coin_orders AS o ON o.payment_id = r.reference AND o.player_id = r.player_id
JOIN players AS p ON p.id = r.player_id
WHERE o.razorpay_order_id = :'order_id' AND o.status = 'PAID' AND o.signature_verified
  AND o.coins = :'expected_coins'::int AND r.coins = o.coins
  AND r.reference = :'payment_id' AND r.source = 'RAZORPAY';
SQL
)

IFS='|' read -r status body <<< "$row"
case "$status" in
  SYNCED) echo "$payment_id is already marked synced. No grant sent."; exit 0 ;;
  PENDING_PFF_SYNC) ;;
  *) echo "No matching pending paid recharge for $payment_id." >&2; exit 1 ;;
esac

if ! printf '%s' "$body" | python3 -c 'import json, sys; sys.exit(not json.load(sys.stdin).get("userId"))'; then
  echo 'The paid recharge has no game-launch user ID.' >&2
  exit 1
fi

# Read only the two configured PlayForFun values from the running Games service.
tenant=$(docker exec maxx-games sh -c 'printf "%s" "${PLAYFORFUN_TENANT_ID:-maxxpixels}"')
secret=$(docker exec maxx-games sh -c 'printf "%s" "${PLAYFORFUN_SECRET:-${PFF_SECRET:-}}"')

if [[ -z "$tenant" || -z "$secret" || "$tenant$secret" =~ [[:cntrl:]] ]]; then
  echo 'PlayForFun credentials are missing or invalid in the Games container environment.' >&2
  exit 1
fi

curl_setting() {
  local value=$2
  value=${value//\\/\\\\}
  value=${value//\"/\\\"}
  printf '%s = "%s"\n' "$1" "$value"
}

umask 077
response_file=$(mktemp)
trap 'rm -f -- "$response_file"' EXIT

printf 'POST %s with payment %s\n' "$grant_url" "$payment_id"
if ! status_code=$({
  curl_setting header 'Content-Type: application/json'
  curl_setting header "x-pff-tenant: $tenant"
  curl_setting header "x-pff-secret: $secret"
  curl_setting header "Idempotency-Key: $payment_id"
  curl_setting data-binary "$body"
} | curl --disable --config - --silent --show-error --proto '=https' \
    --max-redirs 0 --connect-timeout 8 --max-time 30 --max-filesize 65536 \
    --output "$response_file" --write-out '%{http_code}' "$grant_url"); then
  echo 'The PlayForFun request did not complete. The same payment key can be retried.' >&2
  exit 1
fi
unset secret tenant
printf 'PlayForFun returned HTTP %s.\n' "$status_code"

if [[ "$status_code" != 200 ]] || ! python3 -c '
import json, sys
try:
    result = json.load(sys.stdin)
except (ValueError, UnicodeError):
    sys.exit(1)
sys.exit(not (isinstance(result, dict) and result.get("success") is True))
' < "$response_file"; then
  echo 'PlayForFun did not confirm the credit. The recharge was left pending.' >&2
  exit 1
fi

if ! recorded=$(query <<'SQL'
UPDATE recharges AS r
SET status = 'SYNCED',
    payload = (COALESCE(r.payload, '{}'::jsonb) - 'pffGrantError')
      || jsonb_build_object('pffGrant', jsonb_build_object('success', true), 'pffGrantRetried', true)
FROM coin_orders AS o
WHERE o.razorpay_order_id = :'order_id' AND o.status = 'PAID' AND o.signature_verified
  AND o.payment_id = r.reference AND o.player_id = r.player_id
  AND o.coins = :'expected_coins'::int AND r.coins = o.coins
  AND r.reference = :'payment_id' AND r.source = 'RAZORPAY' AND r.status = 'PENDING_PFF_SYNC';

SELECT r.status
FROM recharges AS r
JOIN coin_orders AS o ON o.payment_id = r.reference AND o.player_id = r.player_id
WHERE o.razorpay_order_id = :'order_id' AND o.status = 'PAID' AND o.signature_verified
  AND o.coins = :'expected_coins'::int AND r.coins = o.coins
  AND r.reference = :'payment_id' AND r.source = 'RAZORPAY';
SQL
) || [[ "$recorded" != SYNCED ]]; then
  echo 'PlayForFun confirmed the credit, but the local sync status could not be saved.' >&2
  exit 1
fi

printf 'PlayForFun confirmed %s coins for %s. Games recharge status: SYNCED.\n' "$expected_coins" "$payment_id"
