package com.maxxpixels.ui.screens.portal

import androidx.annotation.DrawableRes
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.union
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.MonetizationOn
import androidx.compose.material.icons.rounded.WorkspacePremium
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil.compose.AsyncImage
import com.maxxpixels.R
import com.maxxpixels.data.model.GamerProfile
import com.maxxpixels.data.model.PortalBannerItem
import com.maxxpixels.data.repository.MaxxRepository
import com.maxxpixels.ui.components.bounceClick
import com.maxxpixels.ui.theme.MaxxColors

/**
 * MaxxPixels Super-App Portal Selection Screen (Unified - all languages):
 * Shows content portals without Kannada / All-Indian split.
 *
 * Portals (top to bottom):
 *   1. MaxxPixels OTT — movies, series & originals (all languages)
 *   2. Maxx Games — casual games hub
 *   3. Maxx Fitness — coming soon (locked placeholder)
 */
@Composable
fun PortalSelectionScreen(
    repository: MaxxRepository,
    onOpenOttPortal: (typeId: Int) -> Unit,
    onOpenGamesHub: () -> Unit,
    onOpenSearch: () -> Unit,
    onOpenSubscription: () -> Unit
) {
    val session by repository.sessionManager.session.collectAsState()
    val context = LocalContext.current

    var banners by remember { mutableStateOf<List<PortalBannerItem>>(emptyList()) }
    var gamer by remember { mutableStateOf(GamerProfile()) }
    var showGamesDisclaimer by remember { mutableStateOf(false) }
    var showFitnessComingSoon by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        banners = repository.getPortalBanners()
        gamer = repository.getGamerProfile()
    }

    fun bannerFor(vararg keys: String): PortalBannerItem? =
        banners.firstOrNull { b ->
            val k = b.portalKey.lowercase()
            keys.any { k == it || k.contains(it) }
        }

    val ottBanner = bannerFor("movies & entertainment", "movies", "entertainment")
    val gamesBanner = bannerFor("games", "ludo", "carrom")
    val aiBanner = bannerFor("ai", "ai-movies")

    if (showGamesDisclaimer) {
        AlertDialog(
            onDismissRequest = { showGamesDisclaimer = false },
            containerColor = Color(0xFF1A151E),
            shape = RoundedCornerShape(24.dp),
            titleContentColor = Color.White,
            textContentColor = MaxxColors.TextSecondary,
            title = { Text("Disclaimer", fontWeight = FontWeight.ExtraBold) },
            text = {
                Text(
                    "MaxxPixels provides games to subscribers for entertainment purposes only and does not encourage betting or monetary transactions.\n\nWhile playing, you may or may not see ads for products, services, or other content, which MaxxPixels is not directly or indirectly involved in.\n\nHappy Playing,\nMaxxPixels",
                    fontSize = 13.sp,
                    lineHeight = 19.sp
                )
            },
            confirmButton = {
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(999.dp))
                        .background(MaxxColors.BrandGradient)
                        .clickable {
                            showGamesDisclaimer = false
                            onOpenGamesHub()
                        }
                        .padding(horizontal = 18.dp, vertical = 9.dp)
                ) {
                    Text("I Agree", color = MaxxColors.OnPrimaryDark, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
                }
            },
            dismissButton = {
                TextButton(onClick = { showGamesDisclaimer = false }) {
                    Text("Cancel", color = MaxxColors.TextSecondary, fontWeight = FontWeight.Bold)
                }
            }
        )
    }

    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .windowInsetsPadding(
                WindowInsets.statusBars.union(WindowInsets.displayCutout).only(WindowInsetsSides.Top)
            )
            .navigationBarsPadding(),
        contentPadding = PaddingValues(horizontal = 18.dp, vertical = 20.dp),
        verticalArrangement = Arrangement.spacedBy(18.dp, Alignment.CenterVertically)
    ) {
        item {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(top = 8.dp, bottom = 4.dp),
                contentAlignment = Alignment.Center
            ) {
                Image(
                    painter = painterResource(R.drawable.app_logo),
                    contentDescription = "MaxxPixels",
                    modifier = Modifier.height(96.dp),
                    contentScale = ContentScale.Fit
                )
            }
        }

        // 1. MAXX PIXELS OTT — movies, series & originals (all languages)
        item {
            PortalBannerCard(
                remoteImageUrl = ottBanner?.imageUrl.orEmpty(),
                fallbackDrawable = R.drawable.banner_ott,
                title = ottBanner?.title.orEmpty().ifBlank { "MaxxPixels OTT" },
                subtitle = ottBanner?.subtitle.orEmpty().ifBlank { "Movies, series & originals" },
                ctaLabel = ottBanner?.buttonLabel.orEmpty().ifBlank { "Watch Now" },
                onClick = { onOpenOttPortal(0) }
            )
        }

        // 2. MAXX GAMES
        item {
            PortalBannerCard(
                remoteImageUrl = gamesBanner?.imageUrl.orEmpty(),
                fallbackDrawable = R.drawable.banner_games,
                title = gamesBanner?.title.orEmpty().ifBlank { "Maxx Games" },
                subtitle = gamesBanner?.subtitle.orEmpty().ifBlank { "Play & win coins" },
                ctaLabel = gamesBanner?.buttonLabel.orEmpty().ifBlank { "Open Games" },
                onClick = { showGamesDisclaimer = true }
            )
        }

        // 3. MAXX FITNESS — COMING SOON (locked)
        item {
            PortalBannerCard(
                remoteImageUrl = "",
                fallbackDrawable = R.drawable.banner_ott,
                title = "Maxx Fitness",
                subtitle = "Coming Soon",
                ctaLabel = "Coming Soon",
                onClick = { showFitnessComingSoon = true },
                isLocked = true
            )
        }
    }

    // Fitness coming-soon dialog
    if (showFitnessComingSoon) {
        AlertDialog(
            onDismissRequest = { showFitnessComingSoon = false },
            containerColor = Color(0xFF1A151E),
            shape = RoundedCornerShape(24.dp),
            titleContentColor = Color.White,
            textContentColor = MaxxColors.TextSecondary,
            title = { Text("Coming Soon", fontWeight = FontWeight.ExtraBold) },
            text = {
                Text(
                    "Maxx Fitness workouts & wellness content is coming soon.\n\nStay tuned for yoga, cardio, guided workouts and more — exclusive to MaxxPixels subscribers.",
                    fontSize = 13.sp,
                    lineHeight = 19.sp
                )
            },
            confirmButton = {
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(999.dp))
                        .background(MaxxColors.BrandGradient)
                        .clickable {
                            showFitnessComingSoon = false
                        }
                        .padding(horizontal = 18.dp, vertical = 9.dp)
                ) {
                    Text("OK", color = MaxxColors.OnPrimaryDark, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
                }
            },
            dismissButton = {
                TextButton(onClick = { showFitnessComingSoon = false }) {
                    Text("Cancel", color = MaxxColors.TextSecondary, fontWeight = FontWeight.Bold)
                }
            }
        )
    }
}

