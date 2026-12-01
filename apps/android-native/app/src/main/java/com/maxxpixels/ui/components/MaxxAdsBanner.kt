package com.maxxpixels.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.width
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.maxxpixels.ui.theme.MaxxColors

/**
 * Google Mobile Ads banner placeholder.
 * Replaces react-native-google-mobile-ads from RN.
 *
 * To enable real ads, replace this composable with an AndroidView wrapping
 * com.google.android.gms.ads.AdView and load ads via AdRequest.Builder().build().
 *
 * Test ad unit ID: ca-app-pub-3940256099942544/6300978111
 */
@Composable
fun MaxxAdsBanner(adUnitId: String = "ca-app-pub-3940256099942544/6300978111") {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .height(52.dp)
            .background(MaxxColors.CinemaBlack),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = androidx.compose.foundation.layout.Arrangement.Center
    ) {
        Text(
            text = "Ad",
            color = MaxxColors.TextSecondary,
            fontSize = 12.sp,
            fontWeight = FontWeight.Medium
        )
    }
}
