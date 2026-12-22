#!/usr/bin/env bash
set +x
set -euo pipefail

if [[ $# != 2 || -z "$1" || ! "$2" =~ ^pay_[a-zA-Z0-9_]+$ ]]; then
  echo "Usage: bash $0 PLAYER_LAUNCH_ID RAZORPAY_PAYMENT_ID" >&2
  exit 2
fi

player_id=$1
payment_id=$2
url=https://playforfun.in/api/public/coins/grant

command -v curl >/dev/null
command -v python3 >/dev/null
grant_secret=${PLAYFORFUN_SECRET:-${PFF_SECRET:-}}
if [[ -z "$grant_secret" ]] && command -v docker >/dev/null; then
  grant_secret=$(docker exec maxx-games sh -c 'printf "%s" "${PLAYFORFUN_SECRET:-${PFF_SECRET:-}}"')
fi
unset PLAYFORFUN_SECRET PFF_SECRET
if [[ -z "$grant_secret" || "$grant_secret" =~ [[:cntrl:]] ]]; then
  echo 'Set PLAYFORFUN_SECRET or PFF_SECRET, or run on the VPS with the configured maxx-games container.' >&2
  exit 2
fi

body=$(python3 -c 'import json, sys; print(json.dumps({"userId": sys.argv[1], "amount": 100, "reason": "recharge"}, separators=(",", ":")))' "$player_id")

curl_option() {
  local value=$2
  value=${value//\\/\\\\}
  value=${value//\"/\\\"}
  printf '%s = "%s"\n' "$1" "$value"
}

umask 077
response=$(mktemp)
trap 'rm -f -- "$response"' EXIT
if ! status=$({
  curl_option header 'Content-Type: application/json'
  curl_option header 'x-pff-tenant: maxxpixels'
  curl_option header "x-pff-secret: $grant_secret"
  curl_option header "Idempotency-Key: $payment_id"
  curl_option data-binary "$body"
} | curl --disable --config - --request POST --silent --show-error \
    --proto '=https' --max-redirs 0 --connect-timeout 8 --max-time 30 \
    --max-filesize 65536 --output "$response" --write-out '%{http_code}' "$url"); then
  echo 'The POST did not complete. The grant outcome is unknown.' >&2
  exit 1
fi
unset grant_secret

printf 'PlayForFun returned HTTP %s for %s.\n' "$status" "$payment_id"
if [[ "$status" != 200 ]] || ! python3 -c '
import json, sys
try:
    result = json.load(sys.stdin)
except (ValueError, UnicodeError):
    sys.exit(1)
if not isinstance(result, dict) or result.get("success") is not True:
    sys.exit(1)
fields = {key: result[key] for key in ("credited", "newBalance", "remainingPool", "replayed")
          if key in result and type(result[key]) in (bool, int)}
print(json.dumps({"success": True, **fields}))
' < "$response"; then
  echo 'PlayForFun did not confirm the credit.' >&2
  exit 1
fi
