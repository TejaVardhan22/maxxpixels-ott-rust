# MaxxPixels New Relic staged migration

Account: 8870772, https://one.newrelic.com/. Use the existing Chrome session, **User menu → API keys**. Copy the INGEST - LICENSE key (not a browser or user key) into the private server `.env` using a local editor. Do not paste it into chat, build arguments, source control, or the client apps.

## Stage 1: opt-in, keep all existing logs

Set the following in the production project's `.env` (never commit the actual key):

```dotenv
NEW_RELIC_LOGS_ENABLED=true
NEW_RELIC_LICENSE_KEY=<ingest-license-key>
NEW_RELIC_REGION=US
NEW_RELIC_OTLP_ENDPOINT=https://otlp.nr-data.net:4318
```

For EU accounts use `NEW_RELIC_REGION=EU` and `https://otlp.eu01.nr-data.net:4318` instead. The API automatically reads `.env` in the production compose file. Build/recreate only in a planned deployment window:

```sh
docker compose up -d --build --no-deps api games
docker compose -f docker-compose.yml -f docker-compose.newrelic.yml --profile newrelic up -d newrelic-metrics
```

Kafka is optional in the existing production stack. If Kafka is already in use, start its separate collector (do not enable Kafka just to monitor a disabled service):

```sh
docker compose -f docker-compose.yml -f docker-compose.newrelic.yml --profile kafka --profile newrelic-kafka up -d newrelic-kafka
```

The exporter forwards only normalized app, level, status, method and timestamp; no arbitrary messages, paths, stack traces, customer identifiers, secrets, payment data or request bodies. Existing error details remain locally available. The collector reads Redis INFO, scrapes the internal games metrics endpoint, and queries Kafka metadata/offset metrics, not message contents. The direct New Relic Kafka on-host integration documents support for Kafka 3 or earlier, while this project uses Kafka 4.4 KRaft; the OTel Kafka metrics receiver is used instead. Validate metric collection against the actual running broker.

## Stage 2: verify telemetry in the same New Relic browser tab

1. New Relic **Logs**: run `FROM Log SELECT count(*) FACET app, level SINCE 30 minutes ago` and verify safe staging test events from WEB, MOBILE, ADMIN, PRODUCER and API.
2. New Relic query console: `FROM Metric SELECT uniques(metricName) WHERE metricName LIKE 'redis.%' SINCE 30 minutes ago` and repeat for `kafka.%`. Check the Games metric `maxx_http_requests_total` in the metric explorer.
3. Check collector logs with `docker compose -f docker-compose.yml -f docker-compose.newrelic.yml --profile newrelic logs --tail 50 newrelic-metrics`. Do not print the effective compose config or env (it contains secrets).
4. Verify retries, timeouts, and rate limits and alert on missing telemetry; current forwarding is best effort. Without a license and live network access no ingest is verified.

## Website Browser monitoring (Next.js)

The OTT website can load the official generated Browser agent without adding an npm dependency. It is disabled by default; application error forwarding and the local database fallback remain separate.

1. In New Relic, go to **Integrations & Agents → Browser → Browser monitoring**, choose the JavaScript copy/paste deployment method, and create an application named `maxx-web`.
2. Review privacy settings before generating the snippet: disable session replay and sensitive capture; never place the server ingest license key in browser code. Use only the browser-specific configuration provided by New Relic.
3. Save the generated JavaScript **without** the surrounding `<script>` tags to `apps/web/public/newrelic-browser.js` on the build host. This account-specific file is ignored by Git; securely provision it on each build host. It is public JavaScript when deployed.
4. Set `NEXT_PUBLIC_NEW_RELIC_BROWSER_ENABLED=true` in the build host's `.env` (or `.env.ott` and regenerate `.env` with `python3 scripts/combine_env.py` if using split env files). Rebuild only the website in a planned deployment window:

   ```sh
   docker compose up -d --build --no-deps web
   ```

   The Docker build fails if enabled without a nonempty snippet. The Next.js root layout loads the script with `beforeInteractive` (before hydration; unlike an inline snippet, it incurs an additional request and may not capture the earliest events).
5. Visit the website, confirm `/newrelic-browser.js` responds successfully and the agent can reach New Relic, then check Browser → `maxx-web` for page views and errors. Query `FROM PageView SELECT count(*) FACET appName SINCE 30 minutes ago`. No live data has been verified yet.
6. Roll back by setting `NEXT_PUBLIC_NEW_RELIC_BROWSER_ENABLED=false` and rebuilding the web service. Do not change the existing server log configuration.

Official setup: https://docs.newrelic.com/docs/browser/browser-monitoring/installation/install-browser-monitoring-agent/

## Stage 3: remaining full APM and client SDKs

Dependency downloads were blocked in the coding environment. On a network-enabled development host, add official agents, update lockfiles, and test the exact project versions before deploying:

- `services/go-monolith`, `services/go-api`: Go agent `github.com/newrelic/go-agent/v3/newrelic`; create separate applications `maxx-monolith` and `maxx-games`, wrap HTTP handlers with transactions, add Redis/Kafka/DB segments with sanitized attributes, and connect distributed tracing. Keep the key server-side.
- `apps/admin-refine`: `@newrelic/browser-agent`. Create separate Browser applications `maxx-admin` and `maxx-producer`, configure browser ingest keys and entity IDs using New Relic's generated snippet. The OTT website uses the optional generated JavaScript approach documented above. The admin and producer share one build, so select their config by hostname. The web service also needs Node server APM instrumentation. Disable replay and sensitive captures, review CSP, and use consent settings as required.
- `apps/mobile`: `newrelic-react-native-agent`, create the Android Mobile entity `maxx-mobile-android`, and configure its mobile-app token, native Gradle plugin and JS startup. Test on real Android hardware, rebuild, and release the app update for native crash/performance data. If native Android TV is shipped, instrument it separately. Keep server license out of client binaries.

## Stage 4: source cutover and deployment gate

The current source no longer initializes or sends to Sentry. Web, Admin, Producer and Mobile JavaScript errors are posted to the existing first-party `/logs/client-error` endpoint. API 5xx and panics use the same recorder; the web Node server also submits normalized events directly to the official New Relic Logs API. Full Go/Node APM, separate portal Browser agents and the native Android agent remain future work. The mobile release must be rebuilt and distributed; previously installed binaries may continue sending to Sentry until updated.

The admin has no All Apps Error Logs / Service Logs tabs; System Health links to New Relic. Security Audit Logs, backups, outbox, existing local database error records, and API error ingestion remain intact for diagnosis/rollback. Do not drop any tables, volumes, or historical GlitchTip data.

**Before deploying the cutover:** provision the New Relic INGEST - LICENSE key privately in `.env.ott` (or `.env` for a single-file environment), set `NEW_RELIC_LOGS_ENABLED=true`, and regenerate the combined env where applicable. Verify both options by checking their presence, without printing the key. Deploy first on staging, generate representative UI and API error events, and check `FROM Log SELECT count(*) FACET app, level SINCE 30 minutes ago` for `API`, `WEB`, `ADMIN`, `PRODUCER`, `MOBILE`. Verify Browser page views separately. Do not remove the old running GlitchTip containers until replacement telemetry is confirmed and existing data is backed up. Stop them without deleting volumes after successful validation. Existing app error rows remain retained locally.

If production telemetry fails, keep local diagnostics available and roll back the application release; no database schema changes are required by this migration.
