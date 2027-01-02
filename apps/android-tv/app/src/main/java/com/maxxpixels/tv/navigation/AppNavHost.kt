package com.maxxpixels.tv.navigation

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import kotlinx.coroutines.flow.collect
import androidx.navigation.NavHostController
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.navArgument
import com.maxxpixels.tv.core.datastore.SessionStore
import com.maxxpixels.tv.ui.details.DetailsScreen
import com.maxxpixels.tv.ui.home.HomeScreen
import com.maxxpixels.tv.ui.login.LoginScreen
import com.maxxpixels.tv.ui.player.PlayerScreen
import com.maxxpixels.tv.ui.profile.ProfileScreen
import com.maxxpixels.tv.ui.search.SearchScreen
import com.maxxpixels.tv.ui.splash.SplashScreen
import com.maxxpixels.tv.ui.subscription.SubscriptionScreen
import com.maxxpixels.tv.ui.watchlist.WatchlistScreen

@Composable
fun AppNavHost(navController: NavHostController, sessionStore: SessionStore) {
    LaunchedEffect(sessionStore, navController) {
        var wasSignedIn = false
        sessionStore.sessionFlow.collect { session ->
            val route = navController.currentDestination?.route
            if (session == null && wasSignedIn && route != null &&
                route != NavRoute.Login.route && route != NavRoute.Splash.route) {
                navController.navigate(NavRoute.Login.route) {
                    popUpTo(navController.graph.id) { inclusive = false }
                    launchSingleTop = true
                }
            }
            wasSignedIn = session != null
        }
    }
    NavHost(navController = navController, startDestination = NavRoute.Splash.route) {
        composable(NavRoute.Splash.route) {
            SplashScreen(
                sessionStore = sessionStore,
                onGoHome = { navController.navigate(NavRoute.Home.route) { popUpTo(NavRoute.Splash.route) { inclusive = true } } },
                onGoLogin = { navController.navigate(NavRoute.Login.route) { popUpTo(NavRoute.Splash.route) { inclusive = true } } },
            )
        }
        composable(NavRoute.Login.route) {
            LoginScreen(onLoggedIn = { navController.navigate(NavRoute.Home.route) { popUpTo(NavRoute.Login.route) { inclusive = true } } })
        }
        composable(NavRoute.Home.route) {
            HomeScreen(
                onOpenDetails = { id -> navController.navigate(NavRoute.Details.create(id.toString())) },
                onResume = { id, episode -> navController.navigate(NavRoute.Player.create(id, episode)) },
                onOpenSearch = { navController.navigate(NavRoute.Search.route) },
                onOpenProfile = { navController.navigate(NavRoute.Profile.route) },
                onOpenWatchlist = { navController.navigate(NavRoute.Watchlist.route) },
                onOpenSubscription = { navController.navigate(NavRoute.Subscription.route) },
            )
        }
        composable(NavRoute.Search.route) {
            SearchScreen(
                onBack = { navController.popBackStack() },
                onOpenDetails = { id -> navController.navigate(NavRoute.Details.create(id.toString())) }
            )
        }
        composable(
            route = NavRoute.Details.route,
            arguments = listOf(navArgument("contentId") { type = NavType.StringType })
        ) { backStack ->
            val id = backStack.arguments?.getString("contentId") ?: return@composable
            DetailsScreen(
                contentId = id,
                onBack = { navController.popBackStack() },
                onPlay = { contentId, episodeId -> navController.navigate(NavRoute.Player.create(contentId, episodeId)) }
            )
        }
        composable(
            route = NavRoute.Player.route,
            arguments = listOf(
                navArgument("contentId") { type = NavType.LongType },
                navArgument("episodeId") { type = NavType.LongType; defaultValue = -1L }
            )
        ) { backStack ->
            val contentId = backStack.arguments?.getLong("contentId") ?: return@composable
            val ep = backStack.arguments?.getLong("episodeId") ?: -1L
            PlayerScreen(contentId = contentId, episodeId = ep.takeIf { it > 0 }, onBack = { navController.popBackStack() })
        }
        composable(NavRoute.Profile.route) {
            ProfileScreen(onBack = { navController.popBackStack() }, onLoggedOut = {
                navController.navigate(NavRoute.Login.route) { popUpTo(navController.graph.id) { inclusive = false }; launchSingleTop = true }
            }, onOpenSubscription = { navController.navigate(NavRoute.Subscription.route) }, onOpenWatchlist = { navController.navigate(NavRoute.Watchlist.route) })
        }
        composable(NavRoute.Subscription.route) {
            SubscriptionScreen(onBack = { navController.popBackStack() })
        }
        composable(NavRoute.Watchlist.route) {
            WatchlistScreen(onBack = { navController.popBackStack() }, onOpenDetails = { id -> navController.navigate(NavRoute.Details.create(id.toString())) })
        }
    }
}
