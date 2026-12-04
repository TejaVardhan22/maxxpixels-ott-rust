#!/usr/bin/env bash
# Run from the production Compose directory, with access to the existing DB container.
set -euo pipefail
umask 077

db_container=${MAXX_RECOVERY_DB_CONTAINER:-maxxpixels-postgres}
db_name=maxxpixels_ott
state_file=.env.postgres-recovery.local
cert_dir=services/go-monolith/data
cert_name=postgres-container.crt

if [[ ! -f .env || ! -f docker-compose.yml ]]; then
  printf 'Run this from the Compose directory containing .env and docker-compose.yml.\n' >&2
  exit 1
fi

sql() {
  docker exec -i -u postgres "$db_container" \
    psql -X -v ON_ERROR_STOP=1 -U postgres -d "$db_name" "$@"
}

read_setting() {
  sql -Atqc "$1" </dev/null
}

pgdata=$(read_setting 'SHOW data_directory')
if [[ "$pgdata" != /* ]]; then
  printf 'Could not identify the data directory in %s.\n' "$db_container" >&2
  exit 1
fi

tmp=$(mktemp -d)
trap 'rm -f "$tmp/server.crt" "$tmp/server.key"; rmdir "$tmp"' EXIT
if [[ "$(read_setting 'SHOW ssl')" == off ]]; then
  printf 'Enabling PostgreSQL TLS in %s.\n' "$db_container"
  openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days 365 \
    -subj "/CN=$db_container" -addext "subjectAltName=DNS:$db_container" \
    -keyout "$tmp/server.key" -out "$tmp/server.crt" 2>/dev/null
  docker exec -i -u postgres "$db_container" sh -c \
    'umask 077; cat > "$1/maxx-api-tls.key"; chmod 600 "$1/maxx-api-tls.key"' \
    sh "$pgdata" <"$tmp/server.key"
  docker exec -i -u postgres "$db_container" sh -c \
    'umask 077; cat > "$1/maxx-api-tls.crt"' sh "$pgdata" <"$tmp/server.crt"
  sql -q <<'SQL'
ALTER SYSTEM SET ssl_cert_file = 'maxx-api-tls.crt';
ALTER SYSTEM SET ssl_key_file = 'maxx-api-tls.key';
ALTER SYSTEM SET ssl = on;
SELECT pg_reload_conf();
SQL
fi

for attempt in {1..10}; do
  if [[ "$(read_setting 'SHOW ssl')" == on ]]; then break; fi
  sleep 1
done
if [[ "$(read_setting 'SHOW ssl')" != on ]]; then
  printf 'PostgreSQL TLS did not enable. Check docker logs %s.\n' "$db_container" >&2
  exit 1
fi

server_cert=$(read_setting 'SHOW ssl_cert_file')
if [[ "$server_cert" != /* ]]; then server_cert="$pgdata/$server_cert"; fi
docker exec -u postgres "$db_container" cat "$server_cert" >"$tmp/server.crt"
mkdir -p "$cert_dir"
install -m 644 "$tmp/server.crt" "$cert_dir/$cert_name"
sslmode=verify-ca
if openssl verify -partial_chain -CAfile "$tmp/server.crt" -verify_hostname "$db_container" "$tmp/server.crt" >/dev/null 2>&1; then
  sslmode=verify-full
elif ! openssl verify -partial_chain -CAfile "$tmp/server.crt" "$tmp/server.crt" >/dev/null 2>&1; then
  printf 'The PostgreSQL certificate could not be verified. Check the database certificate.\n' >&2
  exit 1
fi

roles_sql="SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maxxpixels_ott_runtime')"
role_exists=$(read_setting "$roles_sql")
get_current_password() {
  python3 - <<'PY'
from pathlib import Path

settings = {}
for line in Path(".env").read_text().splitlines():
    key, _, value = line.strip().removeprefix("export ").partition("=")
    settings[key.strip()] = value.strip().strip("'\"")
if settings.get("DB_USER") == "maxxpixels_ott_runtime":
    print(settings.get("DB_PASSWORD", ""))
PY
}

if [[ -f "$state_file" ]]; then
  password=$(<"$state_file")
elif [[ "$role_exists" == f ]]; then
  (set -o noclobber; openssl rand -hex 32 >"$state_file")
  password=$(<"$state_file")
else
  password=$(get_current_password)
fi

if [[ ! "$password" =~ ^[a-f0-9]{64}$ ]]; then
  printf 'An existing recovery login needs its original password. Check the API log before proceeding.\n' >&2
  exit 1
fi

if [[ "$role_exists" == f ]]; then
  sql -qc 'CREATE ROLE maxxpixels_ott_runtime LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS' </dev/null
fi
if [[ -f "$state_file" ]]; then
  printf '%s\n%s\n' "$password" "$password" | sql -qc '\password maxxpixels_ott_runtime'
fi

sql -q <<'SQL'
BEGIN;
GRANT CONNECT ON DATABASE maxxpixels_ott TO maxxpixels_ott_runtime;
GRANT USAGE, CREATE ON SCHEMA public TO maxxpixels_ott_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO maxxpixels_ott_runtime;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO maxxpixels_ott_runtime;
COMMIT;
SQL

MAXX_RECOVERY_PASSWORD="$password" MAXX_RECOVERY_HOST="$db_container" \
  MAXX_RECOVERY_MODE="$sslmode" python3 - <<'PY'
from pathlib import Path
from urllib.parse import parse_qsl, urlencode
import os
import re
import tempfile

password = os.environ["MAXX_RECOVERY_PASSWORD"]
host = os.environ["MAXX_RECOVERY_HOST"]
sslmode = os.environ["MAXX_RECOVERY_MODE"]
cert = "/app/data/postgres-container.crt"
settings = {
    "DB_HOST": host,
    "DB_PORT": "5432",
    "DB_NAME": "maxxpixels_ott",
    "DB_USER": "maxxpixels_ott_runtime",
    "DB_PASSWORD": password,
    "DB_SSLMODE": sslmode,
    "PGSSLROOTCERT": cert,
    "DATABASE_URL": "",
}
files = [Path(".env")]
if Path(".env.ott").is_file() and Path(".env.games").is_file():
    files.append(Path(".env.ott"))

for file in files:
    target = file.resolve(strict=True)
    lines, params = [], {}
    for line in target.read_text().splitlines():
        match = re.match(r"^\s*(?:export\s+)?([A-Z_][A-Z_0-9_]*)\s*=(.*)$", line)
        if match and match[1] in settings:
            if match[1] == "DATABASE_URL" and match[2].strip():
                url = match[2].strip().split()[0].strip("'\"")
                params = dict(parse_qsl(url.partition("?")[2]))
            continue
        lines.append(line)
    params.update(sslmode=sslmode, sslrootcert=cert)
    settings["DATABASE_URL"] = (
        f"postgresql://maxxpixels_ott_runtime:{password}"
        f"@{host}:5432/maxxpixels_ott?{urlencode(params)}"
    )
    lines.extend(f"{key}={value}" for key, value in settings.items())
    fd, temp = tempfile.mkstemp(dir=target.parent)
    try:
        with os.fdopen(fd, "w") as output:
            output.write("\n".join(lines) + "\n")
        os.replace(temp, target)
    finally:
        if os.path.exists(temp):
            os.unlink(temp)
    print(f"Updated PostgreSQL settings in {file}.")
PY
unset password

printf 'Recreating the API container with the existing image.\n'
if ! env -u DATABASE_URL docker compose up -d --no-build --no-deps --force-recreate --wait api; then
  docker compose logs --tail 25 api
  exit 1
fi
rm -f "$state_file"

echo 'API is healthy. Starting Web and Admin.'
env -u DATABASE_URL docker compose up -d --no-build --wait web admin
