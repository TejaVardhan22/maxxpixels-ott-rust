package com.maxxpixels.data.local

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.ForeignKey
import androidx.room.Index
import androidx.room.PrimaryKey

@Entity(
    tableName = "cached_content",
    indices = [Index("language"), Index("content_type")]
)
data class CachedContentEntity(
    @PrimaryKey val id: Long,
    @ColumnInfo(name = "title") val title: String,
    @ColumnInfo(name = "slug") val slug: String = "",
    @ColumnInfo(name = "poster_url") val posterUrl: String = "",
    @ColumnInfo(name = "landscape_url") val landscapeUrl: String = "",
    @ColumnInfo(name = "content_type") val contentType: String = "MOVIE",
    @ColumnInfo(name = "language") val language: String = "Kannada",
    @ColumnInfo(name = "release_year") val releaseYear: String = "",
    @ColumnInfo(name = "duration_label") val durationLabel: String = "",
    @ColumnInfo(name = "duration_seconds") val durationSeconds: Int = 0,
    @ColumnInfo(name = "maturity_rating") val maturityRating: String = "U/A 13+",
    @ColumnInfo(name = "is_premium") val isPremium: Boolean = false,
    @ColumnInfo(name = "is_rent") val isRent: Boolean = false,
    @ColumnInfo(name = "rent_price") val rentPrice: Double = 0.0,
    @ColumnInfo(name = "resume_seconds") val resumeSeconds: Int = 0,
    @ColumnInfo(name = "progress_percent") val progressPercent: Float = 0f,
    @ColumnInfo(name = "trailer_url") val trailerUrl: String = "",
    @ColumnInfo(name = "cached_at") val cachedAt: Long = System.currentTimeMillis()
)

@Entity(
    tableName = "watchlist",
    indices = [Index("added_at")]
)
data class WatchlistEntity(
    @PrimaryKey val contentId: Long,
    @ColumnInfo(name = "title") val title: String,
    @ColumnInfo(name = "poster_url") val posterUrl: String = "",
    @ColumnInfo(name = "added_at") val addedAt: Long = System.currentTimeMillis()
)

@Entity(
    tableName = "continue_watching",
    indices = [Index("updated_at")]
)
data class ContinueWatchingEntity(
    @PrimaryKey val contentId: Long,
    @ColumnInfo(name = "title") val title: String,
    @ColumnInfo(name = "poster_url") val posterUrl: String = "",
    @ColumnInfo(name = "landscape_url") val landscapeUrl: String = "",
    @ColumnInfo(name = "position_seconds") val positionSeconds: Int = 0,
    @ColumnInfo(name = "duration_seconds") val durationSeconds: Int = 0,
    @ColumnInfo(name = "updated_at") val updatedAt: Long = System.currentTimeMillis()
)

@Entity(tableName = "downloads")
data class DownloadEntity(
    @PrimaryKey val contentId: Long,
    @ColumnInfo(name = "title") val title: String,
    @ColumnInfo(name = "poster_url") val posterUrl: String = "",
    @ColumnInfo(name = "stream_url") val streamUrl: String = "",
    @ColumnInfo(name = "status") val status: String = "QUEUED",
    @ColumnInfo(name = "progress_percent") val progressPercent: Float = 0f,
    @ColumnInfo(name = "file_path") val filePath: String = "",
    @ColumnInfo(name = "updated_at") val updatedAt: Long = System.currentTimeMillis()
)
