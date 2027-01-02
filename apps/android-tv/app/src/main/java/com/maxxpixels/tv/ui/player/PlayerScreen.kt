package com.maxxpixels.tv.ui.player

import android.net.Uri
import android.util.Log
import android.view.KeyEvent
import android.view.ViewGroup
import android.widget.FrameLayout
import androidx.annotation.OptIn
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.focusable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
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
import com.maxxpixels.shared.ads.NativeAdPlayback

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
    var controlsVisible by remember { mutableStateOf(true) }
    var playing by remember { mutableStateOf(false) }
    var position by remember { mutableLongStateOf(0L) }
    var duration by remember { mutableLongStateOf(0L) }
    val playFocus = remember { FocusRequester() }
    val videoFocus = remember { FocusRequester() }

    val exoPlayer = remember {
        ExoPlayer.Builder(context).build().apply {
            playWhenReady = true
        }
    }

    val adPlayer = remember(exoPlayer) {
        NativeAdPlayback(exoPlayer, report = vm::reportVideoAd, onContentError = { playerError = it })
    }
    val adState by adPlayer.ui.collectAsState()
    val skipFocus = remember { FocusRequester() }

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
            vm.reportStop(adPlayer.positionSeconds(), adPlayer.durationSeconds())
            exoPlayer.release()
        }
    }

    DisposableEffect(exoPlayer) {
        val listener = object : Player.Listener {
            override fun onIsPlayingChanged(isPlaying: Boolean) { playing = isPlaying }

            override fun onPlayerError(error: PlaybackException) {
                // The shared controller handles ad errors and content errors separately.
            }

            override fun onVideoSizeChanged(videoSize: VideoSize) {
                Log.d("MaxxPlayer", "VideoSize=${videoSize.width}x${videoSize.height} ratio=${videoSize.pixelWidthHeightRatio}")
            }
        }
        exoPlayer.addListener(listener)
        onDispose { exoPlayer.removeListener(listener) }
    }

    LaunchedEffect(state.playback, state.error) {
        if (state.error != null) return@LaunchedEffect
        val playback = state.playback ?: return@LaunchedEffect
        val url = playback.manifestUrl ?: playback.streamUrl ?: return@LaunchedEffect
        vm.startProgress(adPlayer::positionSeconds, adPlayer::durationSeconds)
        adPlayer.run(url, (playback.resumePositionSeconds ?: 0) * 1000L, playback.adBreaks)
    }

    LaunchedEffect(state.error) { if (state.error != null) exoPlayer.pause() }

    val ready = !state.loading && state.error == null && playerError == null
    fun seekBy(delta: Long) {
        if (adState.active) return
        val last = exoPlayer.duration.takeIf { it > 0 } ?: Long.MAX_VALUE
        exoPlayer.seekTo((exoPlayer.currentPosition + delta).coerceIn(0L, last))
    }
    fun togglePlayback() { if (exoPlayer.isPlaying) exoPlayer.pause() else exoPlayer.play() }
    BackHandler(ready && controlsVisible && !adState.active) { controlsVisible = false }
    LaunchedEffect(ready, controlsVisible, adState.active, adState.skipIn == 0) {
        if (adState.active) {
            if (adState.skipIn == 0) runCatching { skipFocus.requestFocus() }
        } else if (ready) {
            if (controlsVisible) playFocus.requestFocus() else videoFocus.requestFocus()
        }
    }
    LaunchedEffect(exoPlayer, ready) {
        while (ready) {
            position = exoPlayer.currentPosition.coerceAtLeast(0L)
            duration = exoPlayer.duration.coerceAtLeast(0L)
            delay(500)
        }
    }
    Box(
        modifier = Modifier.fillMaxSize().background(Color.Black)
            .onPreviewKeyEvent { event ->
                val native = event.nativeKeyEvent
                if (!ready || native.action != KeyEvent.ACTION_DOWN) false
                else if (adState.active) {
                    // Remote seeking cannot bypass a non-skippable ad.
                    native.keyCode in listOf(KeyEvent.KEYCODE_MEDIA_FAST_FORWARD, KeyEvent.KEYCODE_MEDIA_REWIND, KeyEvent.KEYCODE_MEDIA_NEXT, KeyEvent.KEYCODE_MEDIA_PREVIOUS)
                } else when (native.keyCode) {
                    KeyEvent.KEYCODE_MEDIA_PLAY_PAUSE -> { togglePlayback(); true }
                    KeyEvent.KEYCODE_MEDIA_PLAY -> { exoPlayer.play(); true }
                    KeyEvent.KEYCODE_MEDIA_PAUSE -> { exoPlayer.pause(); true }
                    KeyEvent.KEYCODE_MEDIA_FAST_FORWARD -> { seekBy(10_000); true }
                    KeyEvent.KEYCODE_MEDIA_REWIND -> { seekBy(-10_000); true }
                    KeyEvent.KEYCODE_DPAD_CENTER, KeyEvent.KEYCODE_ENTER,
                    KeyEvent.KEYCODE_DPAD_UP, KeyEvent.KEYCODE_DPAD_DOWN -> {
                        if (!controlsVisible) { controlsVisible = true; true } else false
                    }
                    KeyEvent.KEYCODE_DPAD_LEFT, KeyEvent.KEYCODE_DPAD_RIGHT -> {
                        if (!controlsVisible) {
                            seekBy(if (native.keyCode == KeyEvent.KEYCODE_DPAD_LEFT) -10_000 else 10_000)
                            controlsVisible = true
                            true
                        } else false
                    }
                    else -> false
                }
            }.then(if (ready && !controlsVisible) Modifier.focusRequester(videoFocus).focusable() else Modifier)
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
                            useController = false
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
                            isFocusable = false
                            isFocusableInTouchMode = false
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

                if (adState.active) {
                    Row(Modifier.align(Alignment.BottomEnd).padding(36.dp), verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                        Text("Advertisement • ${formatPlaybackTime(adState.remainingMs)}", color = Color.White)
                        if (adState.skipIn == 0) PlayerControl("Skip Ad", Modifier.focusRequester(skipFocus), onClick = adPlayer::skip)
                        else adState.skipIn?.let { Text("Skip in ${it}s", color = Color.White) }
                    }
                } else if (controlsVisible) {
                    Column(Modifier.align(Alignment.BottomCenter).fillMaxWidth()
                        .background(Brush.verticalGradient(listOf(Color.Transparent, Color.Black.copy(alpha = 0.95f))))
                        .padding(horizontal = 40.dp, vertical = 30.dp),
                        verticalArrangement = Arrangement.spacedBy(14.dp)) {
                        Text(state.playback?.title.orEmpty(), fontSize = 24.sp, color = Color.White)
                        Box(Modifier.fillMaxWidth().height(5.dp).background(Color.White.copy(alpha = 0.35f), RoundedCornerShape(3.dp))) {
                            val fraction = if (duration > 0) (position.toFloat() / duration).coerceIn(0f, 1f) else 0f
                            Box(Modifier.fillMaxWidth(fraction).fillMaxHeight().background(MaxxRed, RoundedCornerShape(3.dp)))
                        }
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Text(formatPlaybackTime(position), color = Color.White)
                            Text(formatPlaybackTime(duration), color = Color.White)
                        }
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
                            PlayerControl("−10s", onClick = { seekBy(-10_000) })
                            PlayerControl(if (playing) "Pause" else "Play", Modifier.focusRequester(playFocus), onClick = { togglePlayback() })
                            PlayerControl("+10s", onClick = { seekBy(10_000) })
                            PlayerControl("Aspect: ${videoResizeMode.label}", onClick = {
                                videoResizeMode = when (videoResizeMode) {
                                    VideoResizeMode.FIT -> VideoResizeMode.ZOOM
                                    VideoResizeMode.ZOOM -> VideoResizeMode.FILL
                                    VideoResizeMode.FILL -> VideoResizeMode.FIT
                                }
                            })
                            PlayerControl("Hide", onClick = { controlsVisible = false })
                            PlayerControl("Exit", onClick = onBack)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PlayerControl(label: String, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Button(onClick = onClick, modifier = modifier, colors = ButtonDefaults.colors(
        containerColor = Color(0xFF30333A), contentColor = Color.White,
        focusedContainerColor = Color.White, focusedContentColor = Color.Black
    )) { Text(label) }
}

private fun formatPlaybackTime(milliseconds: Long): String {
    val seconds = milliseconds.coerceAtLeast(0L) / 1000
    return if (seconds >= 3600) "%d:%02d:%02d".format(seconds / 3600, seconds / 60 % 60, seconds % 60)
    else "%02d:%02d".format(seconds / 60, seconds % 60)
}
