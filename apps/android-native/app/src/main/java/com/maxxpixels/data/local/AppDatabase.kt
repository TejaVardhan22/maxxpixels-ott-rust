package com.maxxpixels.data.local

import androidx.room.Database
import androidx.room.Room
import androidx.room.RoomDatabase
import com.maxxpixels.data.local.daos.ContentDao
import com.maxxpixels.data.local.daos.ContinueWatchingDao
import com.maxxpixels.data.local.daos.DownloadDao
import com.maxxpixels.data.local.daos.WatchlistDao

@Database(
    entities = [
        CachedContentEntity::class,
        WatchlistEntity::class,
        ContinueWatchingEntity::class,
        DownloadEntity::class
    ],
    version = 1
)
abstract class AppDatabase : RoomDatabase() {
    abstract fun contentDao(): ContentDao
    abstract fun watchlistDao(): WatchlistDao
    abstract fun continueWatchingDao(): ContinueWatchingDao
    abstract fun downloadDao(): DownloadDao

    companion object {
        @Volatile private var INSTANCE: AppDatabase? = null

        fun getInstance(context: android.content.Context): AppDatabase {
            return INSTANCE ?: synchronized(this) {
                Room.databaseBuilder(context.applicationContext, AppDatabase::class.java, "maxxpixels_offline.db")
                    .fallbackToDestructiveMigration()
                    .build()
                    .also { INSTANCE = it }
            }
        }
    }
}
