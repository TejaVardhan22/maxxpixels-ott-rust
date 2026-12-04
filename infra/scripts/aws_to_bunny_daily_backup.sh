#!/usr/bin/env bash
# Compatibility entry point for existing cron jobs. This uses the same
# encrypted and signed archive format as the Go Monolith backup worker.
set -euo pipefail
umask 077

export DB_BACKUP_DATABASE_URL="${DB_BACKUP_DATABASE_URL:-${DB_DATABASE:-${DB_NAME:-}}}"
export DB_BACKUP_DIR="${DB_BACKUP_DIR:-/var/lib/maxxpixels/backups}"
export PGHOST="${PGHOST:-${DB_HOST:-127.0.0.1}}"
export PGPORT="${PGPORT:-${DB_PORT:-5432}}"
export PGUSER="${PGUSER:-${DB_USERNAME:-${DB_USER:-}}}"
if [[ -n "${DB_PASSWORD:-}" ]]; then export PGPASSWORD="$DB_PASSWORD"; fi
exec "${DB_BACKUP_BIN:-db-backup}" create
