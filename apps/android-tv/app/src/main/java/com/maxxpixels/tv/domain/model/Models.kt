package com.maxxpixels.tv.domain.model

data class User(
    val id: Long = 0,
    val fullName: String = "",
    val email: String? = null,
    val phoneNumber: String? = null,
    val image: String? = null,
    val isSubscribed: Boolean = false,
    val packageName: String? = null,
    val expiryDate: String? = null,
)

data class AuthSession(
    val accessToken: String,
    val refreshToken: String? = null,
    val user: User
)

data class TvLoginCode(
    val code: String,
    val expiresInSeconds: Int? = null,
    val verificationUrl: String? = null
)

data class Banner(
    val id: String,
    val title: String,
    val description: String? = null,
    val imageUrl: String? = null,
    val contentId: String? = null,
    val pageSlug: String? = null,
)

data class CatalogItem(
    val id: Long,
    val slug: String? = null,
    val name: String,
    val description: String? = null,
    val thumbnail: String? = null,
    val landscape: String? = null,
    val backdrop: String? = null,
    val typeId: Int = 0,
    val videoType: Int = 0,
    val contentType: String? = null,
    val isSeries: Boolean = false,
    val isPremium: Boolean = false,
    val isRent: Boolean = false,
    val isRented: Boolean = false,
    val rentPrice: Double? = null,
    val rentCurrency: String? = "INR",
    val durationSeconds: Int? = null,
    val releaseYear: String? = null,
    val maturityRating: String? = null,
    val languageName: String? = null,
    val genres: List<String> = emptyList(),
    val cast: List<CastMember> = emptyList(),
    val seasons: List<Season> = emptyList(),
    val stopTime: Int? = null,
    val resumeEpisodeId: Long? = null,
    val percentage: Int? = null,
    val trailerUrl: String? = null,
)

data class CastMember(val id: Long? = null, val name: String = "", val image: String? = null, val type: String? = null)
data class Season(val id: Long, val title: String, val seasonNumber: Int, val episodes: List<Episode> = emptyList())
data class Episode(
    val id: Long,
    val title: String,
    val episodeNumber: Int,
    val thumbnailUrl: String? = null,
    val description: String? = null,
    val durationSeconds: Int? = null,
    val rentPrice: Double? = null,
    val isRent: Boolean = false,
)

data class HomeSection(
    val id: Long,
    val title: String,
    val sectionType: String = "",
    val landscape: Boolean = false,
    val items: List<CatalogItem> = emptyList()
)

data class HomeCatalog(
    val banners: List<Banner> = emptyList(),
    val sections: List<HomeSection> = emptyList(),
    val continueWatching: List<CatalogItem> = emptyList(),
    val heroItems: List<CatalogItem> = emptyList(),
)

data class PlaybackData(
    val manifestUrl: String? = null,
    val streamUrl: String? = null,
    val licenseUrl: String? = null,
    val drmType: String? = null,
    val title: String? = null,
    val thumbnailUrl: String? = null,
    val durationSeconds: Int? = null,
    val resumePositionSeconds: Int? = null,
    val episodeId: Long? = null,
    val contentId: Long? = null,
    val sessionId: String? = null,
    val raw: Map<String, Any?> = emptyMap(),
    val adBreaks: List<com.maxxpixels.shared.ads.AdBreak> = emptyList(),
)

data class SubscriptionPlan(
    val id: Long,
    val name: String,
    val price: Double,
    val currency: String = "INR",
    val durationDays: Int? = null,
    val description: String? = null,
    val features: List<String> = emptyList(),
)

data class SubscriptionStatus(
    val isSubscribed: Boolean = false,
    val planName: String? = null,
    val expiryDate: String? = null,
    val planId: Long? = null,
)
