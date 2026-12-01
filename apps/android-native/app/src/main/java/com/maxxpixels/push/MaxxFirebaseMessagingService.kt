package com.maxxpixels.push

import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import com.maxxpixels.data.repository.MaxxRepository
import dagger.hilt.android.AndroidEntryPoint
import kotlinx.coroutines.launch
import javax.inject.Inject

@AndroidEntryPoint
class MaxxFirebaseMessagingService : FirebaseMessagingService() {

    @Inject lateinit var repository: MaxxRepository

    override fun onNewToken(token: String) {
        super.onNewToken(token)
        // Register FCM token with backend: POST /auth/device-token
        val deviceId = repository.sessionManager.getOrCreateDeviceId()
        kotlinx.coroutines.GlobalScope.launch {
            repository.registerDeviceToken(
                fcmToken = token,
                platform = "ANDROID",
                deviceId = deviceId
            )
        }
    }

    override fun onMessageReceived(remoteMessage: RemoteMessage) {
        super.onMessageReceived(remoteMessage)

        remoteMessage.data.takeIf { it.isNotEmpty() }?.let { handleDataPayload(it) }

        remoteMessage.notification?.let { notification ->
            showNotification(notification.title ?: "MaxxPixels", notification.body ?: "")
        }
    }

    private fun handleDataPayload(data: Map<String, String>) {
        val action = data["action"] ?: return
        val deepLink = data["deep_link"] ?: data["url"] ?: return

        val intent = Intent("com.maxxpixels.ACTION_DEEP_LINK").apply {
            putExtra("action", action)
            putExtra("deep_link", deepLink)
            addFlags(Intent.FLAG_INCLUDE_STOPPED_PACKAGES)
        }
        sendBroadcast(intent)
    }

    private fun showNotification(title: String, body: String) {
        val channelId = "maxxpixels_push"
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(
                channelId,
                "MaxxPixels Notifications",
                NotificationManager.IMPORTANCE_HIGH
            ).apply {
                description = "OTT app notifications"
                lightColor = 0xFF6D2E.toInt()
                enableLights(true)
            }
            (getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager)
                .createNotificationChannel(channel)
        }

        val notification = NotificationCompat.Builder(this, channelId)
            .setSmallIcon(android.R.drawable.ic_dialog_info)
            .setContentTitle(title)
            .setContentText(body)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setAutoCancel(true)
            .setColor(0xFF6D2E.toInt())
            .build()

        NotificationManagerCompat.from(this).notify(1001, notification)
    }
}
