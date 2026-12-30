package com.maxxpixels.tv

import android.app.Application
import dagger.hilt.android.HiltAndroidApp
import io.sentry.android.core.SentryAndroid

@HiltAndroidApp
class MaxxPixelsTvApp : Application() {
    override fun onCreate() {
        super.onCreate()
        initSentry()
    }

    private fun initSentry() {
        val dsn = BuildConfig.SENTRY_DSN.trim()
        val enabled = BuildConfig.SENTRY_ENABLED && dsn.startsWith("https://") && dsn.contains("@")
        if (!enabled) return

        runCatching {
            SentryAndroid.init(this) { options ->
                options.dsn = dsn
                options.isEnableAutoSessionTracking = true
                options.isSendDefaultPii = false
                options.environment = if (BuildConfig.DEBUG) "debug" else "release"
                options.release = "com.maxxpixels.tv@${BuildConfig.VERSION_NAME}+${BuildConfig.VERSION_CODE}"
            }
        }
    }
}
