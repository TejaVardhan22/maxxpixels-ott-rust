package com.maxxpixels.tv.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

@Serializable
data class ApiEnvelope<T>(
    val success: Boolean? = null,
    val status: Int? = null,
    val message: String? = null,
    val data: T? = null,
    val result: T? = null,
    val error: String? = null,
)

@Serializable
data class LoginRequest(
    val phone: String? = null,
    val mobile_number: String? = null,
    val email: String? = null,
    val password: String? = null,
    val otp: String? = null,
    val device_id: String? = null,
    val device_type: String? = "ANDROID_TV",
)

@Serializable
data class SendOtpRequest(
    val phone: String? = null,
    val mobile_number: String? = null,
    val country_code: String? = "+91",
    val purpose: String? = "LOGIN",
)

@Serializable
data class VerifyOtpRequest(
    val phone: String? = null,
    val mobile_number: String? = null,
    val otp: String? = null,
    val country_code: String? = "+91",
    val device_id: String? = null,
    val device_type: String? = null,
    val platform: String? = null,
    val device_name: String? = null,
)

@Serializable
data class RefreshRequest(val refreshToken: String? = null, val refresh_token: String? = null)

@Serializable
data class AuthResponseDto(
    val accessToken: String? = null,
    val access_token: String? = null,
    val token: String? = null,
    val auth_token: String? = null,
    val refreshToken: String? = null,
    val refresh_token: String? = null,
    val user: UserDto? = null,
    val data: AuthResponseDto? = null,
    val result: AuthResponseDto? = null,
    // sometimes user fields are top-level
    val id: Long? = null,
    val full_name: String? = null,
    val fullName: String? = null,
    val name: String? = null,
    val email: String? = null,
    val mobile_number: String? = null,
    val phoneNumber: String? = null,
    val phone_number: String? = null,
)

@Serializable
data class UserDto(
    val id: Long? = null,
    val full_name: String? = null,
    val fullName: String? = null,
    val name: String? = null,
    val email: String? = null,
    val mobile_number: String? = null,
    val phoneNumber: String? = null,
    val phone_number: String? = null,
    val image: String? = null,
    val avatarUrl: String? = null,
    val avatar_url: String? = null,
    val isBuy: Int? = null,
    val is_buy: Int? = null,
    val isSubscribed: Boolean? = null,
    val is_subscribed: Boolean? = null,
    val packageName: String? = null,
    val package_name: String? = null,
    val expiryDate: String? = null,
    val expiry_date: String? = null,
    val expire_date: String? = null,
    val endDate: String? = null,
    val end_date: String? = null,
    val subscription: SubscriptionDto? = null,
)

@Serializable
data class SubscriptionDto(
    val status: String? = null,
    val planName: String? = null,
    val plan_name: String? = null,
    val endDate: String? = null,
    val end_date: String? = null,
    val planId: Long? = null,
    val plan_id: Long? = null,
    val plan: PlanDto? = null,
)

@Serializable
data class PlanDto(
    val id: Long? = null,
    val name: String? = null,
    val price: Double? = null,
    val amount: Double? = null,
    val currency: String? = null,
    val durationDays: Int? = null,
    val duration_days: Int? = null,
    val description: String? = null,
    val features: List<String>? = null,
)

@Serializable
data class TvCodeRequest(val deviceName: String, val platform: String, val pollSecret: String)

@Serializable
data class TvCodeResponse(
    val code: String? = null,
    val device_code: String? = null,
    val user_code: String? = null,
    val expires_in: Int? = null,
    val expiresIn: Int? = null,
    val verification_url: String? = null,
    val verificationUrl: String? = null,
    val data: TvCodeResponse? = null,
    val result: TvCodeResponse? = null,
)

@Serializable
data class TvPollResponse(
    val status: String? = null,
    val authorized: Boolean? = null,
    val accessToken: String? = null,
    val access_token: String? = null,
    val token: String? = null,
    val refreshToken: String? = null,
    val refresh_token: String? = null,
    val user: UserDto? = null,
    val data: TvPollResponse? = null,
    val result: TvPollResponse? = null,
    val message: String? = null,
)

@Serializable
data class BannerDto(
    val id: JsonElement? = null,
    val contentId: JsonElement? = null,
    val content_id: JsonElement? = null,
    val title: String? = null,
    val name: String? = null,
    val description: String? = null,
    val synopsis: String? = null,
    val imageUrl: String? = null,
    val image_url: String? = null,
    val bannerUrl: String? = null,
    val banner_url: String? = null,
    val mobileImageUrl: String? = null,
    val mobile_image_url: String? = null,
    val landscapeImageUrl: String? = null,
    val landscape_image_url: String? = null,
    val posterUrl: String? = null,
    val poster_url: String? = null,
    val thumbnail: String? = null,
    val contentSlug: String? = null,
    val content_slug: String? = null,
    val slug: String? = null,
    val pageSlug: String? = null,
    val page_slug: String? = null,
    val isActive: Boolean? = null,
    val is_active: Boolean? = null,
    val platform: String? = null,
)

@Serializable
data class SectionDto(
    val id: Long? = null,
    val title: String? = null,
    val name: String? = null,
    val slug: String? = null,
    val sectionType: String? = null,
    val section_type: String? = null,
    val layout: String? = null,
    val screenLayout: String? = null,
    val screen_layout: String? = null,
    val isActive: Boolean? = null,
    val active: Boolean? = null,
    val items: List<ContentDto>? = null,
    val data: List<ContentDto>? = null,
    val contents: List<ContentDto>? = null,
)

