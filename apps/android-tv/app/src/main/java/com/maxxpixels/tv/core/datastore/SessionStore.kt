package com.maxxpixels.tv.core.datastore

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.longPreferencesKey
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import com.maxxpixels.tv.domain.model.AuthSession
import com.maxxpixels.tv.domain.model.User
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import javax.inject.Inject
import javax.inject.Singleton

private val Context.sessionDataStore by preferencesDataStore("session")

@Singleton
class SessionStore @Inject constructor(@ApplicationContext private val context: Context) {
    private val accessKey = stringPreferencesKey("access_token")
    private val refreshKey = stringPreferencesKey("refresh_token")
    private val userIdKey = longPreferencesKey("user_id")
    private val nameKey = stringPreferencesKey("user_name")
    private val phoneKey = stringPreferencesKey("user_phone")
    private val emailKey = stringPreferencesKey("user_email")
    private val imageKey = stringPreferencesKey("user_image")

    val sessionFlow: Flow<AuthSession?> = context.sessionDataStore.data.map { p ->
        val token = p[accessKey] ?: return@map null
        val id = p[userIdKey] ?: 0L
        AuthSession(
            accessToken = token,
            refreshToken = p[refreshKey],
            user = User(
                id = id,
                fullName = p[nameKey].orEmpty(),
                phoneNumber = p[phoneKey],
                email = p[emailKey],
                image = p[imageKey],
            )
        )
    }

    suspend fun getAccessToken(): String? = context.sessionDataStore.data.first()[accessKey]
    suspend fun getRefreshToken(): String? = context.sessionDataStore.data.first()[refreshKey]

    suspend fun save(session: AuthSession) {
        context.sessionDataStore.edit { p ->
            p[accessKey] = session.accessToken
            session.refreshToken?.let { p[refreshKey] = it } ?: p.remove(refreshKey)
            p[userIdKey] = session.user.id
            p[nameKey] = session.user.fullName
            session.user.phoneNumber?.let { p[phoneKey] = it } ?: p.remove(phoneKey)
            session.user.email?.let { p[emailKey] = it } ?: p.remove(emailKey)
            session.user.image?.let { p[imageKey] = it } ?: p.remove(imageKey)
        }
    }

    suspend fun updateTokens(accessToken: String, refreshToken: String?) {
        context.sessionDataStore.edit { p ->
            p[accessKey] = accessToken
            refreshToken?.let { p[refreshKey] = it }
        }
    }

    suspend fun clear() {
        context.sessionDataStore.edit { it.clear() }
    }
}
