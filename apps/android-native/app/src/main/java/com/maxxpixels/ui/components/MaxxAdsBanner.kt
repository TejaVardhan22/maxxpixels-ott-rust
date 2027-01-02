package com.maxxpixels.ui.components

import android.app.Activity
import android.content.Context
import android.os.Bundle
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import com.google.ads.mediation.admob.AdMobAdapter
import com.google.android.gms.ads.*
import com.google.android.gms.ads.interstitial.InterstitialAd
import com.google.android.gms.ads.interstitial.InterstitialAdLoadCallback
import com.maxxpixels.data.repository.MaxxRepository
import kotlinx.coroutines.delay

private object MobileAdsRuntime {
    private var initialized = false
    private var initializing = false
    private val listeners = mutableListOf<() -> Unit>()
    fun init(context: Context, ready: () -> Unit) {
        if (initialized) { ready(); return }
        listeners += ready
        if (initializing) return
        initializing = true
        MobileAds.setRequestConfiguration(RequestConfiguration.Builder()
            .setMaxAdContentRating(RequestConfiguration.MAX_AD_CONTENT_RATING_PG).build())
        MobileAds.initialize(context.applicationContext) {
            android.os.Handler(android.os.Looper.getMainLooper()).post {
                initialized = true
                initializing = false
                listeners.toList().also { listeners.clear() }.forEach { it() }
            }
        }
    }
    fun request(): AdRequest = AdRequest.Builder().addNetworkExtrasBundle(
        AdMobAdapter::class.java, Bundle().apply { putString("npa", "1") }
    ).build()
}

/** Mobile-only adaptive banner. No placeholder or allocated ad space on no-fill. */
@Composable
fun MaxxAdsBanner(repository: MaxxRepository, placement: String, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    var settings by remember(repository) { mutableStateOf<MaxxRepository.MobileAdSettings?>(null) }
    LaunchedEffect(repository) {
        while (true) {
            settings = repository.getMobileAdSettings()
            delay(90_000)
        }
    }
    val config = settings ?: return
    val unit = config.bannerId ?: return
    BoxWithConstraints(modifier.fillMaxWidth()) {
        val width = maxWidth.value.toInt()
        if (width < 1) return@BoxWithConstraints
        val size = remember(width) { AdSize.getCurrentOrientationAnchoredAdaptiveBannerAdSize(context, width) }
        val ad = remember(unit, width) { AdView(context).apply { setAdSize(size); adUnitId = unit } }
        var loaded by remember(ad) { mutableStateOf(false) }
        var failed by remember(ad) { mutableIntStateOf(0) }
        DisposableEffect(ad) {
            var alive = true
            ad.adListener = object : AdListener() {
                override fun onAdLoaded() { loaded = true }
                override fun onAdFailedToLoad(error: LoadAdError) { loaded = false; failed++ }
                override fun onAdImpression() {
                    if (!config.testMode) repository.reportMobileAdImpression(placement, "banner")
                }
            }
            MobileAdsRuntime.init(context) { if (alive) ad.loadAd(MobileAdsRuntime.request()) }
            onDispose { alive = false; ad.destroy() }
        }
        LaunchedEffect(ad, failed) {
            if (failed > 0) {
                delay((15_000L * (1L shl (failed - 1).coerceAtMost(2))).coerceAtMost(60_000L))
                ad.loadAd(MobileAdsRuntime.request())
            }
        }
        AndroidView(factory = { ad }, modifier = Modifier.fillMaxWidth().height(if (loaded) size.height.dp else 1.dp))
    }
}

/** Preload at the natural AVOD player transition. Never delay navigation for no-fill. */
@Composable
fun rememberPlayerExitAd(repository: MaxxRepository, enabled: Boolean, onExit: () -> Unit): () -> Unit {
    val activity = LocalContext.current as? Activity
    val latestExit by rememberUpdatedState(onExit)
    var cached by remember { mutableStateOf<InterstitialAd?>(null) }
    var showing by remember { mutableStateOf(false) }
    var test by remember { mutableStateOf(true) }
    LaunchedEffect(repository, enabled, activity) {
        cached = null
        if (!enabled || activity == null) return@LaunchedEffect
        val settings = repository.getMobileAdSettings()
        val unit = settings.interstitialId ?: return@LaunchedEffect
        test = settings.testMode
        MobileAdsRuntime.init(activity) {
            InterstitialAd.load(activity, unit, MobileAdsRuntime.request(), object : InterstitialAdLoadCallback() {
                override fun onAdLoaded(ad: InterstitialAd) { cached = ad }
                override fun onAdFailedToLoad(error: LoadAdError) { cached = null }
            })
        }
    }
    return {
        val ad = cached
        if (!showing) {
            if (!enabled || activity == null || activity.isFinishing || ad == null) latestExit()
            else {
                showing = true
                cached = null
                ad.fullScreenContentCallback = object : FullScreenContentCallback() {
                    override fun onAdImpression() { if (!test) repository.reportMobileAdImpression("player_exit", "interstitial") }
                    override fun onAdDismissedFullScreenContent() { showing = false; latestExit() }
                    override fun onAdFailedToShowFullScreenContent(error: AdError) { showing = false; latestExit() }
                }
                runCatching { ad.show(activity) }.onFailure { showing = false; latestExit() }
            }
        }
    }
}
