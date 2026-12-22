# OTT production migration status

Recorded on 20 December 2026 (IST), based on the production database query supplied by the operator.

## Verified state

- Production database: `maxxpixels_ott`, running with the restricted `maxxpixels_ott_runtime` role.
- Migration manager: Pressly Goose v3.24.3, with tracking in `goose_db_version`.
- Latest recorded applied schema version: **14**. Versions 1–14 are applied; version 0 is the Goose baseline record.
- The repository contains OTT SQL migrations 0001–0015 under `services/go-api/pkg/database/migrations/`.
- Migration 0015 (`0015_full_backup_schema_parity.sql`) is not recorded as applied in production. It creates parity tables, relaxes several NOT NULL constraints, and drops the existing `content_languages_pkey` constraint. Its Down section drops tables. Do not apply or roll back this migration without reviewing the actual production schema, dependencies, a verified backup and a tested recovery plan.

## Deployment decision

- Goose is the source of truth for versioned production schema changes. Run approved schema migrations separately using the table-owner/migration role; the application runtime must not own production tables or receive elevated DDL privileges to silence startup warnings.
- GORM remains the runtime ORM. Production startup must not run GORM AutoMigrate. The local monolith startup fix restricts AutoMigrate to development, compiles successfully, and has not been pushed or deployed as of this record.
- Do not run `goose up`, `goose down`, or manually mark 0015 as applied until its review and deployment have been explicitly approved. The recorded migration state is not proof that every production table matches the desired schema.

## Read-only verification

From the VPS checkout:

```bash
docker exec -i maxx-monolith sh -c 'PGPASSWORD="$DB_PASSWORD" PGSSLMODE="${DB_SSLMODE:-disable}" psql -h "$DB_HOST" -p "${DB_PORT:-5432}" -U "$DB_USER" -d "$DB_NAME" -X -P pager=off' <<'SQL'
SELECT DISTINCT ON (version_id)
    version_id, is_applied, tstamp
FROM goose_db_version
ORDER BY version_id DESC, id DESC;
SQL
```

## Monitoring context

New Relic centralized log ingestion was verified with synthetic API, Admin, Web and Mobile test events on 19 December 2026 UTC. Firebase Cloud Messaging startup subsequently reported successful initialization. Real client telemetry and actual push delivery remain separate verification tasks. Kafka is intentionally disabled.

No migration or database permission changes were made while preparing this note.

## Episode TVOD rental schema (22 December 2026)

Migration 0016 adds explicit episode prices, validity hours and episode-scoped payment orders/purchases. NULL episode_id retains the existing whole-title rental semantics. Do not activate per-episode checkout until 0016 is applied by the authorized migration role and the new Go backend is deployed. Do not roll back to an older backend after selling episode rentals: older code can interpret the same purchase as a whole-title entitlement. Review migration 0015 first; do not blindly run all pending migrations against production. No production schema change or live transaction was performed in preparing this change.

### Episode pricing save incident (22 December 2026)

Admin reported HTTP 500 saving series 136, season 3, episode 1. Migration 0016 is a likely missing prerequisite; production column state has not yet been rechecked. Check the Goose records and all four required columns before activation. The monolith now returns an actionable 409 if episode rental storage is incomplete, rather than silently dropping the rental settings or returning a generic 500. The migration CLI supports `go run ./cmd/migrate -target=ott up-version 16` (from `services/go-api`, using an explicitly supplied owner-role `DATABASE_URL` and a verified backup). This applies only version 16 through Goose's existing advisory-locked provider; it does not mark or apply 0015. Review pending 0015 separately, and never run an older monolith once paid episode-scoped orders are active. No production migration was performed during this fix.
