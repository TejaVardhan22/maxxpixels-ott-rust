package com.maxxpixels.tv.data.repository

import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.core.datastore.SessionStore
import com.maxxpixels.tv.data.remote.*
import com.maxxpixels.tv.data.remote.api.MaxxApi
import com.maxxpixels.tv.data.remote.dto.*
import com.maxxpixels.tv.domain.model.AuthSession
import com.maxxpixels.tv.domain.model.TvLoginCode
import com.maxxpixels.tv.domain.model.User
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonPrimitive
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class AuthRepository @Inject constructor(
    private val api: MaxxApi,
    private val sessionStore: SessionStore,
) {
    suspend fun sendOtp(phone: String): AppResult<String> = runCatching {
        val res = api.sendOtp(SendOtpRequest(phone = phone, mobile_number = phone))
        val body = res.body().asObj()
        if (!res.isSuccessful) return AppResult.Error(body?.pick("message", "error")?.str() ?: "Failed to send OTP", res.code())
        AppResult.Success(body?.pick("message")?.str() ?: "OTP sent")
    }.getOrElse { AppResult.Error(it.message ?: "Network error", cause = it) }

    suspend fun verifyOtp(phone: String, otp: String, deviceId: String): AppResult<AuthSession> = runCatching {
        val res = api.verifyOtp(VerifyOtpRequest(phone = phone, mobile_number = phone, otp = otp, device_id = deviceId))
        if (!res.isSuccessful) {
            val msg = res.body().asObj()?.pick("message", "error")?.str() ?: "Invalid OTP"
            return AppResult.Error(msg, res.code())
        }
        val session = parseAuthSession(res.body())
        sessionStore.save(session)
        runCatching { api.registerDevice(DeviceRegisterRequest(device_id = deviceId, app_version = com.maxxpixels.tv.BuildConfig.VERSION_NAME)) }
        AppResult.Success(session)
    }.getOrElse { AppResult.Error(it.message ?: "OTP verification failed", cause = it) }

    suspend fun loginWithEmail(email: String, password: String): AppResult<AuthSession> = runCatching {
        val res = api.login(LoginRequest(email = email, password = password))
        if (!res.isSuccessful) {
            val msg = res.body().asObj()?.pick("message", "error")?.str() ?: "Login failed"
            return AppResult.Error(msg, res.code())
        }
        val session = parseAuthSession(res.body())
        sessionStore.save(session)
        AppResult.Success(session)
    }.getOrElse { AppResult.Error(it.message ?: "Login failed", cause = it) }

    suspend fun getProfile(): AppResult<User> = runCatching {
        val res = api.profile()
        if (!res.isSuccessful) return AppResult.Error("Failed to load profile", res.code())
        val obj = unwrapObject(res.body()) ?: res.body().asObj()
        val user = parseUser(obj)
        AppResult.Success(user)
    }.getOrElse { AppResult.Error(it.message ?: "Profile error", cause = it) }

    suspend fun requestTvCode(): AppResult<TvLoginCode> = runCatching {
        val res = api.tvCode()
        val obj = unwrapObject(res.body()) ?: res.body().asObj()
        if (!res.isSuccessful) return AppResult.Error(obj?.pick("message", "error")?.str() ?: "Could not create TV code", res.code())
        val code = obj?.pick("code", "device_code", "user_code")?.str() ?: return AppResult.Error("TV code missing")
        AppResult.Success(TvLoginCode(code = code, expiresInSeconds = obj.pick("expires_in", "expiresIn")?.int(), verificationUrl = obj.pick("verification_url", "verificationUrl")?.str()))
    }.getOrElse { AppResult.Error(it.message ?: "TV login unavailable", cause = it) }

    suspend fun pollTvCode(code: String): AppResult<AuthSession?> = runCatching {
        val res = api.tvPoll(code)
        val root = res.body()
        val obj = unwrapObject(root) ?: root.asObj()
        if (res.code() == 202 || res.code() == 404) return AppResult.Success(null) // pending
        if (!res.isSuccessful) {
            val msg = obj?.pick("message", "error")?.str()
            if (res.code() == 400 && msg?.contains("pending", true) == true) return AppResult.Success(null)
            return AppResult.Error(msg ?: "TV login failed", res.code())
        }
        val status = obj?.pick("status", "state")?.str()?.uppercase()
        val hasToken = (obj?.pick("accessToken", "access_token", "token")?.str() != null)
            || (root.asObj()?.pick("accessToken", "access_token", "token")?.str() != null)
        if ((status == "PENDING" || status == "EXPIRED") && !hasToken) return AppResult.Success(null)

        // Activated/authorized responses may place tokens at root/data/result.
        val session = runCatching { parseAuthSession(root) }.getOrNull()
            ?: runCatching { parseAuthSession(obj) }.getOrNull()
        if (session != null) {
            sessionStore.save(session)
            return AppResult.Success(session)
        }

        // Last resort: build session directly when token is present.
        val rootObj = root.asObj()
        val token = obj?.pick("accessToken", "access_token", "token")?.str()
            ?: rootObj?.pick("accessToken", "access_token", "token")?.str()
        if (!token.isNullOrBlank()) {
            val refresh = obj?.pick("refreshToken", "refresh_token")?.str() ?: rootObj?.pick("refreshToken", "refresh_token")?.str()
            val userObj = obj?.get("user").asObj() ?: rootObj?.get("user").asObj()
            val session2 = com.maxxpixels.tv.domain.model.AuthSession(
                accessToken = token,
                refreshToken = refresh,
                user = parseUser(userObj)
            )
            sessionStore.save(session2)
            return AppResult.Success(session2)
        }
        AppResult.Success(null)
    }.getOrElse { AppResult.Error(it.message ?: "TV login poll failed", cause = it) }

    suspend fun logout() {
        runCatching { api.logout() }
        sessionStore.clear()
    }
}
