package com.maxxpixels.data.offline

import android.content.Context
import androidx.work.Data
import androidx.work.ListenableWorker
import androidx.work.Worker
import androidx.work.WorkerParameters
import com.maxxpixels.data.repository.ApiResult
import com.maxxpixels.data.repository.MaxxRepository
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.runBlocking
import javax.inject.Inject

/**
 * Offline write queue worker: syncs playback/stop, watch/history, and watchlist mutations
 * that were queued while disconnected, so progress and stream-slot releases sync automatically
 * once connectivity returns.
 */
class PlaybackStopWorker @Inject constructor(
    @ApplicationContext context: Context,
    workerParams: WorkerParameters,
    private val repository: MaxxRepository
) : Worker(context, workerParams) {

    override fun doWork(): Result {
        val sessionToken = inputData.getString("sessionToken") ?: return Result.failure()
        val contentId = inputData.getLong("contentId", 0L)
        val posSec = inputData.getInt("positionSeconds", 0)
        val durSec = inputData.getInt("durationSeconds", 0)

        return runBlocking {
            when (val res = try { repository.syncPlaybackStop(sessionToken, contentId, inputData.getLong("episodeId", 0L).takeIf { it > 0 }, posSec, durSec); ApiResult.Success(true) } catch (e: Exception) {
                ApiResult.Error(e.message ?: "stop failed")
            }) {
                is ApiResult.Success -> Result.success()
                is ApiResult.Error -> Result.failure()
            }
        }
    }

    companion object {
        const val TAG = "PlaybackStopWorker"
        fun workData(sessionToken: String, contentId: Long, posSec: Int, durSec: Int, episodeId: Long? = null): Data {
            return Data.Builder()
                .putString("sessionToken", sessionToken)
                .putLong("contentId", contentId)
                .putLong("episodeId", episodeId ?: 0L)
                .putInt("positionSeconds", posSec)
                .putInt("durationSeconds", durSec)
                .build()
        }
    }
}

/**
 * Worker to sync watch/history progress to the backend.
 */
class WatchHistoryWorker @Inject constructor(
    @ApplicationContext context: Context,
    workerParams: WorkerParameters,
    private val repository: MaxxRepository
) : Worker(context, workerParams) {

    override fun doWork(): Result {
        val sessionToken = inputData.getString("sessionToken") ?: return Result.failure()
        val contentId = inputData.getLong("contentId", 0L)
        val posSec = inputData.getInt("positionSeconds", 0)
        val durSec = inputData.getInt("durationSeconds", 0)

        return runBlocking {
            when (val res = try { repository.sendHeartbeat(sessionToken, contentId, inputData.getLong("episodeId", 0L).takeIf { it > 0 }, posSec, durSec); ApiResult.Success(true) } catch (e: Exception) {
                ApiResult.Error(e.message ?: "heartbeat failed")
            }) {
                is ApiResult.Success -> Result.success()
                is ApiResult.Error -> Result.failure()
            }
        }
    }

    companion object {
        const val TAG = "WatchHistoryWorker"
        fun workData(sessionToken: String, contentId: Long, posSec: Int, durSec: Int, episodeId: Long? = null): Data {
            return Data.Builder()
                .putString("sessionToken", sessionToken)
                .putLong("contentId", contentId)
                .putLong("episodeId", episodeId ?: 0L)
                .putInt("positionSeconds", posSec)
                .putInt("durationSeconds", durSec)
                .build()
        }
    }
}

/**
 * Worker to sync watchlist mutations while offline.
 */
class WatchlistWorker @Inject constructor(
    @ApplicationContext context: Context,
    workerParams: WorkerParameters,
    private val repository: MaxxRepository
) : Worker(context, workerParams) {

    override fun doWork(): Result {
        val contentId = inputData.getLong("contentId", 0L)
        val title = inputData.getString("title") ?: ""
        val add = inputData.getBoolean("add", false)

        return runBlocking {
            val ok = repository.toggleWatchlist(contentId, title, add)
            if (ok) Result.success() else Result.failure()
        }
    }

    companion object {
        const val TAG = "WatchlistWorker"
        fun workData(contentId: Long, title: String, add: Boolean): Data {
            return Data.Builder()
                .putLong("contentId", contentId)
                .putString("title", title)
                .putBoolean("add", add)
                .build()
        }
    }
}