@Serializable
data class ContentDto(
    val id: JsonElement? = null,
    val contentId: JsonElement? = null,
    val content_id: JsonElement? = null,
    val videoId: JsonElement? = null,
    val video_id: JsonElement? = null,
    val slug: String? = null,
    val name: String? = null,
    val title: String? = null,
    val description: String? = null,
    val synopsis: String? = null,
    val thumbnail: String? = null,
    val posterUrl: String? = null,
    val poster_url: String? = null,
    val image: String? = null,
    val imageUrl: String? = null,
    val image_url: String? = null,
    val landscape: String? = null,
    val backdropUrl: String? = null,
    val backdrop_url: String? = null,
    val landscapeImageUrl: String? = null,
    val landscape_image_url: String? = null,
    val bannerUrl: String? = null,
    val banner_url: String? = null,
    val typeId: Int? = null,
    val type_id: Int? = null,
    val videoType: Int? = null,
    val video_type: Int? = null,
    val contentType: String? = null,
    val content_type: String? = null,
    val isPremium: JsonElement? = null,
    val is_premium: JsonElement? = null,
    val isRent: JsonElement? = null,
    val is_rent: JsonElement? = null,
    val isRented: JsonElement? = null,
    val is_rented: JsonElement? = null,
    val rentPrice: Double? = null,
    val rent_price: Double? = null,
    val rentCurrency: String? = null,
    val rent_currency: String? = null,
    val videoDuration: Int? = null,
    val durationSeconds: Int? = null,
    val duration_seconds: Int? = null,
    val releaseDate: String? = null,
    val release_date: String? = null,
    val maturityRating: String? = null,
    val maturity_rating: String? = null,
    val languageName: String? = null,
    val language_name: String? = null,
    val genre: String? = null,
    val genres: List<String>? = null,
    val cast: List<CastDto>? = null,
    val seasons: List<SeasonDto>? = null,
    val trailerUrl: String? = null,
    val trailer_url: String? = null,
    val stopTime: Int? = null,
    val stop_time: Int? = null,
    val percentage: Int? = null,
)

@Serializable
data class CastDto(val id: Long? = null, val name: String? = null, val image: String? = null, val imageUrl: String? = null, val image_url: String? = null, val type: String? = null)
@Serializable
data class SeasonDto(val id: Long? = null, val title: String? = null, val name: String? = null, val seasonNumber: Int? = null, val season_number: Int? = null, val episodes: List<EpisodeDto>? = null)
@Serializable
data class EpisodeDto(
    val id: Long? = null,
    val title: String? = null,
    val name: String? = null,
    val episodeNumber: Int? = null,
    val episode_number: Int? = null,
    val thumbnailUrl: String? = null,
    val thumbnail_url: String? = null,
    val stillImageUrl: String? = null,
    val still_image_url: String? = null,
    val description: String? = null,
    val synopsis: String? = null,
    val durationSeconds: Int? = null,
    val duration_seconds: Int? = null,
    val rentPrice: Double? = null,
    val rent_price: Double? = null,
    val isRent: JsonElement? = null,
    val is_rent: JsonElement? = null,
)

@Serializable
data class PlayRequest(
    val contentId: Long? = null,
    val content_id: Long? = null,
    val videoId: Long? = null,
    val video_id: Long? = null,
    val episodeId: Long? = null,
    val episode_id: Long? = null,
    val platform: String,
)

@Serializable
data class PlaybackDto(
    val streamUrl: String? = null,
    val stream_url: String? = null,
    val manifestUrl: String? = null,
    val manifest_url: String? = null,
    val masterPlaylistUrl: String? = null,
    val master_playlist_url: String? = null,
    val hlsUrl: String? = null,
    val hls_url: String? = null,
    val dashUrl: String? = null,
    val dash_url: String? = null,
    val licenseUrl: String? = null,
    val license_url: String? = null,
    val drmType: String? = null,
    val drm_type: String? = null,
    val title: String? = null,
    val thumbnailUrl: String? = null,
    val thumbnail_url: String? = null,
    val durationSeconds: Int? = null,
    val duration_seconds: Int? = null,
    val resumePositionSeconds: Int? = null,
    val resume_position_seconds: Int? = null,
    val positionSeconds: Int? = null,
    val position_seconds: Int? = null,
    val sessionId: String? = null,
    val session_id: String? = null,
    val data: PlaybackDto? = null,
    val result: PlaybackDto? = null,
)

@Serializable
data class ProgressRequest(
    val sessionToken: String? = null,
    val contentId: Long? = null,
    val content_id: Long? = null,
    val episodeId: Long? = null,
    val episode_id: Long? = null,
    val positionSeconds: Int? = null,
    val position_seconds: Int? = null,
    val durationSeconds: Int? = null,
    val duration_seconds: Int? = null,
    val completed: Boolean? = null,
)

@Serializable
data class WatchlistRequest(
    val contentId: Long? = null,
    val content_id: Long? = null,
    val videoId: Long? = null,
    val video_id: Long? = null,
)

@Serializable
data class DeviceRegisterRequest(
    val device_id: String,
    val device_type: String,
    val platform: String,
    val device_name: String?,
    val app_version: String? = null,
)

@Serializable
data class GenericResponse(val success: Boolean? = null, val message: String? = null, val status: String? = null, val data: JsonElement? = null)
