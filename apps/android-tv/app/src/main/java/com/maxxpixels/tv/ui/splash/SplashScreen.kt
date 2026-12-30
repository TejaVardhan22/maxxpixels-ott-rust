package com.maxxpixels.tv.ui.splash

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.Text
import com.maxxpixels.tv.core.datastore.SessionStore
import com.maxxpixels.tv.core.designsystem.MaxxRed
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first

@Composable
fun SplashScreen(sessionStore: SessionStore, onGoHome: () -> Unit, onGoLogin: () -> Unit) {
    LaunchedEffect(Unit) {
        delay(800)
        val session = sessionStore.sessionFlow.first()
        if (session != null && session.accessToken.isNotBlank()) onGoHome() else onGoLogin()
    }
    Box(modifier = Modifier.fillMaxSize().background(Color.Black), contentAlignment = Alignment.Center) {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            Text("MAXXPIXELS", color = MaxxRed, fontSize = 52.sp, fontWeight = FontWeight.ExtraBold)
            Spacer(Modifier.height(12.dp))
            Text("Premium Entertainment on TV", color = Color.White.copy(alpha = 0.8f), fontSize = 20.sp)
        }
    }
}
