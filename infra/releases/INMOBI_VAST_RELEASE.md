# MaxxPixels production VAST release

Base: 56b80c836cf73daf8b8d22c5ca225af658515b73 (`codex/deploy-prep`).

This release patch isolates the AVOD waterfall and ad-provider attribution changes from unrelated uncommitted changes in the workspace. It also corrects the stale Sentry middleware reference in the playback controller test. It does not change database schema, subscriptions, existing admin credentials, ad placements, or live provider credentials.

## Publish and deploy

In the project owner's normal local Terminal:

```sh
cd ~/Desktop/maxx-projects
bash infra/releases/publish-inmobi-vast.sh
```

The script checks the exact base commit, branch, empty Git index and remote branch before staging the patch. It never uses `git add .` or force-pushes.

Only after a successful push, on the production server:

```sh
cd /opt/maxxpixels-ott-rust
GIT_BRANCH=codex/deploy-prep ./deploy.sh api web admin
git log -1 --oneline
docker compose ps api web admin
docker logs --since 5m maxx-monolith
```

The production deployment script checks existing New Relic ingest configuration. A separate Android release APK must be built and distributed for Android devices to use the updated client.

## InMobi activation

InMobi support inquiry was submitted successfully on 2026-12-20 for Video (VAST API) placement 10000862433, configured for Google SDK Bidding. The existing placement was not changed. The request asks for the approved production VAST URL, required macros, separate web or SSAI inventory requirements, and sandbox testing instructions. Await the reply at the registered publisher email.

Do not use a placement ID or an inferred/hardcoded URL as a VAST tag. After receiving an approved compatible HTTPS endpoint, save it in Admin → Ad Monetization & IMA → InMobi video VAST tag. Existing clients retain MaxxPixels first; if it returns no playable ad, updated clients try InMobi. If both return no ad, the movie continues. Mid/post-roll controls require correctly configured MediaTailor. An approved endpoint hosted outside the current InMobi-domain allowlist requires review of that allowlist.

Verify on approved InMobi sandbox/test devices before assessing legitimate production playback and impressions. Avoid repeated artificial live impressions.

## Verification completed on isolated patched base

- Go service/controller VAST/SSAI and playback proxy tests passed.
- Web, admin, Android TypeScript checks passed.
- 3 mobile VAST tests and 2 mocked web waterfall tests passed.
- The patch passes Git's cached apply check.

Not yet completed: GitHub publish, server deployment, signed updated APK, live InMobi ad fill/playback and New Relic verification.
