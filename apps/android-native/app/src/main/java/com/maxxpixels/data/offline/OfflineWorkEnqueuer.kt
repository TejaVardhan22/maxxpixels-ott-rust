package com.maxxpixels.data.offline

import android.content.Context
import androidx.work.ExistingWorkPolicy
import androidx.work.OneTimeWorkRequest
import androidx.work.WorkManager
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton

/**
 * Enqueues offline write requests so progress / stream-slot releases sync once online.
 * Hilt-injected so ViewModels / Repositories can enqueue work without holding Context directly.
 */
@Singleton
class OfflineWorkEnqueuer @Inject constructor(
    @ApplicationContext context: Context
) {
    private val workManager: WorkManager = WorkManager.getInstance(context)

    fun enqueuePlaybackStop(sessionToken: String, contentId: Long, posSec: Int, durSec: Int) {
        val request = OneTimeWorkRequest.Builder(PlaybackStopWorker::class.java)
            .setInputData(PlaybackStopWorker.workData(sessionToken, contentId, posSec, durSec))
            .build()
        workManager.enqueueUniqueWork("playback-stop-$contentId", ExistingWorkPolicy.REPLACE, request)
    }

    fun enqueueWatchHistory(sessionToken: String, contentId: Long, posSec: Int, durSec: Int) {
        val request = OneTimeWorkRequest.Builder(WatchHistoryWorker::class.java)
            .setInputData(WatchHistoryWorker.workData(sessionToken, contentId, posSec, durSec))
            .build()
        workManager.enqueueUniqueWork("watch-history-$contentId", ExistingWorkPolicy.REPLACE, request)
    }

    fun enqueueWatchlistToggle(contentId: Long, title: String, add: Boolean) {
        val request = OneTimeWorkRequest.Builder(WatchlistWorker::class.java)
            .setInputData(WatchlistWorker.workData(contentId, title, add))
            .build()
        workManager.enqueueUniqueWork("watchlist-$contentId", ExistingWorkPolicy.REPLACE, request)
    }
}
