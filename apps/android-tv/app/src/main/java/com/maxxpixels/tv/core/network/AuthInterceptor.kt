package com.maxxpixels.tv.core.network

import com.maxxpixels.tv.core.datastore.SessionStore
import kotlinx.coroutines.runBlocking
import okhttp3.Interceptor
import okhttp3.Response
import javax.inject.Inject

class AuthInterceptor @Inject constructor(private val sessionStore: SessionStore) : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val original = chain.request()
        val path = original.url.encodedPath
        if (path.contains("/auth/refresh") || path.contains("/auth/login") || path.contains("/auth/send-otp") || path.contains("/auth/verify-otp")) {
            return chain.proceed(original)
        }
        val token = runBlocking { sessionStore.getAccessToken() }
        val req = if (!token.isNullOrBlank()) {
            original.newBuilder().header("Authorization", "Bearer $token").build()
        } else original
        return chain.proceed(req)
    }
}
