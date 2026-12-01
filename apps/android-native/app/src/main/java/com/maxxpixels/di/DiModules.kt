package com.maxxpixels.di

import android.content.Context
import com.maxxpixels.data.local.SessionManager
import com.maxxpixels.data.network.ApiClientFactory
import com.maxxpixels.data.network.MaxxApiService
import com.maxxpixels.data.network.NetworkMonitor
import com.maxxpixels.data.offline.OfflineWorkEnqueuer
import com.maxxpixels.data.repository.MaxxRepository
import dagger.Module
import dagger.Provides
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import dagger.hilt.InstallIn
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
object NetworkModule {

    @Provides
    @Singleton
    fun provideApiService(sessionManager: SessionManager): MaxxApiService {
        return ApiClientFactory.create(sessionManager)
    }

    @Provides
    @Singleton
    fun provideNetworkMonitor(@ApplicationContext context: Context): NetworkMonitor {
        return NetworkMonitor(context)
    }

    @Provides
    @Singleton
    fun provideRepository(
        api: MaxxApiService,
        sessionManager: SessionManager
    ): MaxxRepository {
        return MaxxRepository(api, sessionManager)
    }

    @Provides
    @Singleton
    fun provideDispatcher(): CoroutineDispatcher = Dispatchers.Default
}

@Module
@InstallIn(SingletonComponent::class)
object RepositoryModule {

    @Provides
    @Singleton
    fun provideSessionManager(@ApplicationContext context: Context): SessionManager {
        return SessionManager(context)
    }

    @Provides
    @Singleton
    fun provideOfflineWorkEnqueuer(@ApplicationContext context: Context): OfflineWorkEnqueuer {
        return OfflineWorkEnqueuer(context)
    }
}