@Composable
private fun PortalBannerCard(
    remoteImageUrl: String,
    @DrawableRes fallbackDrawable: Int,
    title: String,
    subtitle: String,
    ctaLabel: String,
    onClick: () -> Unit,
    isLocked: Boolean = false
) {
    Surface(
        color = MaxxColors.SurfaceGlass,
        shape = RoundedCornerShape(24.dp),
        border = BorderStroke(1.dp, Color.White.copy(alpha = if (isLocked) 0.10f else 0.16f)),
        shadowElevation = if (isLocked) 4.dp else 14.dp,
        modifier = Modifier
            .fillMaxWidth()
            .aspectRatio(2.02f)
            .bounceClick(scaleDown = 0.98f, onClick = onClick)
    ) {
        Box(modifier = Modifier.fillMaxSize()) {
            if (remoteImageUrl.isNotBlank()) {
                AsyncImage(
                    model = remoteImageUrl,
                    contentDescription = title,
                    placeholder = painterResource(fallbackDrawable),
                    error = painterResource(fallbackDrawable),
                    contentScale = ContentScale.Crop,
                    modifier = Modifier.fillMaxSize().alpha(if (isLocked) 0.55f else 1f)
                )
            } else {
                Image(
                    painter = painterResource(fallbackDrawable),
                    contentDescription = title,
                    contentScale = ContentScale.Crop,
                    modifier = Modifier.fillMaxSize().alpha(if (isLocked) 0.55f else 1f)
                )
            }

            // Dark scrim
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(
                        Brush.verticalGradient(
                            colors = listOf(Color(0x331A1219), Color(0xCC0A090E))
                        )
                    )
            )

            // Locked badge (top-right)
            if (isLocked) {
                Row(
                    modifier = Modifier
                        .align(Alignment.TopEnd)
                        .padding(12.dp)
                        .clip(RoundedCornerShape(999.dp))
                        .background(Color.Black.copy(alpha = 0.55f))
                        .padding(horizontal = 10.dp, vertical = 5.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(
                        imageVector = Icons.Rounded.Lock,
                        contentDescription = null,
                        tint = Color.White.copy(alpha = 0.85f),
                        modifier = Modifier.size(12.dp)
                    )
                    Spacer(Modifier.width(5.dp))
                    Text(
                        text = "COMING SOON",
                        color = Color.White.copy(alpha = 0.9f),
                        fontSize = 9.sp,
                        fontWeight = FontWeight.Black,
                        letterSpacing = 0.6.sp
                    )
                }
            }

            if (title.isNotBlank() || subtitle.isNotBlank()) {
                Box(
                    modifier = Modifier.fillMaxSize(),
                    contentAlignment = Alignment.Center
                ) {
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        modifier = Modifier.padding(horizontal = 18.dp)
                    ) {
                        if (title.isNotBlank()) {
                            Text(
                                text = title,
                                color = Color.White,
                                fontSize = 19.sp,
                                fontWeight = FontWeight.Black,
                                textAlign = TextAlign.Center
                            )
                        }
                        if (subtitle.isNotBlank()) {
                            Spacer(Modifier.height(6.dp))
                            Text(
                                text = subtitle,
                                color = Color.White.copy(alpha = 0.88f),
                                fontSize = 12.5.sp,
                                fontWeight = FontWeight.SemiBold,
                                textAlign = TextAlign.Center,
                                maxLines = 2
                            )
                        }
                        if (ctaLabel.isNotBlank()) {
                            Spacer(Modifier.height(10.dp))
                            val ctaBg = if (isLocked) {
                                Modifier.background(Color.White.copy(alpha = 0.18f), RoundedCornerShape(999.dp))
                            } else {
                                Modifier.background(MaxxColors.BrandGradient, RoundedCornerShape(999.dp))
                            }
                            Box(
                                modifier = Modifier
                                    .clip(RoundedCornerShape(999.dp))
                                    .then(ctaBg)
                                    .padding(horizontal = 14.dp, vertical = 5.dp)
                            ) {
                                Text(
                                    text = ctaLabel.uppercase(),
                                    color = if (isLocked) Color.White.copy(alpha = 0.8f) else MaxxColors.OnPrimaryDark,
                                    fontSize = 11.sp,
                                    fontWeight = FontWeight.Black,
                                    letterSpacing = 0.8.sp
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}
