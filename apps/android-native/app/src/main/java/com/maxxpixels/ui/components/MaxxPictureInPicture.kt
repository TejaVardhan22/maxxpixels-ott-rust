package com.maxxpixels.ui.components

import android.app.Activity
import android.app.PictureInPictureParams
import android.os.Build
import android.util.Rational
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext

/**
 * Picture-in-Picture (PiP) support for the cinema player.
 * On Android O+, the Activity handles PiP entry via onUserLeaveHint.
 *
 * Usage in MainActivity:
 *   override fun onUserLeaveHint() {
 *       if (isPlaying) enterPictureInPictureMode(params)
 *   }
 */
@Composable
fun MaxxPictureInPicture(
    modifier: Modifier = Modifier,
    onEnterPip: () -> Unit = {}
) {
    val context = LocalContext.current

    LaunchedEffect(context) {
        // PiP entry is handled at the Activity level via onUserLeaveHint
        // This composable just provides the API surface
        Unit
    }
}

/**
 * Helper to enter PiP from an Activity.
 */
fun Activity.enterPictureInPicture() {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
        val params = PictureInPictureParams.Builder()
            .setAspectRatio(Rational(16, 9))
            .build()
        enterPictureInPictureMode(params)
    }
}
