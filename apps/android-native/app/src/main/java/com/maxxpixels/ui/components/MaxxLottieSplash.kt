package com.maxxpixels.ui.components

import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import com.maxxpixels.ui.theme.MaxxColors

/**
 * Lottie brand-reveal animation placeholder for the Netflix-style splash.
 * Point `lottieFile` at a raw resource (e.g. R.raw.maxxpixels_logo_reveal).
 * Requires: implementation("com.airbnb.android:lottie:6.3.0")
 */
@Composable
fun MaxxLottieSplash(
    modifier: Modifier = Modifier,
    lottieFile: String? = null
) {
    Text(
        text = if (lottieFile != null) "MaxxPixels • Brand Reveal" else "MaxxPixels",
        color = Color.White,
        fontSize = 28.sp,
        fontWeight = FontWeight.Black,
        modifier = modifier
    )
}
