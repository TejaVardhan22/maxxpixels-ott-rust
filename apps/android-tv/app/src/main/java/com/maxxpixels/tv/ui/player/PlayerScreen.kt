package com.maxxpixels.tv.ui.player

import android.net.Uri
import android.util.Log
import android.view.KeyEvent
import android.view.ViewGroup
import android.widget.FrameLayout
import androidx.annotation.OptIn
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.media3.common.MediaItem
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.VideoSize
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.hls.HlsMediaSource
import androidx.media3.exoplayer.source.ProgressiveMediaSource
import androidx.media3.ui.AspectRatioFrameLayout
import androidx.media3.ui.PlayerView
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Text
import com.maxxpixels.tv.core.designsystem.MaxxRed

private enum class VideoResizeMode(val label: String, val value: Int) {
    FIT("Fit", AspectRatioFrameLayout.RESIZE_MODE_FIT),
    ZOOM("Zoom", AspectRatioFrameLayout.RESIZE_MODE_ZOOM),
    FILL("Fill", AspectRatioFrameLayout.RESIZE_MODE_FILL),
}

@OptIn(UnstableApi::class)
@Composable
fun PlayerScreen(contentId: Long, episodeId: Long?, onBack: () -> Unit, vm: PlayerViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    val context = LocalContext.current
    val view = LocalView.current
    var playerError by remember { mutableStateOf<String?>(null) }
    var videoResizeMode by remember { mutableStateOf(VideoResizeMode.FIT) }
    var videoSizeText by remember { mutableStateOf("") }

    val exoPlayer = remember {
        ExoPlayer.Builder(context).build().apply {
            playWhenReady = true
        }
    }

    DisposableEffect(Unit) {
        val activity = context as? android.app.Activity ?: (context as? android.content.ContextWrapper)?.baseContext as? android.app.Activity
        val window = activity?.window
        if (window != null) {
            WindowCompat.setDecorFitsSystemWindows(window, false)
            val controller = WindowInsetsControllerCompat(window, view)
            controller.hide(WindowInsetsCompat.Type.systemBars())
            controller.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
        onDispose {
            val pos = (exoPlayer.currentPosition / 1000).toInt().coerceAtLeast(0)
            val dur = (exoPlayer.duration / 1000).toInt().coerceAtLeast(0)
            vm.reportStop(pos, dur)
            exoPlayer.release()
        }
    }

    DisposableEffect(exoPlayer) {
        val listener = object : Player.Listener {
            override fun onPlayerError(error: PlaybackException) {
                playerError = error.message ?: "Playback error"
            }

            override fun onVideoSizeChanged(videoSize: VideoSize) {
                videoSizeText = "${videoSize.width}x${videoSize.height} ar=${videoSize.pixelWidthHeightRatio}"
                Log.d("MaxxPlayer", "VideoSize=${videoSize.width}x${videoSize.height} ratio=${videoSize.pixelWidthHeightRatio}")
            }
        }
        exoPlayer.addListener(listener)
        onDispose { exoPlayer.removeListener(listener) }
    }

    LaunchedEffect(state.playback) {
        val playback = state.playback ?: return@LaunchedEffect
        val url = playback.manifestUrl ?: playback.streamUrl ?: return@LaunchedEffect
        val dataSourceFactory = DefaultHttpDataSource.Factory().setAllowCrossProtocolRedirects(true)
        val mediaItem = MediaItem.Builder().setUri(Uri.parse(url)).build()
        val source = if (url.contains(".m3u8", ignoreCase = true)) {
            HlsMediaSource.Factory(dataSourceFactory).createMediaSource(mediaItem)
        } else {
            ProgressiveMediaSource.Factory(dataSourceFactory).createMediaSource(mediaItem)
        }
        exoPlayer.setMediaSource(source)
        exoPlayer.prepare()
        val resumeMs = ((playback.resumePositionSeconds ?: 0) * 1000L).coerceAtLeast(0L)
        if (resumeMs > 0) exoPlayer.seekTo(resumeMs)
        exoPlayer.playWhenReady = true
        vm.startProgress(
            getPositionSeconds = { (exoPlayer.currentPosition / 1000).toInt().coerceAtLeast(0) },
            getDurationSeconds = { (exoPlayer.duration.takeIf { it > 0 }?.div(1000))?.toInt() ?: 0 }
        )
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black)
    ) {
        when {
            state.loading -> {
                Text("Loading player...", color = Color.White, modifier = Modifier.align(Alignment.Center))
            }
            state.error != null || playerError != null -> {
                Column(Modifier.align(Alignment.Center), horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(state.error ?: playerError ?: "Playback error", color = Color(0xFFFF6B6B))
                    Spacer(Modifier.height(12.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Button(onClick = { playerError = null; vm.load() }, colors = ButtonDefaults.colors(containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Retry") }
                        Button(onClick = onBack, colors = ButtonDefaults.colors(containerColor = Color.DarkGray, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Back") }
                    }
                }
            }
            else -> {
                AndroidView(
                    factory = { ctx ->
                        PlayerView(ctx).apply {
                            player = exoPlayer
                            useController = true
                            setShowBuffering(PlayerView.SHOW_BUFFERING_WHEN_PLAYING)
                            setBackgroundColor(android.graphics.Color.BLACK)
                            setShutterBackgroundColor(android.graphics.Color.BLACK)
                            resizeMode = videoResizeMode.value
                            layoutParams = FrameLayout.LayoutParams(
                                ViewGroup.LayoutParams.MATCH_PARENT,
                                ViewGroup.LayoutParams.MATCH_PARENT
                            )
                            // Ensure the player surface fills the view; aspect ratio handled by resizeMode.
                            setKeepContentOnPlayerReset(true)
                            isFocusable = true
                            isFocusableInTouchMode = true
                            setOnKeyListener { _, keyCode, event ->
                                if (event.action == KeyEvent.ACTION_DOWN) {
                                    when (keyCode) {
                                        KeyEvent.KEYCODE_DPAD_CENTER, KeyEvent.KEYCODE_MEDIA_PLAY_PAUSE -> {
                                            if (exoPlayer.isPlaying) exoPlayer.pause() else exoPlayer.play()
                                            true
                                        }
                                        KeyEvent.KEYCODE_MEDIA_PLAY -> { exoPlayer.play(); true }
                                        KeyEvent.KEYCODE_MEDIA_PAUSE -> { exoPlayer.pause(); true }
                                        KeyEvent.KEYCODE_DPAD_RIGHT -> { exoPlayer.seekTo(exoPlayer.currentPosition + 10_000); true }
                                        KeyEvent.KEYCODE_DPAD_LEFT -> { exoPlayer.seekTo((exoPlayer.currentPosition - 10_000).coerceAtLeast(0)); true }
                                        KeyEvent.KEYCODE_BACK -> { onBack(); true }
                                        else -> false
                                    }
                                } else false
                            }
                            requestFocus()
                        }
                    },
                    update = { playerView ->
                        playerView.player = exoPlayer
                        playerView.resizeMode = videoResizeMode.value
                        playerView.layoutParams = FrameLayout.LayoutParams(
                            ViewGroup.LayoutParams.MATCH_PARENT,
                            ViewGroup.LayoutParams.MATCH_PARENT
                        )
                    },
                    modifier = Modifier.fillMaxSize()
                )

                // Small overlay for resize mode (D-pad reachable). Does not affect video layout.
                Row(
                    modifier = Modifier
                        .align(Alignment.TopEnd)
                        .padding(16.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Button(
                        onClick = {
                            videoResizeMode = when (videoResizeMode) {
                                VideoResizeMode.FIT -> VideoResizeMode.ZOOM
                                VideoResizeMode.ZOOM -> VideoResizeMode.FILL
                                VideoResizeMode.FILL -> VideoResizeMode.FIT
                            }
                        },
                        colors = ButtonDefaults.colors(containerColor = Color(0x88000000), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
                    ) {
                        Text("Aspect: ${videoResizeMode.label}")
                    }
                }
            }
        }
    }
}
