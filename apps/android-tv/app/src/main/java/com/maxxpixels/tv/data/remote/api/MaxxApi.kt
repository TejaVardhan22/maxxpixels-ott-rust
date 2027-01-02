package com.maxxpixels.tv.data.remote.api

import com.maxxpixels.tv.data.remote.dto.*
import kotlinx.serialization.json.JsonElement
import retrofit2.Response
import retrofit2.http.*

interface MaxxApi {
    // Auth
    @POST("auth/send-otp")
    suspend fun sendOtp(@Body body: SendOtpRequest): Response<JsonElement>

    @POST("auth/verify-otp")
    suspend fun verifyOtp(@Body body: VerifyOtpRequest): Response<JsonElement>

    @POST("auth/login")
    suspend fun login(@Body body: LoginRequest): Response<JsonElement>

    @POST("auth/refresh")
    suspend fun refresh(@Body body: RefreshRequest): Response<JsonElement>

    @POST("auth/logout")
    suspend fun logout(@Body body: RefreshRequest): Response<JsonElement>

    @GET("auth/profile")
    suspend fun profile(): Response<JsonElement>

    @GET("profiles")
    suspend fun profiles(): Response<JsonElement>

    // TV QR login
    @POST("auth/tv/code")
    suspend fun tvCode(@Body body: TvCodeRequest): Response<JsonElement>

    @GET("auth/tv/poll/{code}")
    suspend fun tvPoll(@Path("code") code: String, @Header("X-TV-Poll-Secret") secret: String): Response<JsonElement>

    // Catalog / home
    @GET("cms/banners")
    suspend fun banners(@Query("platform") platform: String = "ALL", @Query("language") language: String? = null): Response<JsonElement>

    @GET("cms/sections")
    suspend fun sections(@Query("language") language: String? = null, @Query("compact") compact: String = "1"): Response<JsonElement>

    @GET("content-types")
    suspend fun contentTypes(): Response<JsonElement>

    @GET("categories")
    suspend fun categories(@Query("language") language: String? = null): Response<JsonElement>

    @GET("catalog/{id}")
    suspend fun catalogDetail(@Path("id") id: String): Response<JsonElement>

    @GET("catalog/seasons/{seasonId}/episodes")
    suspend fun seasonEpisodes(@Path("seasonId") seasonId: Long): Response<JsonElement>

    @GET("search")
    suspend fun search(@Query("q") query: String): Response<JsonElement>

    @GET("content/trending")
    suspend fun trending(@Query("size") size: Int = 20): Response<JsonElement>

    @GET("contents")
    suspend fun contents(@Query("size") size: Int = 20, @Query("order_by") orderBy: String? = null): Response<JsonElement>

    // Watchlist / history
    @GET("watchlist")
    suspend fun watchlist(): Response<JsonElement>

    @POST("watchlist")
    suspend fun addWatchlist(@Body body: WatchlistRequest): Response<JsonElement>

    @HTTP(method = "DELETE", path = "watchlist", hasBody = false)
    suspend fun removeWatchlist(@Query("contentId") contentId: Long): Response<JsonElement>

    @GET("watch/continue-watching")
    suspend fun continueWatching(): Response<JsonElement>

    @POST("playback/progress")
    suspend fun updateProgress(@Body body: ProgressRequest): Response<JsonElement>

    // Playback
    @POST("video/play")
    suspend fun videoPlay(@Body body: PlayRequest): Response<JsonElement>

    @POST("ads/events")
    suspend fun reportAdEvent(@Body body: kotlinx.serialization.json.JsonObject): Response<JsonElement>

    @POST("playback/heartbeat")
    suspend fun heartbeat(@Body body: ProgressRequest): Response<JsonElement>

    @POST("playback/stop")
    suspend fun playbackStop(@Body body: ProgressRequest): Response<JsonElement>

    // Subscription
    @GET("plans")
    suspend fun plans(): Response<JsonElement>

    @GET("payments/my-subscription")
    suspend fun mySubscription(): Response<JsonElement>

    @GET("devices")
    suspend fun devices(): Response<JsonElement>

    @POST("devices/register")
    suspend fun registerDevice(@Body body: DeviceRegisterRequest): Response<JsonElement>
}
