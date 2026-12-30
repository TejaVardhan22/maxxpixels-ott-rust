package com.maxxpixels.tv.navigation

sealed class NavRoute(val route: String) {
    data object Splash : NavRoute("splash")
    data object Login : NavRoute("login")
    data object Home : NavRoute("home")
    data object Search : NavRoute("search")
    data object Details : NavRoute("details/{contentId}") {
        fun create(contentId: String) = "details/$contentId"
    }
    data object Player : NavRoute("player/{contentId}?episodeId={episodeId}") {
        fun create(contentId: Long, episodeId: Long? = null): String =
            "player/$contentId?episodeId=${episodeId ?: -1}"
    }
    data object Watchlist : NavRoute("watchlist")
    data object History : NavRoute("history")
    data object Subscription : NavRoute("subscription")
    data object Profile : NavRoute("profile")
}
