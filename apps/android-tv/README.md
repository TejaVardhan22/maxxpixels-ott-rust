# MaxxPixels Android TV (Kotlin / Compose TV)

Production-oriented Android TV app for MaxxPixels OTT, built as an **additive** app (`apps/android-tv`) reusing the existing Go monolith backend and existing mobile/web contracts.

## Stack
- Kotlin, Jetpack Compose for TV (`androidx.tv:tv-material`, `tv-foundation`)
- MVVM + repository layer (Hilt DI)
- Retrofit + OkHttp + Kotlinx Serialization
- Media3 ExoPlayer (HLS/DASH)
- Coil, DataStore
- Sentry dependency included for monitoring integration

## Reused backend APIs (no backend changes)
- Auth: `/auth/send-otp`, `/auth/verify-otp`, `/auth/login`, `/auth/refresh`, `/auth/profile`, `/auth/logout`
- TV QR login: `/auth/tv/code`, `/auth/tv/poll/{code}` (existing backend endpoints)
- Catalog/Home: `/cms/banners`, `/cms/sections`, `/catalog/{id}`, `/catalog/seasons/{seasonId}/episodes`, `/search`, `/content/trending`, `/contents`
- Engagement: `/watchlist`, `/watch/continue-watching`, `/playback/progress`
- Playback: `/video/play`, `/playback/heartbeat`, `/playback/stop`
- Subscription: `/plans`, `/payments/my-subscription`
- Devices: `/devices/register`

Base URL is configured in `app/build.gradle.kts` (`BuildConfig.API_BASE_URL`).

## TV features implemented (v1 scaffold)
- Leanback launcher + TV banner (`AndroidManifest.xml`)
- Splash/session restore
- Login: phone OTP + QR TV code polling
- Home: hero banner + focusable horizontal rails (D-pad)
- Details: movie/series, seasons/episodes, play, watchlist
- Player: Media3 ExoPlayer (HLS/DASH), resume, progress/heartbeat/stop, remote seek/play-pause
- Search, Watchlist, Subscription, Profile/logout
- TV subscription purchase is CTA-only (mobile/web) — no independent TV billing

## Build
Prereqs: Android Studio (JDK 17), Android SDK 35, TV emulator/device.

```bash
cd apps/android-tv
./gradlew :app:assembleDebug
./gradlew :app:assembleRelease
```

APKs:
- Debug: `app/build/outputs/apk/debug/app-debug.apk`
- Release: `app/build/outputs/apk/release/app-release.apk` (configure signing before production release)

## Install (Android TV / ADB)
```bash
adb connect <TV_IP>:5555
adb install -r app/build/outputs/apk/debug/app-debug.apk
adb shell am start -n com.maxxpixels.tv/.MainActivity
```

## Notes / next hardening
- Configure real release signing (`signingConfigs.release`) and keystore secrets outside git.
- Confirm TV QR poll response payload on target env (endpoints exist; payload shape can vary).
- Add subtitle/audio/quality selector overlay and next-episode autoplay UX on top of Media3.
- Add Room caching for home/search recents and Sentry DSN config.
- Run on Android TV emulator + real Google TV/Fire TV device for D-pad QA.
