package com.maxxpixels

import android.app.Application
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import android.graphics.Bitmap
import android.media.AudioAttributes
import android.net.Uri
import android.os.Build
import android.util.Log
import com.newrelic.agent.android.NewRelic
import com.newrelic.agent.android.FeatureFlag
import com.facebook.drawee.backends.pipeline.Fresco
import com.facebook.imagepipeline.core.ImagePipelineConfig
import com.facebook.react.PackageList
import com.facebook.react.ReactApplication
import com.facebook.react.ReactHost
import com.facebook.react.ReactNativeApplicationEntryPoint.loadReactNative
import com.facebook.react.defaults.DefaultReactHost.getDefaultReactHost

class MainApplication : Application(), ReactApplication {

  override val reactHost: ReactHost by lazy {
    getDefaultReactHost(
      context = applicationContext,
      packageList =
        PackageList(this).packages.apply {
          // Packages that cannot be autolinked yet can be added manually here
          add(SystemUiPackage())
        },
    )
  }

  override fun onCreate() {
    super.onCreate()
    initNewRelic()
    initFrescoBitmapOptimizations()
    createNotificationChannels()
    loadReactNative(this)
  }

  private fun initNewRelic() {
    val token = BuildConfig.NEW_RELIC_ANDROID_APP_TOKEN
    if (token.isBlank()) return

    try {
      NewRelic.enableFeature(FeatureFlag.NativeReporting)
      NewRelic.disableFeature(FeatureFlag.HttpResponseBodyCaptureEnabled)
      // Network events can contain playback-ticket URL paths. Enable only after a privacy review.
      if (BuildConfig.NEW_RELIC_ANDROID_NETWORK_ENABLED) {
        NewRelic.enableFeature(FeatureFlag.NetworkRequests)
        NewRelic.enableFeature(FeatureFlag.NetworkErrorRequests)
      } else {
        NewRelic.disableFeature(FeatureFlag.NetworkRequests)
        NewRelic.disableFeature(FeatureFlag.NetworkErrorRequests)
      }
      NewRelic.withApplicationToken(token)
        .withCrashReportingEnabled(true)
        .start(applicationContext)
    } catch (error: Exception) {
      // Monitoring must not block the OTT app from starting.
      Log.w("MaxxPixels", "New Relic Android monitoring could not start")
    }
  }

  private fun initFrescoBitmapOptimizations() {
    try {
      val pipelineConfig = ImagePipelineConfig.newBuilder(this)
        .setDownsampleEnabled(true)
        .setResizeAndRotateEnabledForNetwork(true)
        .setBitmapsConfig(Bitmap.Config.RGB_565)
        .build()
      Fresco.initialize(this, pipelineConfig)
    } catch (ignored: Exception) {
      // Fallback to default Fresco pipeline if already initialized
    }
  }

  private fun createNotificationChannels() {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
      val notificationManager = getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager
          ?: return

      val soundUri = Uri.parse("android.resource://${packageName}/raw/maxxpixels_notify")
      val audioAttributes = AudioAttributes.Builder()
        .setUsage(AudioAttributes.USAGE_NOTIFICATION)
        .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
        .build()

      // New channel IDs ensure Android applies custom sound (existing channel settings are immutable).
      val alertsChannel = NotificationChannel(
        "maxxpixels_alerts",
        "MaxxPixels Alerts",
        NotificationManager.IMPORTANCE_HIGH
      ).apply {
        description = "MaxxPixels updates, new releases and alerts"
        enableLights(true)
        enableVibration(true)
        setSound(soundUri, audioAttributes)
      }

      val broadcastsChannel = NotificationChannel(
        "maxxpixels_broadcasts",
        "MaxxPixels Broadcasts",
        NotificationManager.IMPORTANCE_HIGH
      ).apply {
        description = "MaxxPixels alerts, content updates and announcements"
        enableLights(true)
        enableVibration(true)
        setSound(soundUri, audioAttributes)
      }

      notificationManager.createNotificationChannel(alertsChannel)
      notificationManager.createNotificationChannel(broadcastsChannel)
    }
  }
}
