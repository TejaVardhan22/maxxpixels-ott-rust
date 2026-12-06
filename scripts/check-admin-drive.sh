#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname -- "${BASH_SOURCE[0]}")/.."

if ! command -v python3 >/dev/null || ! command -v curl >/dev/null; then
  echo 'Admin Google Drive check requires python3 and curl.' >&2
  exit 1
fi

redirect_uri=$(docker compose exec -T api sh -ec '
  printf "%s" "${GDRIVE_REDIRECT_URI:-}"
')
admin_origin=$(python3 - "$redirect_uri" <<'PYCODE'
import sys
from urllib.parse import urlsplit

redirect = urlsplit(sys.argv[1])
if (redirect.scheme != "https" or not redirect.hostname or redirect.username
        or redirect.path != "/api/gdrive/callback" or redirect.query or redirect.fragment):
    sys.exit("Set GDRIVE_REDIRECT_URI to the public HTTPS Admin /api/gdrive/callback URL.")
print(f"{redirect.scheme}://{redirect.netloc}")
PYCODE
)

docker compose exec -T api sh -ec '
  path=${GDRIVE_CREDENTIALS_PATH:-/app/credentials.json}
  if ! test -f "$path" || ! test -r "$path"; then
    echo "Admin Google Drive OAuth credentials are missing or unreadable in the API container." >&2
    exit 1
  fi
  cat "$path"
' | python3 -c '
import json, sys
try:
    web = json.load(sys.stdin).get("web", {})
    valid = bool(web.get("client_id") and web.get("client_secret"))
    matches = sys.argv[1] in web.get("redirect_uris", [])
except (ValueError, AttributeError, TypeError):
    sys.exit("Admin Drive credentials must be a valid Google OAuth Web application JSON file.")
if not valid:
    sys.exit("Admin Drive requires a Google OAuth Web application client JSON file.")
if not matches:
    sys.exit(f"Admin Drive credentials do not list this authorized redirect URI: {sys.argv[1]}")
' "$redirect_uri"

docker compose exec -T api sh -ec '
  path=${GDRIVE_TOKEN_PATH:-/app/data/token.json}
  dir=$(dirname "$path")
  if ! test -w "$dir" || ! test -x "$dir" || { test -e "$path" && ! test -r "$path"; }; then
    echo "Admin Drive token storage is not accessible to the API container user at $path." >&2
    exit 1
  fi
'

auth_status=$(curl -sS --connect-timeout 5 --max-time 10 --retry 2 -o /dev/null -w '%{http_code}' "$admin_origin/api/gdrive/auth-url")
if [[ "$auth_status" != 401 && "$auth_status" != 403 ]]; then
  echo "Admin Drive sign-in route expected an anonymous rejection, got HTTP $auth_status." >&2
  exit 1
fi
callback=$(curl -sS --connect-timeout 5 --max-time 10 --retry 2 -w '\n%{http_code}' "$redirect_uri")
if [[ "${callback##*$'\n'}" != 403 || "$callback" != *'Google Drive sign-in session is missing or expired'* ]]; then
  echo 'Admin Drive callback did not reach the OAuth state check through the public Admin URL.' >&2
  exit 1
fi

printf 'Admin Google Drive deployment check passed for %s.\n' "$redirect_uri"
