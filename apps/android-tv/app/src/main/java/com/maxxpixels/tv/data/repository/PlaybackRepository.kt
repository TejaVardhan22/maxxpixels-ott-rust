package com.maxxpixels.tv.data.repository

import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.remote.*
import com.maxxpixels.tv.data.remote.api.MaxxApi
import com.maxxpixels.tv.data.remote.dto.PlayRequest
import com.maxxpixels.tv.data.remote.dto.ProgressRequest
import com.maxxpixels.tv.data.remote.dto.WatchlistRequest
import com.maxxpixels.tv.domain.model.CatalogItem
import com.maxxpixels.tv.domain.model.PlaybackData
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.coroutines.CancellationException
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class PlaybackRepository @Inject constructor(private val api: MaxxApi) {

    private val syncScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    fun reportVideoAd(contentId: Long, sessionToken: String?, item: com.maxxpixels.shared.ads.AdBreak, ad: com.maxxpixels.shared.ads.AdCreative, event: String) {
        syncScope.launch {
            runCatching { api.reportAdEvent(kotlinx.serialization.json.buildJsonObject {
                put("content_id", kotlinx.serialization.json.JsonPrimitive(contentId))
                put("session_token", kotlinx.serialization.json.JsonPrimitive(sessionToken.orEmpty()))
                put("provider_code", kotlinx.serialization.json.JsonPrimitive(ad.provider))
                put("event_type", kotlinx.serialization.json.JsonPrimitive(event))
                item.campaignId?.let { put("campaign_id", kotlinx.serialization.json.JsonPrimitive(it)) }
                put("metadata", kotlinx.serialization.json.JsonPrimitive("""{"platform":"TV","placement":"${item.placement}"}"""))
            }) }
        }
    }

    suspend fun play(contentId: Long, episodeId: Long? = null): AppResult<PlaybackData> = runCatching {
        val res = api.videoPlay(PlayRequest(contentId = contentId, content_id = contentId, videoId = contentId, video_id = contentId, episodeId = episodeId, episode_id = episodeId, platform = "ANDROID_TV"))
        if (!res.isSuccessful) {
            val msg = unwrapObject(res.body())?.pick("message", "error")?.str() ?: "Playback unavailable"
            return AppResult.Error(msg, res.code())
        }
        val data = parsePlayback(res.body())
        if (data.streamUrl.isNullOrBlank() && data.manifestUrl.isNullOrBlank()) {
            return AppResult.Error("No playable stream returned")
        }
        AppResult.Success(data)
    }.getOrElse { AppResult.Error(it.message ?: "Playback failed", cause = it) }

    suspend fun updateProgress(contentId: Long, episodeId: Long?, positionSeconds: Int, durationSeconds: Int, completed: Boolean = false) {
        runCatching {
            api.updateProgress(ProgressRequest(contentId = contentId, content_id = contentId, episodeId = episodeId, episode_id = episodeId, positionSeconds = positionSeconds, position_seconds = positionSeconds, durationSeconds = durationSeconds, duration_seconds = durationSeconds, completed = completed))
        }
    }

    suspend fun heartbeat(sessionToken: String?, contentId: Long, episodeId: Long?, positionSeconds: Int, durationSeconds: Int): String? {
        if (sessionToken.isNullOrBlank()) return "Playback session unavailable"
        return try {
            val res = api.heartbeat(ProgressRequest(sessionToken = sessionToken, contentId = contentId, episodeId = episodeId, positionSeconds = positionSeconds, durationSeconds = durationSeconds))
            val body = unwrapObject(res.body())
            if (res.code() in listOf(401, 403, 404) || body?.pick("status")?.str() == "revoked" || body?.pick("active")?.bool() == false) {
                body?.pick("message")?.str() ?: "Playback access ended. Please sign in or start again."
            } else null
        } catch (e: CancellationException) { throw e } catch (_: Exception) { null }
    }

    fun stop(sessionToken: String?, contentId: Long, episodeId: Long?, positionSeconds: Int, durationSeconds: Int) {
        if (sessionToken.isNullOrBlank()) return
        syncScope.launch {
            runCatching { api.playbackStop(ProgressRequest(sessionToken = sessionToken, contentId = contentId, episodeId = episodeId, positionSeconds = positionSeconds, durationSeconds = durationSeconds)) }
        }
    }

    suspend fun getWatchlist(): AppResult<List<CatalogItem>> = runCatching {
        val res = api.watchlist()
        if (!res.isSuccessful) return AppResult.Error("Failed to load watchlist", res.code())
        AppResult.Success(unwrapArray(res.body()).map { parseCatalogItem(it) }.filter { it.id > 0 })
    }.getOrElse { AppResult.Error(it.message ?: "Watchlist error", cause = it) }

    suspend fun addToWatchlist(contentId: Long): AppResult<Unit> = runCatching {
        val res = api.addWatchlist(WatchlistRequest(contentId = contentId, content_id = contentId, videoId = contentId, video_id = contentId))
        if (!res.isSuccessful) return AppResult.Error("Could not add to watchlist", res.code())
        AppResult.Success(Unit)
    }.getOrElse { AppResult.Error(it.message ?: "Watchlist error", cause = it) }

    suspend fun removeFromWatchlist(contentId: Long): AppResult<Unit> = runCatching {
        val res = api.removeWatchlist(contentId)
        if (!res.isSuccessful) return AppResult.Error("Could not remove from watchlist", res.code())
        AppResult.Success(Unit)
    }.getOrElse { AppResult.Error(it.message ?: "Watchlist error", cause = it) }

    suspend fun continueWatching(): AppResult<List<CatalogItem>> = runCatching {
        val res = api.continueWatching()
        if (!res.isSuccessful) return AppResult.Error("Failed to load continue watching", res.code())
        AppResult.Success(unwrapArray(res.body()).map { parseCatalogItem(it) }.filter { it.id > 0 })
    }.getOrElse { AppResult.Error(it.message ?: "Continue watching error", cause = it) }
}
