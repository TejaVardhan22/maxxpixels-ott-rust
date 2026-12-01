package com.maxxpixels.data.local.daos

import androidx.room.Dao
import androidx.room.Delete
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.Update
import kotlinx.coroutines.flow.Flow
import com.maxxpixels.data.local.CachedContentEntity
import com.maxxpixels.data.local.ContinueWatchingEntity
import com.maxxpixels.data.local.DownloadEntity
import com.maxxpixels.data.local.WatchlistEntity

@Dao
interface ContentDao {
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun upsertContent(items: List<CachedContentEntity>)

    @Query("DELETE FROM cached_content")
    suspend fun clearAllContent()

    @Query("SELECT * FROM cached_content ORDER BY cached_at DESC")
    fun getAllCachedContent(): Flow<List<CachedContentEntity>>

    @Query("SELECT * FROM cached_content WHERE id = :id")
    suspend fun getContentById(id: Long): CachedContentEntity?

    @Query("SELECT * FROM cached_content WHERE language = :lang ORDER BY cached_at DESC")
    fun getCachedByLanguage(lang: String): Flow<List<CachedContentEntity>>
}

@Dao
interface WatchlistDao {
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun upsertWatchlist(items: List<WatchlistEntity>)

    @Delete
    suspend fun removeFromWatchlist(item: WatchlistEntity)

    @Query("DELETE FROM watchlist")
    suspend fun clearWatchlist()

    @Query("SELECT * FROM watchlist ORDER BY added_at DESC")
    fun getWatchlist(): Flow<List<WatchlistEntity>>

    @Query("SELECT * FROM watchlist WHERE contentId = :contentId")
    suspend fun getWatchlistItem(contentId: Long): WatchlistEntity?
}

@Dao
interface ContinueWatchingDao {
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun upsertContinueWatching(items: List<ContinueWatchingEntity>)

    @Query("SELECT * FROM continue_watching ORDER BY updated_at DESC")
    fun getContinueWatching(): Flow<List<ContinueWatchingEntity>>

    @Query("SELECT * FROM continue_watching WHERE contentId = :contentId")
    suspend fun getContinueWatchingItem(contentId: Long): ContinueWatchingEntity?
}

@Dao
interface DownloadDao {
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun upsertDownload(items: List<DownloadEntity>)

    @Update
    suspend fun updateDownload(item: DownloadEntity)

    @Delete
    suspend fun deleteDownload(item: DownloadEntity)

    @Query("SELECT * FROM downloads ORDER BY updated_at DESC")
    fun getDownloads(): Flow<List<DownloadEntity>>

    @Query("SELECT * FROM downloads WHERE contentId = :contentId")
    suspend fun getDownload(contentId: Long): DownloadEntity?
}
