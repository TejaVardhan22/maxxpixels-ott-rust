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
environment (Docker Compose reads the project `.env`):

```dotenv
NEXT_PUBLIC_GOOGLE_ADSENSE_CLIENT_ID=ca-pub-2191993313473081
NEXT_PUBLIC_ADSENSE_SLOT_HOME=
NEXT_PUBLIC_ADSENSE_SLOT_EXPLORE=
NEXT_PUBLIC_ADSENSE_SLOT_DETAIL=
NEXT_PUBLIC_ADSENSE_SLOT_PLAYER=
# Optional numeric fallback for any unset placement:
NEXT_PUBLIC_GOOGLE_ADSENSE_DEFAULT_SLOT=
```

Use the actual 10-digit AdSense display unit IDs. An unset/invalid slot with
no valid fallback renders nothing. Rebuild and redeploy the web image after
editing these variables; they're embedded by Next.js at build time.
A playback banner is only rendered when playback is available and the
backend explicitly allows ads. No banner is rendered on the playback error
or subscription screens. Unfilled units collapse. The internal banner event
counts only a filled, visible unit, once per mount; official payment and
impression reporting remains in AdSense.

Local policy tests: `node --test src/components/ads/bannerPolicy.test.mjs`.
