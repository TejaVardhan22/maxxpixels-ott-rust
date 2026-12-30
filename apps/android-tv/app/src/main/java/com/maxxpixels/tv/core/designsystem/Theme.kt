package com.maxxpixels.tv.core.designsystem

import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.darkColorScheme

val MaxxRed = Color(0xFFE50914)
val MaxxBg = Color(0xFF0B0B0F)
val MaxxSurface = Color(0xFF18181D)
val MaxxText = Color(0xFFF5F5F5)
val MaxxMuted = Color(0xFFB3B3B3)

@OptIn(ExperimentalTvMaterial3Api::class)
private val scheme = darkColorScheme(
    primary = MaxxRed,
    secondary = MaxxRed,
    background = MaxxBg,
    surface = MaxxSurface,
    onPrimary = Color.White,
    onBackground = MaxxText,
    onSurface = MaxxText,
)

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun MaxxTvTheme(content: @Composable () -> Unit) {
    MaterialTheme(colorScheme = scheme, content = content)
}
