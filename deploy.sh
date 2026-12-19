#!/usr/bin/env bash
# ==============================================================================
# MaxxPixels OTT — GitHub Pull + Docker Deploy Script
#
# Usage:
#   ./deploy.sh                    # Pull main, rebuild & restart core stack
#   ./deploy.sh --all-containers   # Also stop/remove ALL Docker containers on host
#   ./deploy.sh api                # Pull, then rebuild & restart only the API
#
# Core stack (docker-compose.yml): redis, api (Go monolith), games (Go), web, admin
# ==============================================================================
set -euo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

for cmd in docker git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "ERROR: $cmd is not installed." >&2
    exit 1
  fi
done

if ! docker compose version >/dev/null 2>&1; then
  echo "ERROR: docker compose v2 plugin is required." >&2
  exit 1
fi

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "ERROR: $ROOT_DIR is not a Git repository." >&2
  exit 1
fi

GIT_REMOTE="${GIT_REMOTE:-origin}"
GIT_BRANCH="${GIT_BRANCH:-main}"

PROFILE_ARGS=()
SERVICES=()
ALL_CONTAINERS=false
for arg in "$@"; do
  case "$arg" in
    --all-containers)
      ALL_CONTAINERS=true
      ;;
    --with-tools)
      PROFILE_ARGS+=(--profile tools)
      ;;
    *)
      SERVICES+=("$arg")
      ;;
  esac
done

echo "==> Pulling latest code from GitHub (${GIT_REMOTE}/${GIT_BRANCH})..."
git pull --ff-only "$GIT_REMOTE" "$GIT_BRANCH"

# Regenerate combined .env when split env sources are present.
if [[ -f .env.ott && -f .env.games && -f scripts/combine_env.py ]] && command -v python3 >/dev/null 2>&1; then
  echo "==> Regenerating .env from .env.ott + .env.games..."
  python3 scripts/combine_env.py
fi

if [[ ! -f .env ]]; then
  echo "ERROR: .env not found. Create .env or generate it (make env-combine)." >&2
  exit 1
fi

# Load .env safely without executing values that contain spaces.
while IFS= read -r line || [[ -n "$line" ]]; do
  line="${line%$'\r'}"
  [[ -z "${line//[[:space:]]/}" || "$line" =~ ^[[:space:]]*# ]] && continue
  if [[ "$line" =~ ^[[:space:]]*(export[[:space:]]+)?([A-Za-z_][A-Za-z0-9_]*)=(.*)$ ]]; then
    key="${BASH_REMATCH[2]}"
    val="${BASH_REMATCH[3]}"
    if [[ "$val" =~ ^\"(.*)\"$ ]]; then
      val="${BASH_REMATCH[1]}"
    elif [[ "$val" =~ ^\'(.*)\'$ ]]; then
      val="${BASH_REMATCH[1]}"
    fi
    export "$key=$val"
  fi
done < .env

# New Relic replaces Sentry in the current application build. Do not deploy
# this release without a server-only license and explicitly enabled ingestion.
CHECK_MONITORING=false
if (( ${#SERVICES[@]} == 0 )); then CHECK_MONITORING=true; fi
for service in "${SERVICES[@]}"; do
  case "$service" in api|web|admin) CHECK_MONITORING=true ;; esac
done
if [[ "$CHECK_MONITORING" == true ]] && [[ "${NEW_RELIC_LOGS_ENABLED:-false}" != "true" || -z "${NEW_RELIC_LICENSE_KEY:-}" || "${NEW_RELIC_LICENSE_KEY:-}" == NRJS-* ]]; then
  echo "ERROR: New Relic server ingest is not configured. Set NEW_RELIC_LOGS_ENABLED=true and NEW_RELIC_LICENSE_KEY in the private server environment." >&2
  exit 1
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "WARNING: DATABASE_URL not set in .env; docker-compose defaults may be used." >&2
fi

if (( ${#SERVICES[@]} == 0 )); then
  echo "==> Stopping and removing existing containers for this stack..."
  docker compose "${PROFILE_ARGS[@]}" down --remove-orphans

  if [[ "$ALL_CONTAINERS" == true ]]; then
    echo "==> --all-containers: stopping and removing ALL Docker containers on this host..."
    containers="$(docker ps -aq)"
    if [[ -n "$containers" ]]; then
      # shellcheck disable=SC2086
      docker stop $containers >/dev/null || true
      # shellcheck disable=SC2086
      docker rm -f $containers >/dev/null || true
    fi
  fi
else
  echo "==> Targeted service deploy (${SERVICES[*]}); keeping the rest of the stack running."
fi

echo "==> Building and starting containers..."
docker compose "${PROFILE_ARGS[@]}" up -d --build --remove-orphans "${SERVICES[@]}"

echo "==> Waiting for health checks..."
API_PORT="${API_PORT:-8081}"
GAMES_PORT="${GAMES_PORT:-8090}"
WEB_PORT="${WEB_PORT:-3001}"
ADMIN_PORT="${ADMIN_PORT:-4200}"

wait_for() {
  local name="$1"
  local url="$2"
  for _ in $(seq 1 30); do
    if curl -fsS --max-time 3 "$url" >/dev/null 2>&1; then
      echo "  [OK] $name -> $url"
      return 0
    fi
    sleep 2
  done
  echo "  [FAIL] $name did not respond at $url" >&2
  return 1
}

wait_for "API (Go monolith)" "http://127.0.0.1:${API_PORT}/ping" || \
  wait_for "API (Go monolith /health)" "http://127.0.0.1:${API_PORT}/health" || true
wait_for "Games (Go)" "http://127.0.0.1:${GAMES_PORT}/healthz" || wait_for "Games (Go /health)" "http://127.0.0.1:${GAMES_PORT}/health" || true
wait_for "Web (Next.js)" "http://127.0.0.1:${WEB_PORT}/" || true
wait_for "Admin (Refine)" "http://127.0.0.1:${ADMIN_PORT}/" || true

echo "==> Checking Admin Google Drive OAuth..."
bash scripts/check-admin-drive.sh

echo ""
echo "==> Container status:"
docker compose "${PROFILE_ARGS[@]}" ps
