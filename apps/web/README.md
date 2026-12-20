# OTT Web (standalone)

Next.js consumer website. **This folder is an independent project** — it does not use the `ott-platform` workspace or a separate `@ott/shared` npm package.

## API client

Consumer API client, React Query hooks, and types are vendored under [`lib/shared`](./lib/shared). Imports use `@ott/shared`, resolved via `tsconfig.json` paths.

## Setup

```bash
npm install
npm run dev
```

For local NestJS integration, start the backend on port `8081` and keep these values in `.env.local`:

```bash
API_BACKEND_URL=http://127.0.0.1:8081
NEXT_PUBLIC_API_BASE_URL=/api/v1
```

The browser calls the API via Next.js rewrites. For production packaging and
systemd setup, see the [bare VPS deployment guide](../../deploy/bare-metal/BARE_METAL_DEPLOYMENT_GUIDE.md).

## Scripts

- `npm run dev` — development
- `npm run build` / `npm run start` — production
- `npm run typecheck` — TypeScript
- `npm run lint` — ESLint
- `npm run test:e2e` — Playwright (optional)


## Web display advertising (AdSense)

Create responsive Display ad units for the approved MaxxPixels website in
AdSense, then set the following public **build-time** values in the deployment
environment (Docker Compose reads the project `.env`, generated from `.env.ott` and `.env.games` when split sources exist). The following IDs match the four display units in the MaxxPixels AdSense account:

```dotenv
NEXT_PUBLIC_GOOGLE_ADSENSE_CLIENT_ID=ca-pub-2191993313473081
NEXT_PUBLIC_ADSENSE_SLOT_HOME=6669507511
NEXT_PUBLIC_ADSENSE_SLOT_EXPLORE=2900643733
NEXT_PUBLIC_ADSENSE_SLOT_DETAIL=9585471586
NEXT_PUBLIC_ADSENSE_SLOT_PLAYER=5628722730
# Optional numeric fallback for any unset placement:
NEXT_PUBLIC_GOOGLE_ADSENSE_DEFAULT_SLOT=
```

Compose defaults to these MaxxPixels units if the variables are absent. Replace all unit IDs if using a different publisher. An explicitly empty/invalid slot with
no valid fallback renders nothing. Rebuild and redeploy the web image after
editing these variables; they're embedded by Next.js at build time.
A playback banner is only rendered when playback is available and the
backend explicitly allows ads. No banner is rendered on the playback error
or subscription screens. Unfilled units collapse. The internal banner event
counts only a filled, visible unit, once per mount; official payment and
impression reporting remains in AdSense. Google must complete site/account activation before paid ads can serve; configuring IDs does not override account review, payment setup, policy restrictions or no-fill.

Local policy tests: `node --test src/components/ads/bannerPolicy.test.mjs`.

## Public submission CAPTCHA

Viewer OTP requests/resends and public producer OTP dispatch, content submission
and agreement/KYC submission require Google reCAPTCHA. Keep the secret key in
the private backend environment, configure `NEXT_PUBLIC_RECAPTCHA_SITE_KEY` at
web build time, and include the actual web host in `RECAPTCHA_ALLOWED_HOSTS`.
A fresh CAPTCHA is required for each protected submission. Existing OTP and
producer verification-token checks remain required. Rebuild API and web together.
Native viewer OTP enforcement is controlled by `REQUIRE_VIEWER_OTP_CAPTCHA`;
confirm supported Android/TV builds handle the challenge before turning it on.
