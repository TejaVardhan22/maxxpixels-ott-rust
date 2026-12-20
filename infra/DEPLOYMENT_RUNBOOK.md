# MaxxPixels deployment runbook

Deploy from `codex/deploy-prep`. This runbook uses the VPS checkout at `/opt/maxxpixels-ott-rust` and its existing `maxxpixels-postgres` container. Admin and Producer share the Admin Refine image. The React Native app has a separate release.

## What changed and why

| Area | Change and reason |
| --- | --- |
| Go API and Admin CMS | Section creation populates the required `sections.type` and resolves a missing `sections.page_id` to an existing page, preferring Home. Outbox retries use the columns available in the deployed schema. These changes address `ERR-7054FB`, `ERR-017BFA`, and `ERR-26FE15`. |
| Admin and Producer access | The API scopes sessions to the portal selected at sign-in and checks the account's current roles on protected routes. First-time Admins enter their password, scan the Google Authenticator QR, and confirm with an authenticator code. Returning Admins enter their current authenticator code. |
| Producer MFA | Producers whose policy requires MFA see a QR during first-time setup and confirm it with an SMS code sent by MSG91 to the registered Indian mobile number and a Google Authenticator code. Admins can set an individual Producer's policy to inherit, required, or disabled in the Producer record. |
| Viewer sign-in and profile | Web and mobile phone sign-in use SMS OTP. A viewer changing their profile email verifies the new address by email before it is saved. |
| Session storage | Refresh tokens use a stored session ID for rotation and revocation. Device checks use a revocation timestamp to reject signed-out credentials. Two additive SQL migrations bring older production tables up to date. |
| PostgreSQL and Redis | The production Go API requires PostgreSQL TLS and a non-superuser login. The recovery script configures the actual PostgreSQL container while preserving the existing OTT database and its data. Redis requires a password, and the GlitchTip services use it when they share that Redis instance. |
| Sensitive records and backups | With a field keyring configured, the Go API encrypts supported Producer KYC and bank fields and Marketing Agent identity fields. Portal authenticator seeds are encrypted, with optional RLS on their table. Portable PostgreSQL backups use isolated staging and produce an encrypted archive with a signed manifest for private Bunny Storage. |
| Go Games and OTT | Games uses its own database and resource limits. The Monolith proxies Games requests, and Go Games limits calls back into OTT. The mobile app opens a signed PlayforFun URL and reads the wallet ID and balance from the Go Games response. |
| Coin recharge | After Razorpay verification, Go Games commits the recharge and its pending PlayforFun grant together. Checkout returns after the local commit. The worker starts delivery with the launch gamer ID and original idempotency key, using a 30-second timeout by default. |
| Web and background work | CMS HTML rendering and protected playback were hardened. Bounded Go workers publish dashboard views and payment changes from PostgreSQL to Kafka. PostgreSQL continues applying queued events during a broker outage. |

