package com.maxxpixels.shared.ads

import androidx.media3.common.MediaItem
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.exoplayer.ExoPlayer
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow

data class AdPlaybackUi(val active: Boolean = false, val remainingMs: Long = 0, val skipIn: Int? = null, val clickUrl: String? = null)

 /** One player, one session. Ad positions are never reported as content progress. */
class NativeAdPlayback(
    private val player: ExoPlayer,
    private val report: (AdBreak, AdCreative, String) -> Unit,
    private val onContentError: (String) -> Unit
) {
    private val _ui = MutableStateFlow(AdPlaybackUi())
    val ui = _ui.asStateFlow()
    private var inBreak = false
    private var position = 0L
    private var duration = 0L
    private var contentLoaded = false
    private var skipRequested = false
    private var current: Pair<AdBreak, AdCreative>? = null
    private var failure: PlaybackException? = null
    private var firstFrame = false
    private var contentEnded = false

    fun positionSeconds(): Int = if (inBreak || !contentLoaded || contentEnded) (position / 1000).toInt() else (player.currentPosition.coerceAtLeast(0) / 1000).toInt()
    fun durationSeconds(): Int = if (inBreak || !contentLoaded || contentEnded) (duration / 1000).toInt() else (player.duration.coerceAtLeast(0) / 1000).toInt()
    fun skip() { if (_ui.value.active && _ui.value.skipIn == 0) skipRequested = true }
    fun click(): String? {
        val (item, ad) = current ?: return null
        if (!firstFrame || ad.clickUrl == null) return null
        NativeVast.beacons(ad.clickTracking)
        report(item, ad, "CLICK")
        return ad.clickUrl
    }

    private fun load(url: String, positionMs: Long = 0L, play: Boolean = true) {
        failure = null
        firstFrame = false
        player.stop()
        player.setMediaItem(MediaItem.fromUri(url), positionMs)
        player.prepare()
        player.playWhenReady = play
    }

    suspend fun run(url: String, resumeMs: Long, breaks: List<AdBreak>) {
        position = resumeMs.coerceAtLeast(0)
        duration = 0
        contentLoaded = false
        contentEnded = false
        val played = mutableSetOf<String>()
        val listener = object : Player.Listener {
            override fun onPlayerError(error: PlaybackException) { failure = error }
            override fun onRenderedFirstFrame() { firstFrame = true }
        }
        player.addListener(listener)
        try {
            for (item in breaks.filter { it.placement == "pre" }) {
                played += item.key
                playAd(item)
            }
            // A resume must not replay mid-roll breaks already passed.
            breaks.filter { it.placement == "mid" && it.at * 1000 < position }.forEach { played += it.key }
            contentLoaded = true
            load(url, position)
            while (currentCoroutineContext().isActive) {
                delay(250)
                failure?.let { player.pause(); onContentError(it.message ?: "Playback unavailable"); return }
                if (player.duration > 0) duration = player.duration
                position = player.currentPosition.coerceAtLeast(0)
                if (player.playbackState == Player.STATE_ENDED) {
                    contentEnded = true
                    for (item in breaks.filter { it.placement == "post" && it.key !in played }) {
                        played += item.key
                        playAd(item)
                    }
                    // Restore content at the end, so the ad is not mistaken for the movie.
                    if (breaks.any { it.placement == "post" }) load(url, position, play = false)
                    return
                }
                val next = breaks.firstOrNull { it.placement == "mid" && it.key !in played && position / 1000 >= it.at }
                if (next != null && player.isPlaying) {
                    played += next.key
                    playAd(next)
                    load(url, position)
                }
            }
        } finally {
            if (!inBreak && contentLoaded && !contentEnded && current == null) {
                runCatching {
                    position = player.currentPosition.coerceAtLeast(0)
                    if (player.duration > 0) duration = player.duration
                }
            }
            contentLoaded = false
            runCatching { player.removeListener(listener) }
            current = null
            inBreak = false
            _ui.value = AdPlaybackUi()
        }
    }

    private suspend fun playAd(item: AdBreak) {
        inBreak = true
        player.pause()
        _ui.value = AdPlaybackUi(active = true)
        var savedSpeed = player.playbackParameters
        try {
            val ad = NativeVast.resolve(item) ?: return
            current = item to ad
            skipRequested = false
            player.setPlaybackSpeed(1f)
            load(ad.media)
            var started = false
            var lastPlaying = false
            val fired = mutableSetOf<String>()
            fun fire(name: String, once: Boolean = true) {
                if (!once || fired.add(name)) NativeVast.beacons(ad.tracking[name].orEmpty())
            }
            var wait = 0
            var lastPos = -1L
            var stalled = 0
            while (currentCoroutineContext().isActive) {
                delay(250)
                if (failure != null) { fire("error"); report(item, ad, "ERROR"); break }
                val pos = player.currentPosition.coerceAtLeast(0)
                val dur = player.duration.coerceAtLeast(0)
                val playing = player.isPlaying
                if (!started && firstFrame && (playing || pos > 0)) {
                    started = true
                    NativeVast.beacons(ad.impressions)
                    fire("creativeView"); fire("start")
                    report(item, ad, "IMPRESSION")
                }
                if (started) {
                    if (lastPlaying && !playing && player.playbackState == Player.STATE_READY) fire("pause", false)
                    if (!lastPlaying && playing && pos > 500) fire("resume", false)
                    if (dur > 0) {
                        if (pos * 4 >= dur) fire("firstQuartile")
                        if (pos * 2 >= dur) fire("midpoint")
                        if (pos * 4 >= dur * 3) fire("thirdQuartile")
                    }
                }
                lastPlaying = playing
                val skipIn = ad.skipAfter?.let { (it - (pos / 1000).toInt()).coerceAtLeast(0) }
                _ui.value = AdPlaybackUi(true, (dur - pos).coerceAtLeast(0), if (started) skipIn else null, if (started) ad.clickUrl else null)
                if (skipRequested && started && skipIn == 0) { fire("skip"); report(item, ad, "SKIP"); break }
                if (player.playbackState == Player.STATE_ENDED) {
                    if (started) { fire("complete"); report(item, ad, "COMPLETE") }
                    break
                }
                if (!started && ++wait >= 60) { fire("error"); report(item, ad, "ERROR"); break }
                if (pos == lastPos && player.playWhenReady && player.playbackState == Player.STATE_BUFFERING) stalled++ else stalled = 0
                lastPos = pos
                if (stalled >= 60) { fire("error"); report(item, ad, "ERROR"); break }
            }
        } finally {
            runCatching { player.stop(); player.playbackParameters = savedSpeed }
            current = null
            if (currentCoroutineContext().isActive) inBreak = false
            _ui.value = AdPlaybackUi()
        }
    }
}
