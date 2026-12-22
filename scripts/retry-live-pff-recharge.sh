#!/usr/bin/env bash
set -euo pipefail

order_id=order_U7vYuVyv9H4BHf
payment_id=pay_U7vZ4svagoFEZh
expected_coins=100
games_container=maxx-games
games_health=https://api.maxxpixels.com/api/v1/games/health

query() {
  docker exec -i -u postgres maxxpixels-postgres \
    psql -XAtq -F '|' -v ON_ERROR_STOP=1 -U postgres -d maxxpixels_games \
      -v order_id="$order_id" -v payment_id="$payment_id" -v expected_coins="$expected_coins"
}

read_recharge() {
  local row
  row=$(query <<'SQL'
SELECT r.status, COALESCE((r.payload->>'pffRetryCount')::int, 0)
FROM recharges AS r
JOIN coin_orders AS o ON o.payment_id = r.reference AND o.player_id = r.player_id
WHERE o.razorpay_order_id = :'order_id' AND o.status = 'PAID'
  AND r.reference = :'payment_id' AND r.source = 'RAZORPAY' AND r.coins = :'expected_coins'::int;
SQL
  ) || return 1
  if [[ -z "$row" ]]; then
    echo "No matching paid ${expected_coins}-coin recharge for $payment_id." >&2
    return 1
  fi
  IFS='|' read -r status attempts <<< "$row"
}

allow_one_attempt() {
  query <<'SQL'
UPDATE recharges AS r
SET payload = jsonb_set(r.payload, '{pffRetryCount}', '4'::jsonb)
FROM coin_orders AS o
WHERE o.razorpay_order_id = :'order_id' AND o.status = 'PAID'
  AND o.payment_id = r.reference AND o.player_id = r.player_id
  AND r.reference = :'payment_id' AND r.source = 'RAZORPAY' AND r.coins = :'expected_coins'::int
  AND r.status = 'PENDING_PFF_SYNC' AND (r.payload->>'pffRetryCount')::int >= 5
  AND COALESCE(NULLIF(r.payload->>'pffLastRetryAt', '')::timestamptz, '-infinity')
      < now() - interval '5 minutes'
RETURNING r.reference;
SQL
}

health_code=$(curl --silent --show-error --fail --max-time 15 --output /dev/null \
  --write-out '%{http_code}' "$games_health")
printf 'Live Games health returned HTTP %s.\n' "$health_code"
if [[ "$health_code" != 200 ]]; then exit 1; fi
since=$(date -u '+%Y-%m-%dT%H:%M:%S.000000000Z')
read_recharge
printf 'Recharge %s: %s (attempts: %s).\n' "$payment_id" "$status" "$attempts"
payment_logs=''

allow_retry=false
if [[ "$status" == PENDING_PFF_SYNC ]] && (( attempts >= 5 )); then
  allow_retry=true
fi

deadline=$((SECONDS + 370))
while :; do
  case "$status" in
    SYNCED)
      if [[ -n "$payment_logs" ]]; then printf '%s\n' "$payment_logs"; fi
      echo "PlayForFun credit confirmed for $payment_id ($expected_coins coins)."
      exit 0
      ;;
    PENDING_PFF_SYNC) ;;
    *)
      echo "Recharge is $status. Expected PENDING_PFF_SYNC or SYNCED." >&2
      exit 1
      ;;
  esac

  if [[ "$allow_retry" == true ]]; then
    retry_since=$(date -u '+%Y-%m-%dT%H:%M:%S.000000000Z')
    updated=$(allow_one_attempt)
    if [[ "$updated" == "$payment_id" ]]; then
      echo 'Enabled one more attempt for the Games worker.'
      allow_retry=false
      since=$retry_since
    fi
  fi

  worker_logs=$(docker logs --since "$since" "$games_container" 2>&1)
  payment_logs=$(printf '%s\n' "$worker_logs" | grep -F -- "$payment_id" || true)
  if [[ "$allow_retry" == false && "$payment_logs" == *'PENDING_PFF_SYNC'* ]]; then
    read_recharge
    if [[ "$status" == PENDING_PFF_SYNC ]]; then
      printf '%s\n' "$payment_logs" >&2
      echo 'PlayForFun credit is still pending. See the provider error above.' >&2
      exit 1
    fi
    continue
  fi

  if (( SECONDS >= deadline )); then
    printf '%s\n' "$payment_logs" >&2
    echo 'Timed out waiting for the Games worker to record a confirmed credit.' >&2
    exit 1
  fi

  sleep 5
  read_recharge
done
