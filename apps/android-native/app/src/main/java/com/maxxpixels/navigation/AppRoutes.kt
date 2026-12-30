package com.maxxpixels.navigation

import androidx.navigation.NavType
import androidx.navigation.navArgument
import kotlinx.serialization.Serializable

/**
 * Type-safe navigation routes for the MaxxPixels native OTT app.
 * All screens are modeled as @Serializable objects/classes so Navigation Compose
 * can generate type-safe route APIs (no stringly-typed routes).
 */
@Serializable
object SplashRoute

@Serializable
object LoginRoute

@Serializable
object SignUpRoute

@Serializable
object SubscriptionRoute

@Serializable
object PaymentSuccessRoute

@Serializable
object PortalRoute

@Serializable
object MainRoute

@Serializable
object HomeRoute

@Serializable
object SearchRoute

@Serializable
object CategoryContentRoute

@Serializable
object NewHotRoute

@Serializable
object ShortsRoute

@Serializable
object ProfileRoute

@Serializable
object AccountRoute

@Serializable
object WatchlistRoute

@Serializable
object RentalsRoute

@Serializable
object DownloadsRoute

@Serializable
object StorageRoute

@Serializable
object SettingsRoute

@Serializable
object DevicesRoute

@Serializable
object NotificationsRoute

@Serializable
object HelpSupportRoute

@Serializable
object PrivacyLegalRoute

@Serializable
object GamesHubRoute

@Serializable
object GamesWalletRoute

/**
 * Details screen route carries the content id and optional episode/season context.
 */
@Serializable
data class DetailsRoute(
    val contentId: Long,
    val episodeId: Long? = null,
    val title: String = ""
)

/**
 * Category content route carries a typeId (content category) and optional language filter.
 */
@Serializable
data class CategoryContentRouteArgs(
    val typeId: Int = 0,
    val typeTitle: String = "",
    val language: String = "kannada"
)

/**
 * Player screen route carries the content id to play, optional episode id, title, and autoPlay flag.
 */
@Serializable
data class PlayerRoute(
    val contentId: Long,
    val episodeId: Long? = null,
    val title: String = ""
)

/**
 * Sign-up route carries an optional prefilled phone number.
 */
@Serializable
data class SignUpRouteArgs(
    val phone: String = ""
)

/**
 * Games wallet route carries an optional recommended coin amount.
 */
@Serializable
data class GamesWalletRouteArgs(
    val recommendedCoins: Int = 0
)

/**
 * Top-level navigation arguments exposed via NavHost for deep-linking support.
 */
val ROOT_ARGUMENTS = mapOf(
    "contentId" to navArgument("contentId") { type = NavType.LongType },
    "episodeId" to navArgument("episodeId") { type = NavType.LongType },
    "title" to navArgument("title") { type = NavType.StringType },
    "phone" to navArgument("phone") { type = NavType.StringType },
    "typeId" to navArgument("typeId") { type = NavType.IntType },
    "typeTitle" to navArgument("typeTitle") { type = NavType.StringType },
    "language" to navArgument("language") { type = NavType.StringType },
    "recommendedCoins" to navArgument("recommendedCoins") { type = NavType.IntType }
)
