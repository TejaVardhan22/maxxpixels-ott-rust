package com.maxxpixels.tv.core.network

import com.maxxpixels.tv.core.datastore.SessionStore
import com.maxxpixels.tv.data.remote.api.MaxxApi
import com.maxxpixels.tv.data.remote.dto.RefreshRequest
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.Authenticator
import okhttp3.Request
import okhttp3.Response
import okhttp3.Route
import javax.inject.Inject
import javax.inject.Provider

class TokenAuthenticator @Inject constructor(
    private val sessionStore: SessionStore,
    private val apiProvider: Provider<MaxxApi>,
) : Authenticator {
    override fun authenticate(route: Route?, response: Response): Request? {
        if (responseCount(response) >= 2) return null
        val path = response.request.url.encodedPath
        if (path.contains("/auth/") && !path.endsWith("/auth/profile")) return null
        val current = runBlocking { sessionStore.getAccessToken() }
        val requestAuth = response.request.header("Authorization")?.removePrefix("Bearer ")
        // If token changed since request, retry with new token.
        if (!current.isNullOrBlank() && current != requestAuth) {
            return response.request.newBuilder().header("Authorization", "Bearer $current").build()
        }
        val refresh = runBlocking { sessionStore.getRefreshToken() } ?: return null
        val refreshed = runBlocking {
            runCatching {
                val res = apiProvider.get().refresh(RefreshRequest(refreshToken = refresh, refresh_token = refresh))
                val body = res.body()
                val obj = body as? JsonObject
                val data = (obj?.get("data") as? JsonObject) ?: (obj?.get("result") as? JsonObject) ?: obj
                val access = data?.get("accessToken")?.jsonPrimitive?.contentOrNull
                    ?: data?.get("access_token")?.jsonPrimitive?.contentOrNull
                    ?: data?.get("token")?.jsonPrimitive?.contentOrNull
                val newRefresh = data?.get("refreshToken")?.jsonPrimitive?.contentOrNull
                    ?: data?.get("refresh_token")?.jsonPrimitive?.contentOrNull
                    ?: refresh
                if (res.isSuccessful && !access.isNullOrBlank()) {
                    sessionStore.updateTokens(access, newRefresh)
                    access
                } else {
                    if (res.code() == 401) sessionStore.clear()
                    null
                }
            }.getOrNull()
        } ?: return null
        return response.request.newBuilder().header("Authorization", "Bearer $refreshed").build()
    }

    private fun responseCount(response: Response): Int {
        var count = 1
        var prior = response.priorResponse
        while (prior != null) { count++; prior = prior.priorResponse }
        return count
    }
}