The two production login errors and their fixes are recorded below. The complete release diff is available on [GitHub](https://github.com/TejaVardhan22/maxxpixels-ott-rust/compare/98d7072...codex/deploy-prep).

## 1. Pull the release and check configuration

Run on the VPS.

```bash
cd /opt/maxxpixels-ott-rust
git status --short --branch
git pull --ff-only origin codex/deploy-prep
```

For a split environment, keep production settings in `.env.ott` and `.env.games`, then regenerate `.env`. A deployment with a single `.env` starts at `docker compose config -q`.

```bash
if [ -f .env.ott ] && [ -f .env.games ]; then
  make env-check && make env-combine
fi
docker compose config -q
```

| Setting | What to verify |
| --- | --- |
| PostgreSQL | `DB_HOST=maxxpixels-postgres` for this VPS. Use the existing non-superuser runtime login. Keep the working `DB_SSLMODE` and `PGSSLROOTCERT`. When `DB_HOST`, `DB_USER`, and `DB_NAME` are set, these settings take precedence over the connection URL. Keep the URL consistent. |
| Redis and JWT | Keep the existing `REDIS_PASSWORD`. The API and Games use the same `JWT_SECRET`, which the Monolith requires to be at least 32 bytes. |
| Portal enrollment | Keep the existing `PORTAL_TOTP_ENCRYPTION_KEY` so enrolled users can continue signing in. SMS delivery uses `MSG91_AUTH_KEY` and `MSG91_TEMPLATE_ID`. Keep the account's registered mobile number current for Producer enrollment. |
| Games | Set `GAMES_DATABASE_URL` to the separate Games database and configure `PLAYFORFUN_TENANT_ID` and `PLAYFORFUN_SECRET`. Configure the Razorpay keys and webhook secret for recharges. |
| Backups | Follow the [backup and recovery runbook](DB_BACKUP_RECOVERY.md) for key files, the backup login, optional RLS, and private Bunny Storage. |

## 2. Apply session migrations to the existing OTT database

Run each command as the database table owner. The migrations are additive and safe to rerun. If a previous repair already printed `COMMIT`, the corresponding migration is in place.

```bash
docker exec -i -u postgres maxxpixels-postgres psql -X -v ON_ERROR_STOP=1 -U postgres -d maxxpixels_ott < infra/sql/05_refresh_token_sessions.sql
```

```bash
docker exec -i -u postgres maxxpixels-postgres psql -X -v ON_ERROR_STOP=1 -U postgres -d maxxpixels_ott < infra/sql/06_device_session_columns.sql
```

```bash
docker exec -i -u postgres maxxpixels-postgres psql -X -v ON_ERROR_STOP=1 -U postgres -d maxxpixels_ott < infra/sql/08_user_session_revocation.sql
```

- **`ERR-C3368C` after entering the authenticator code.** The first migration adds `refresh_tokens.session_id`, its unique index, and the nullable companion columns. Sign-in can then store a refresh session.
- **Successful Admin sign-in sends the browser back to login.** The second migration adds `devices.revoked_at` and `devices.updated_at`. The dashboard can then validate the session and enforce device revocation.
- **Admin Logout All.** Apply `08_user_session_revocation.sql` before deploying the Go API update. The API uses the account's revocation time to reject older sessions, including sessions without a device ID.

## 3. Build and start the server services

### Dashboard event delivery

Apply the dashboard schema in the OTT database as its table owner. The API runtime role reads and writes the queue, and a payment trigger records an event in the same transaction as each relevant payment change.

```bash
docker exec -i -u postgres maxxpixels-postgres psql -X -v ON_ERROR_STOP=1 -U postgres -d maxxpixels_ott \
  < services/go-monolith/pkg/dashboardevents/schema.sql
```

Set `KAFKA_ENABLED=true` and `KAFKA_BROKERS=kafka:9092` in the OTT environment used to generate `.env`, or directly in `.env` for a single-file deployment. Start the internal broker, API and Admin Refine.

```bash
docker compose --profile kafka up -d --wait kafka
docker compose --profile kafka up -d --build --wait api admin
```

The dashboard refreshes views, active streams, and net payments about every five seconds. Redis buffers new views and keeps each entry until PostgreSQL commits the batch. Existing aggregate view counts remain in PostgreSQL. Per-view unique tracking starts when the new pipeline is enabled and supplements recent signed-in watch history.

### Full server release

Build while the running containers are still available. Start only the named services so the VPS database and other Compose workloads can stay running.

```bash
docker compose build api games web admin
```

```bash
docker compose up -d --no-build --wait api games web admin
```

If Go Monolith reports `server refused TLS connection`, check PostgreSQL inside the container named in the error. The PostgreSQL instance on the VPS host has its own settings.

```bash
docker exec -u postgres maxxpixels-postgres psql -XAtq -U postgres -d maxxpixels_ott -c 'SHOW ssl'
```

For the existing `maxxpixels-postgres` installation, use the tested recovery script when TLS or the restricted API login still needs provisioning. Run it from the checkout after building the images and applying the login migrations.

```bash
bash scripts/recover-postgres-tls.sh
```

The script enables TLS in the container, keeps the certificate with the database, and installs the public certificate for the API to trust. It uses `maxxpixels_ott_runtime` for API connections and writes the generated login settings to the VPS environment. It reloads PostgreSQL and starts the API, then Web and Admin. Run the named-service command above to include Games.

## 4. Verify the deployment

### Storefront browser login

The Go API checks that a browser's `Origin` matches the request `Host` before issuing session cookies or accepting cookie-authenticated writes. The storefront virtual hosts for `maxxpixels.com` and `www.maxxpixels.com` must forward `/api/` straight to Go with `proxy_set_header Host $http_host;`. A Next.js external rewrite substitutes the backend host, which causes `Cross-origin browser login` on the storefront.

#### Nginx in Docker

For the VPS with `maxxpixels-nginx` and the mounted `/opt/maxxpixels-nginx/conf.d/maxxpixels.conf` storefront vhost, run `sudo bash scripts/apply-storefront-browser-login.sh` from the checkout. The installer checks that Nginx can reach Go, backs up the vhost, validates the config, and reloads Nginx. It expects the storefront to have no custom API location. The Games and playback media requests continue through their existing routes.

Find the container that serves the public storefront, then substitute its name for `nginx` below. Inspect both containers to find their networks and the Nginx config mount.

```bash
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}'
NGINX_CONTAINER=nginx
docker inspect --format '{{.Name}} {{.HostConfig.NetworkMode}} {{range $name, $_ := .NetworkSettings.Networks}}{{$name}} {{end}}' "$NGINX_CONTAINER" maxx-monolith
docker inspect --format '{{range .Mounts}}{{println .Source "->" .Destination}}{{end}}' "$NGINX_CONTAINER"
```

For a container using a Docker bridge, use the same user-defined network as `maxx-monolith`. Use `infra/nginx/maxxpixels-storefront-api-container.inc` for the storefront API location. Its upstream resolves `maxx-monolith:8081` over Docker DNS. If the containers need to share a network, set `OTT_NETWORK` to the Compose network name shown for `maxx-monolith` and run `docker network connect "$OTT_NETWORK" "$NGINX_CONTAINER"`. Add the same network to the Nginx deployment configuration so the connection persists across recreations. If the Nginx container uses Linux host networking, use `infra/nginx/maxxpixels-storefront-api.inc` with the API's published host port.

Update the mounted storefront vhost config. If it already defines a general API location, replace its upstream with the one from the matching snippet and set its `Host` header to `$http_host`. Otherwise insert the location from the snippet after the Games and playback locations and before broader regex locations. Keep the existing certificate and specialized routes.

```bash
docker exec "$NGINX_CONTAINER" nginx -t && docker exec "$NGINX_CONTAINER" nginx -s reload
```

#### Nginx on the VPS host

In the VPS checkout, install the storefront API location if the active site config currently sends its general API traffic to Next.js through the default `/` location.

```bash
sudo install -D -m 0644 infra/nginx/maxxpixels-storefront-api.inc /etc/nginx/snippets/maxxpixels-storefront-api.conf
```

Add the following line inside the active storefront `server` block that handles requests for these domains, after the existing Games and playback locations and before broader regex locations. If there is already a general `/api/` location, set its `proxy_pass` to `http://127.0.0.1:8081` and its `Host` header to `$http_host` there. Keep the existing certificate, specialized locations, and other proxy settings. With a custom `API_PORT`, use the configured host port in the upstream.

```nginx
include /etc/nginx/snippets/maxxpixels-storefront-api.conf;
```

```bash
sudo nginx -t && sudo systemctl reload nginx
```

#### Verify both storefront domains

Check both domains with an empty OTP payload. The expected response is HTTP `400` with `Phone number and OTP are required`, which confirms the request reached OTP validation. This check sends no SMS and creates no session.

```bash
for host in maxxpixels.com www.maxxpixels.com; do
  curl -sS --max-time 15 -w "\n$host HTTP %{http_code}\n" \
    -H "Origin: https://$host" -H 'Content-Type: application/json' \
    --data '{"browserSession":true}' "https://$host/api/v1/auth/verify-otp"
done
```

### Admin Google Drive

Use a Google OAuth **Web application** client with the Drive API enabled. Register `https://admin.maxxpixels.com/api/gdrive/callback` as an authorized redirect URI, then download the updated client JSON to `services/go-monolith/credentials.json` on the VPS. The mounted credentials must be readable by the API container user (UID 10001), and `services/go-monolith/data` must be writable by that user. Keep the credentials and the cached refresh token on the VPS.

`deploy.sh` runs the Google Drive check after starting the services. For manual Compose deploys, run the same check after recreating API or Admin:

```bash
bash scripts/check-admin-drive.sh
```

The check verifies the mounted Web client, callback URL, token storage permissions, and public OAuth routes. To confirm Google account access, sign in once from `https://admin.maxxpixels.com` and browse Drive in Admin.

### Services and end-to-end flows

```bash
docker compose ps
make health
curl -fsS http://127.0.0.1:8090/health
```

Expect HTTP `200` for API, Games, Web, and Admin. Games health also reports `"gamesDb":"UP"` and `"playforfunConfigured":true` when the Game DB and provider configuration are present.

| Check | Expected result |
| --- | --- |
| Admin and Producer | A valid sign-in reaches the appropriate dashboard. An enrolled Admin uses a fresh Google Authenticator code. A first-time Producer with MFA required receives an SMS and sees the QR. |
| OTT | The Web catalog loads and a permitted test title starts playback. |
| Games | A signed-in test viewer can open the PlayforFun arena and see their gamer ID and coin balance. The arena lists games PlayforFun has published for the tenant. Its mobile refresh button requests a new signed arena URL, and direct links accept vendor game slugs. For a sandbox recharge, check the PlayforFun grant log as well as the local balance. |
| Optional GlitchTip | The web container is healthy, and the worker is connected to Redis and processing jobs. |

Inspect recent container logs or search for an API error reference.

```bash
docker logs --tail 50 maxx-monolith
docker logs --tail 50 maxx-games
docker logs maxx-monolith 2>&1 | grep -F 'ERR-C3368C'
docker logs --since 30m maxx-games 2>&1 | grep -E 'Coin recharge settled|PFF coin grant attempt|PFF coins/grant|PENDING_PFF_SYNC'
```

Docker keeps up to five 10 MB log files per core container. For a failed PlayforFun grant, the Games log includes its HTTP status and response when one was received. The local recharge can succeed while the provider grant is pending.

A timed-out grant stays `PENDING_PFF_SYNC` and is retried automatically with the original payment ID as its `Idempotency-Key`. Do not reconcile grants by comparing balances, because game wins and losses also change the PlayforFun balance. To read a player's live PlayforFun balance (read-only, shares the 60 requests/minute tenant limit):

```bash
set -a; . ./.env; set +a
curl -sS -H "x-pff-tenant: ${PLAYFORFUN_TENANT_ID:-maxxpixels}" -H "x-pff-secret: ${PLAYFORFUN_SECRET}" \
  "https://playforfun.in/api/public/coins/balance?userId=<GAMER_ID>"
```

The viewer's `/games/playforfun/me` response shows this live balance as `coins` with `coinsSource: "playforfun"`. It falls back to the local ledger (`coinsSource: "local"`) when PlayforFun is slow, rate-limited, or has not seen the player yet. `pendingCoins` is the total of recharges still waiting for delivery.

New application builds use New Relic rather than GlitchTip/Sentry. Follow `infra/newrelic/README.md` to provision the private server ingest key and generated web Browser agent before deploying `api`, `web`, or `admin`. Check that telemetry from API, WEB, ADMIN, PRODUCER and MOBILE is visible in New Relic before stopping the legacy GlitchTip containers. Keep old volumes and database records; do not run a data deletion command. The standalone GlitchTip Compose file remains available only for historical recovery.

## 5. Local Docker and the mobile release

Run these from a development checkout. Use the project's local environment and simulator or test device.

```bash
make local-up
make health
```

Build Android from a workstation with the project's Android signing configuration. Publish the AAB through the normal mobile release process for existing users to receive the wallet and other mobile fixes.

```bash
cd apps/mobile
npm ci
npm test -- --runInBand --watchman=false
npx tsc --noEmit
npm run build:bundle:release
```

The AAB is written to `apps/mobile/MaxxPixels-release-v1.0.37.aab`. Use `npm run build:apk:release` for a signed APK to test directly on an Android device. Build iOS through the project's existing Xcode signing and release process.

## Verification performed

- Reproduced the legacy schema failures in Docker, applied both migrations, and verified refresh-token issuance and rotation, Admin dashboard session checks, and device revocation. Existing test rows were preserved.
- Tested PostgreSQL certificate verification and API startup with a non-superuser role against a disposable database.
- Verified first-time portal enrollment and the QR in local tests. The MSG91 and Razorpay tests used simulated provider responses.
- Opened the live PlayforFun arena as a synthetic viewer. The test established the signed launch flow. Production recharge delivery requires checking the VPS Games logs.
