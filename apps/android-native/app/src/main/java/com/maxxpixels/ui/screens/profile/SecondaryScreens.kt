package com.maxxpixels.ui.screens.profile

import android.content.Intent
import android.net.Uri
import android.widget.Toast
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.spring
import androidx.compose.ui.unit.Dp
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Bookmark
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.CloudDownload
import androidx.compose.material.icons.rounded.DeleteOutline
import androidx.compose.material.icons.rounded.DoneAll
import androidx.compose.material.icons.rounded.Email
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.LocalFireDepartment
import androidx.compose.material.icons.rounded.Movie
import androidx.compose.material.icons.rounded.Notifications
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import coil.compose.AsyncImage
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.maxxpixels.data.local.OfflineDownloadEntry
import com.maxxpixels.data.local.OfflineMediaStore
import com.maxxpixels.data.model.CatalogItem
import com.maxxpixels.data.model.NotificationEntry
import com.maxxpixels.data.repository.MaxxRepository
import com.maxxpixels.ui.screens.home.PortraitPosterCard
import com.maxxpixels.ui.theme.MaxxColors
import kotlinx.coroutines.launch
import java.io.File
import java.util.Locale

private val HTML_TAG_REGEX = Regex("<[^>]*>")

private fun stripHtml(raw: String): String =
    raw.replace(HTML_TAG_REGEX, " ")
        .replace("&nbsp;", " ")
        .replace("&amp;", "&")
        .replace(Regex("\\s+"), " ")
        .trim()

/**
 * Theme-Synced Frosted-Glass NotificationsScreen:
 * - Warm ambient backdrop + Header with Unread count pill & "Mark all read" action
 * - Golden/Frosted filter pills (All | Unread)
 * - Rich frosted notification cards with smart icons / thumbnails, golden unread dot & timestamps
 */
@Composable
fun NotificationsScreen(
    repository: MaxxRepository,
    onBack: () -> Unit
) {
    val scope = rememberCoroutineScope()
    var list by remember { mutableStateOf<List<NotificationEntry>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var filterTab by remember { mutableIntStateOf(0) } // 0 = All, 1 = Unread

    LaunchedEffect(Unit) {
        list = repository.getNotifications()
        loading = false
    }

    val unreadCount = list.count { !it.isRead }
    val visibleList = if (filterTab == 1) list.filter { !it.isRead } else list

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        // Custom Header with Back, Title + Unread Pill, and Mark All Read
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 18.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Surface(
                    color = Color.White.copy(alpha = 0.09f),
                    shape = CircleShape,
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.16f)),
                    modifier = Modifier
                        .size(40.dp)
                        .clickable(onClick = onBack)
                ) {
                    Box(contentAlignment = Alignment.Center) {
                        Icon(
                            Icons.AutoMirrored.Rounded.ArrowBack,
                            contentDescription = "Back",
                            tint = Color.White,
                            modifier = Modifier.size(20.dp)
                        )
                    }
                }
                Spacer(Modifier.width(12.dp))
                Text("Notifications", color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.ExtraBold)
                if (unreadCount > 0) {
                    Spacer(Modifier.width(8.dp))
                    Box(
                        modifier = Modifier
                            .clip(RoundedCornerShape(999.dp))
                            .background(MaxxColors.BrandGradient)
                            .padding(horizontal = 8.dp, vertical = 2.dp)
                    ) {
                        Text("$unreadCount", color = MaxxColors.OnPrimaryDark, fontSize = 11.sp, fontWeight = FontWeight.Black)
                    }
                }
            }

            val context = LocalContext.current
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                if (unreadCount > 0) {
                    Surface(
                        color = Color.White.copy(alpha = 0.08f),
                        shape = RoundedCornerShape(999.dp),
                        border = BorderStroke(1.dp, Color.White.copy(alpha = 0.16f)),
                        modifier = Modifier.clickable {
                            list = list.map { it.copy(isRead = true) }
                            Toast.makeText(context, "All notifications marked read", Toast.LENGTH_SHORT).show()
                            scope.launch { repository.markAllNotificationsRead() }
                        }
                    ) {
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            modifier = Modifier.padding(horizontal = 10.dp, vertical = 6.dp)
                        ) {
                            Icon(Icons.Rounded.DoneAll, null, tint = MaxxColors.Primary, modifier = Modifier.size(14.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("Read all", color = Color.White, fontSize = 11.5.sp, fontWeight = FontWeight.Bold)
                        }
                    }
                }
                if (list.isNotEmpty()) {
                    Surface(
                        color = Color(0x22EF4444),
                        shape = RoundedCornerShape(999.dp),
                        border = BorderStroke(1.dp, Color(0x55EF4444)),
                        modifier = Modifier.clickable {
                            val ids = list.map { it.id }
                            list = emptyList()
                            Toast.makeText(context, "All notifications cleared", Toast.LENGTH_SHORT).show()
                            scope.launch { repository.clearAllNotifications(ids) }
                        }
                    ) {
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            modifier = Modifier.padding(horizontal = 10.dp, vertical = 6.dp)
                        ) {
                            Icon(Icons.Rounded.DeleteOutline, null, tint = MaxxColors.ErrorSoft, modifier = Modifier.size(14.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("Clear", color = MaxxColors.ErrorSoft, fontSize = 11.5.sp, fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }
        }

        // Golden / Frosted Filter Pills
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 18.dp, vertical = 4.dp),
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            listOf("All (${list.size})", "Unread ($unreadCount)").forEachIndexed { idx, label ->
                val active = filterTab == idx
                if (active) {
                    Box(
                        modifier = Modifier
                            .clip(RoundedCornerShape(999.dp))
                            .background(MaxxColors.BrandGradient)
                            .clickable { filterTab = idx }
                            .padding(horizontal = 18.dp, vertical = 9.dp)
                    ) {
                        Text(label, color = MaxxColors.OnPrimaryDark, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
                    }
                } else {
                    Surface(
                        color = Color.White.copy(alpha = 0.08f),
                        shape = RoundedCornerShape(999.dp),
                        border = BorderStroke(1.dp, Color.White.copy(alpha = 0.16f)),
                        modifier = Modifier.clickable { filterTab = idx }
                    ) {
                        Text(
                            text = label,
                            color = Color.White.copy(alpha = 0.85f),
                            fontSize = 13.sp,
                            fontWeight = FontWeight.Medium,
                            modifier = Modifier.padding(horizontal = 18.dp, vertical = 9.dp)
                        )
                    }
                }
            }
        }

        Spacer(Modifier.height(8.dp))

        if (loading) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = MaxxColors.Primary)
            }
        } else if (visibleList.isEmpty()) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Surface(
                    color = Color.White.copy(alpha = 0.06f),
                    shape = RoundedCornerShape(24.dp),
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f)),
                    modifier = Modifier.padding(24.dp)
                ) {
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        modifier = Modifier.padding(28.dp)
                    ) {
                        Box(
                            modifier = Modifier
                                .size(60.dp)
                                .clip(CircleShape)
                                .background(MaxxColors.PrimaryTint),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.Notifications, null, tint = MaxxColors.Primary, modifier = Modifier.size(30.dp))
                        }
                        Spacer(Modifier.height(14.dp))
                        Text(
                            text = if (filterTab == 1) "All caught up!" else "No notifications yet",
                            color = Color.White,
                            fontSize = 17.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Spacer(Modifier.height(6.dp))
                        Text(
                            text = if (filterTab == 1) "You have no unread alerts." else "New releases, rental unlocks, and membership alerts will appear here.",
                            color = MaxxColors.TextSecondary,
                            fontSize = 13.sp,
                            textAlign = TextAlign.Center
                        )
                    }
                }
            }
        } else {
            LazyColumn(
                contentPadding = PaddingValues(horizontal = 18.dp, vertical = 10.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                items(visibleList, key = { it.id }) { n ->
                    val titleLower = n.title.lowercase()
                    val icon: ImageVector
                    val tint: Color
                    if (titleLower.contains("vip") || titleLower.contains("plan") || titleLower.contains("sub")) {
                        icon = Icons.Rounded.Person
                        tint = MaxxColors.Primary
                    } else if (titleLower.contains("movie") || titleLower.contains("release") || titleLower.contains("watch")) {
                        icon = Icons.Rounded.Movie
                        tint = Color(0xFFC084FC)
                    } else {
                        icon = Icons.Rounded.Notifications
                        tint = MaxxColors.Primary
                    }

                    Surface(
                        color = if (n.isRead) Color.White.copy(alpha = 0.05f) else Color.White.copy(alpha = 0.10f),
                        shape = RoundedCornerShape(20.dp),
                        border = BorderStroke(
                            1.dp,
                            if (n.isRead) Color.White.copy(alpha = 0.10f) else MaxxColors.Primary.copy(alpha = 0.45f)
                        ),
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable {
                                if (!n.isRead) {
                                    list = list.map { if (it.id == n.id) it.copy(isRead = true) else it }
                                    scope.launch { repository.markNotificationRead(n.id) }
                                }
                            }
                    ) {
                        Row(
                            modifier = Modifier.padding(14.dp),
                            verticalAlignment = Alignment.Top
                        ) {
                            Box(
                                modifier = Modifier
                                    .size(44.dp)
                                    .clip(CircleShape)
                                    .background(tint.copy(alpha = 0.15f)),
                                contentAlignment = Alignment.Center
                            ) {
                                if (n.imageUrl.isNotBlank()) {
                                    AsyncImage(
                                        model = n.imageUrl,
                                        contentDescription = n.title,
                                        contentScale = ContentScale.Crop,
                                        modifier = Modifier.fillMaxSize()
                                    )
                                } else {
                                    Icon(icon, null, tint = tint, modifier = Modifier.size(22.dp))
                                }
                            }

                            Spacer(Modifier.width(12.dp))

                            Column(modifier = Modifier.weight(1f)) {
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    verticalAlignment = Alignment.CenterVertically,
                                    horizontalArrangement = Arrangement.SpaceBetween
                                ) {
                                    Text(
                                        text = n.title,
                                        color = Color.White,
                                        fontSize = 14.5.sp,
                                        fontWeight = FontWeight.Bold,
                                        modifier = Modifier.weight(1f)
                                    )
                                    Row(
                                        verticalAlignment = Alignment.CenterVertically,
                                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                                    ) {
                                        if (!n.isRead) {
                                            Box(
                                                modifier = Modifier
                                                    .size(8.dp)
                                                    .clip(CircleShape)
                                                    .background(MaxxColors.Primary)
                                            )
                                        }
                                        Icon(
                                            imageVector = Icons.Rounded.Close,
                                            contentDescription = "Clear notification",
                                            tint = MaxxColors.TextMuted,
                                            modifier = Modifier
                                                .size(16.dp)
                                                .clickable {
                                                    list = list.filterNot { it.id == n.id }
                                                    scope.launch { repository.clearNotification(n.id) }
                                                }
                                        )
                                    }
                                }
                                if (n.message.isNotBlank()) {
                                    Spacer(Modifier.height(4.dp))
                                    Text(
                                        text = n.message,
                                        color = MaxxColors.TextSecondary,
                                        fontSize = 12.5.sp,
                                        lineHeight = 18.sp
                                    )
                                }
                                if (n.createdAt.isNotBlank()) {
                                    Spacer(Modifier.height(6.dp))
                                    Text(
                                        text = n.createdAt.take(16).replace("T", " "),
                                        color = MaxxColors.TextMuted,
                                        fontSize = 11.sp
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

/**
 * Dedicated Frosted-Glass Watchlist / Favorites Screen (routed from My Space / Profile).
 */
@Composable
fun WatchlistScreen(
    repository: MaxxRepository,
    onBack: () -> Unit,
    onOpenDetails: (Long) -> Unit,
    onExplore: () -> Unit
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<CatalogItem>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }

    LaunchedEffect(Unit) {
        items = repository.getWatchlist()
        loading = false
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 18.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Surface(
                color = Color.White.copy(alpha = 0.09f),
                shape = CircleShape,
                border = BorderStroke(1.dp, Color.White.copy(alpha = 0.16f)),
                modifier = Modifier
                    .size(40.dp)
                    .clickable(onClick = onBack)
            ) {
                Box(contentAlignment = Alignment.Center) {
                    Icon(
                        Icons.AutoMirrored.Rounded.ArrowBack,
                        contentDescription = "Back",
                        tint = Color.White,
                        modifier = Modifier.size(20.dp)
                    )
                }
            }
            Spacer(Modifier.width(12.dp))
            Text("My Watchlist", color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.ExtraBold)
            if (items.isNotEmpty()) {
                Spacer(Modifier.width(8.dp))
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(999.dp))
                        .background(MaxxColors.BrandGradient)
                        .padding(horizontal = 8.dp, vertical = 2.dp)
                ) {
                    Text("${items.size}", color = MaxxColors.OnPrimaryDark, fontSize = 11.sp, fontWeight = FontWeight.Black)
                }
            }
        }

        if (loading) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = MaxxColors.Primary)
            }
        } else if (items.isEmpty()) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Surface(
                    color = Color.White.copy(alpha = 0.06f),
                    shape = RoundedCornerShape(24.dp),
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f)),
                    modifier = Modifier.padding(24.dp)
                ) {
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        modifier = Modifier.padding(28.dp)
                    ) {
                        Box(
                            modifier = Modifier
                                .size(60.dp)
                                .clip(CircleShape)
                                .background(Color(0x28FB7185)),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.Bookmark, null, tint = Color(0xFFFB7185), modifier = Modifier.size(30.dp))
                        }
                        Spacer(Modifier.height(14.dp))
                        Text("Your Watchlist is Empty", color = Color.White, fontSize = 18.sp, fontWeight = FontWeight.ExtraBold)
                        Spacer(Modifier.height(6.dp))
                        Text(
                            "Tap + on any movie, series, or show to save your favorites here.",
                            color = MaxxColors.TextSecondary,
                            fontSize = 13.sp,
                            textAlign = TextAlign.Center
                        )
                        Spacer(Modifier.height(22.dp))
                        Box(
                            modifier = Modifier
                                .clip(RoundedCornerShape(999.dp))
                                .background(MaxxColors.BrandGradient)
                                .clickable(onClick = onExplore)
                                .padding(horizontal = 26.dp, vertical = 12.dp)
                        ) {
                            Text(
                                text = "Explore Titles",
                                color = MaxxColors.OnPrimaryDark,
                                fontSize = 13.5.sp,
                                fontWeight = FontWeight.ExtraBold
                            )
                        }
                    }
                }
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(3),
                contentPadding = PaddingValues(18.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
                verticalArrangement = Arrangement.spacedBy(14.dp)
            ) {
                items(items, key = { "wl_scr_${it.id}" }) { item ->
                    Box {
                        PortraitPosterCard(
                            item = item,
                            onClick = { onOpenDetails(item.id) },
                            showTitleBelow = true,
                            modifier = Modifier.fillMaxWidth()
                        )
                        Box(
                            modifier = Modifier
                                .align(Alignment.TopEnd)
                                .padding(6.dp)
                                .size(24.dp)
                                .clip(CircleShape)
                                .background(Color.Black.copy(alpha = 0.72f))
                                .clickable {
                                    items = items.filterNot { it.id == item.id }
                                    Toast.makeText(context, "Removed from Watchlist", Toast.LENGTH_SHORT).show()
                                    scope.launch { repository.toggleWatchlist(item.id, item.title, false) }
                                },
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.Close, contentDescription = "Remove", tint = Color.White, modifier = Modifier.size(14.dp))
                        }
                    }
                }
            }
        }
    }
}

/**
 * Frosted-Glass RentalsScreen (Available to Rent + My Rentals live from /tvod/purchases).
 */
@Composable
fun RentalsScreen(
    repository: MaxxRepository,
    onBack: () -> Unit,
    onOpenDetails: (Long) -> Unit
) {
    var activeTab by remember { mutableIntStateOf(0) }
    var available by remember { mutableStateOf<List<CatalogItem>>(emptyList()) }
    var myRentals by remember { mutableStateOf<List<CatalogItem>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }

    LaunchedEffect(Unit) {
        available = repository.getRentableContent()
        myRentals = repository.getMyRentals()
        loading = false
    }

    val currentList = if (activeTab == 0) available else myRentals

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = "Movie Rentals", onBack = onBack)

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 18.dp, vertical = 8.dp),
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            listOf("Available to Rent", "My Rentals (${myRentals.size})").forEachIndexed { idx, label ->
                val selected = activeTab == idx
                if (selected) {
                    Box(
                        modifier = Modifier
                            .weight(1f)
                            .clip(RoundedCornerShape(999.dp))
                            .background(MaxxColors.BrandGradient)
                            .clickable { activeTab = idx }
                            .padding(vertical = 11.dp),
                        contentAlignment = Alignment.Center
                    ) {
                        Text(label, color = MaxxColors.OnPrimaryDark, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
                    }
                } else {
                    Surface(
                        color = Color.White.copy(alpha = 0.08f),
                        shape = RoundedCornerShape(999.dp),
                        border = BorderStroke(1.dp, Color.White.copy(alpha = 0.16f)),
                        modifier = Modifier
                            .weight(1f)
                            .clickable { activeTab = idx }
                    ) {
                        Text(
                            text = label,
                            color = Color.White.copy(alpha = 0.85f),
                            fontSize = 13.sp,
                            fontWeight = FontWeight.Medium,
                            textAlign = TextAlign.Center,
                            modifier = Modifier.padding(vertical = 11.dp)
                        )
                    }
                }
            }
        }

        if (loading) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = MaxxColors.Primary)
            }
        } else if (currentList.isEmpty()) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Surface(
                    color = Color.White.copy(alpha = 0.06f),
                    shape = RoundedCornerShape(24.dp),
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f)),
                    modifier = Modifier.padding(24.dp)
                ) {
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        modifier = Modifier.padding(28.dp)
                    ) {
                        Box(
                            modifier = Modifier
                                .size(56.dp)
                                .clip(CircleShape)
                                .background(Color(0x28C084FC)),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.Movie, null, tint = Color(0xFFC084FC), modifier = Modifier.size(28.dp))
                        }
                        Spacer(Modifier.height(14.dp))
                        Text(
                            text = if (activeTab == 0) "No rental titles right now" else "No active rentals",
                            color = Color.White,
                            fontSize = 17.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Spacer(Modifier.height(6.dp))
                        Text(
                            "Pay-per-view premieres will appear here.",
                            color = MaxxColors.TextSecondary,
                            fontSize = 13.sp,
                            textAlign = TextAlign.Center
                        )
                    }
                }
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(3),
                contentPadding = PaddingValues(18.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                items(currentList, key = { it.id }) { item ->
                    PortraitPosterCard(
                        item = item,
                        onClick = { onOpenDetails(item.id) },
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            }
        }
    }
}

/**
 * Frosted-Glass CategoryContentScreen ("See All" 3-column grid) with top header + bottom navbar.
 */
@Composable
fun CategoryContentScreen(
    title: String,
    typeId: Int,
    categoryId: Int = 0,
    language: String? = null,
    repository: MaxxRepository,
    onBack: () -> Unit,
    onOpenDetails: (Long) -> Unit,
    onOpenHome: () -> Unit = {},
    onOpenSearch: () -> Unit = {},
    onOpenNew: () -> Unit = {},
    onOpenProfile: () -> Unit = {}
) {
    val tabs = listOf(
        Triple("Home", Icons.Rounded.Home, 0),
        Triple("Search", Icons.Rounded.Search, 1),
        Triple("New", Icons.Rounded.LocalFireDepartment, 2),
        Triple("Profile", Icons.Rounded.Person, 3)
    )
    var selectedTab by remember { mutableIntStateOf(0) }

    var items by remember { mutableStateOf<List<CatalogItem>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }

    LaunchedEffect(typeId, categoryId) {
        items = repository.getCategoryItems(typeId, categoryId)
        loading = false
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = title.ifBlank { "Catalog" }, onBack = onBack)

        if (loading) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = MaxxColors.Primary)
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(3),
                contentPadding = PaddingValues(horizontal = 18.dp, vertical = 12.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                items(items, key = { it.id }) { item ->
                    PortraitPosterCard(
                        item = item,
                        onClick = { onOpenDetails(item.id) },
                        modifier = Modifier.fillMaxWidth(),
                        showTitleBelow = true
                    )
                }
            }
        }

        Spacer(Modifier.height(8.dp))

        // Bottom Navbar (matches main tab shell style)
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 8.dp)
                .navigationBarsPadding(),
            contentAlignment = Alignment.Center
        ) {
            Surface(
                color = MaxxColors.SurfaceDark.copy(alpha = 0.92f),
                shape = RoundedCornerShape(30.dp),
                border = BorderStroke(1.dp, Color.White.copy(alpha = 0.10f)),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(70.dp)
            ) {
                BoxWithConstraints(
                    modifier = Modifier.fillMaxSize().padding(horizontal = 8.dp, vertical = 8.dp)
                ) {
                    val padding: Dp = 16.dp
                    val availableWidth: Dp = maxWidth - padding * 2
                    val tabWidthDp: Dp = availableWidth * (1f / tabs.size)

                    val pillX by animateDpAsState(
                        targetValue = tabWidthDp * selectedTab.toFloat(),
                        animationSpec = spring(
                            dampingRatio = 0.8f,
                            stiffness = 400f
                        ),
                        label = "catNavPillSlide"
                    )
                    val pillWidthDp = tabWidthDp - 8.dp

                    Box(
                        modifier = Modifier
                            .offset(x = pillX)
                            .width(pillWidthDp)
                            .height(54.dp)
                            .clip(RoundedCornerShape(20.dp))
                            .background(MaxxColors.Primary),
                        contentAlignment = Alignment.Center
                    ) {
                        tabs.forEachIndexed { index, (label, icon, _) ->
                            if (index == selectedTab) {
                                Icon(
                                    imageVector = icon,
                                    contentDescription = label,
                                    tint = MaxxColors.CinemaBlack,
                                    modifier = Modifier.size(28.dp)
                                )
                            }
                        }
                    }

                    Row(
                        modifier = Modifier.fillMaxSize(),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        tabs.forEachIndexed { index, (label, icon, _) ->
                            val active = selectedTab == index
                            Column(
                                modifier = Modifier
                                    .weight(1f)
                                    .fillMaxHeight()
                                    .clickable {
                                        selectedTab = index
                                        when (index) {
                                            0 -> onOpenHome()
                                            1 -> onOpenSearch()
                                            2 -> onOpenNew()
                                            3 -> onOpenProfile()
                                        }
                                    },
                                horizontalAlignment = Alignment.CenterHorizontally,
                                verticalArrangement = Arrangement.Center
                            ) {
                                if (!active) {
                                    Icon(
                                        imageVector = icon,
                                        contentDescription = label,
                                        tint = Color.White.copy(alpha = 0.45f),
                                        modifier = Modifier.size(26.dp)
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

/**
 * Frosted-Glass MyDownloadsScreen (backed by app-private OfflineMediaStore).
 */
@Composable
fun MyDownloadsScreen(
    onBack: () -> Unit,
    onExplore: () -> Unit
) {
    val context = LocalContext.current
    val store = remember(context) { OfflineMediaStore(context) }
    var downloads by remember { mutableStateOf<List<OfflineDownloadEntry>>(emptyList()) }

    LaunchedEffect(Unit) {
        downloads = store.listDownloads()
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = "My Downloads", onBack = onBack)
        if (downloads.isEmpty()) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Surface(
                    color = Color.White.copy(alpha = 0.06f),
                    shape = RoundedCornerShape(24.dp),
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f)),
                    modifier = Modifier.padding(24.dp)
                ) {
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        modifier = Modifier.padding(28.dp)
                    ) {
                        Box(
                            modifier = Modifier
                                .size(60.dp)
                                .clip(CircleShape)
                                .background(Color(0x2660A5FA)),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.CloudDownload, null, tint = Color(0xFF60A5FA), modifier = Modifier.size(30.dp))
                        }
                        Spacer(Modifier.height(14.dp))
                        Text("No Downloads Yet", color = Color.White, fontSize = 18.sp, fontWeight = FontWeight.ExtraBold)
                        Spacer(Modifier.height(6.dp))
                        Text(
                            "Titles you save for offline viewing are stored privately inside the app and appear here.",
                            color = MaxxColors.TextSecondary,
                            fontSize = 13.sp,
                            textAlign = TextAlign.Center
                        )
                        Spacer(Modifier.height(22.dp))
                        Box(
                            modifier = Modifier
                                .clip(RoundedCornerShape(999.dp))
                                .background(MaxxColors.BrandGradient)
                                .clickable(onClick = onExplore)
                                .padding(horizontal = 26.dp, vertical = 12.dp)
                        ) {
                            Text(
                                text = "Find Something to Watch",
                                color = MaxxColors.OnPrimaryDark,
                                fontSize = 13.5.sp,
                                fontWeight = FontWeight.ExtraBold
                            )
                        }
                    }
                }
            }
        } else {
            LazyColumn(
                contentPadding = PaddingValues(18.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                items(downloads, key = { "dl_${it.contentId}" }) { dl ->
                    val mb = String.format(Locale.US, "%.1f MB", dl.sizeBytes / (1024.0 * 1024.0))
                    Surface(
                        color = Color.White.copy(alpha = 0.07f),
                        shape = RoundedCornerShape(18.dp),
                        border = BorderStroke(1.dp, Color.White.copy(alpha = 0.14f)),
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Row(
                            modifier = Modifier.padding(12.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Box(
                                modifier = Modifier
                                    .width(72.dp)
                                    .height(48.dp)
                                    .clip(RoundedCornerShape(10.dp))
                                    .background(MaxxColors.SurfaceDark)
                            ) {
                                if (dl.posterUrl.isNotBlank()) {
                                    AsyncImage(
                                        model = dl.posterUrl,
                                        contentDescription = dl.title,
                                        contentScale = ContentScale.Crop,
                                        modifier = Modifier.fillMaxSize()
                                    )
                                }
                            }
                            Spacer(Modifier.width(12.dp))
                            Column(modifier = Modifier.weight(1f)) {
                                Text(dl.title, color = Color.White, fontSize = 14.sp, fontWeight = FontWeight.Bold, maxLines = 1)
                                Spacer(Modifier.height(2.dp))
                                Text(
                                    text = listOfNotNull(dl.durationLabel.takeIf { it.isNotBlank() }, mb, "Private Storage").joinToString(" • "),
                                    color = MaxxColors.TextSecondary,
                                    fontSize = 11.5.sp
                                )
                            }
                            Box(
                                modifier = Modifier
                                    .size(36.dp)
                                    .clip(CircleShape)
                                    .background(Color(0x24EF4444))
                                    .clickable {
                                        store.deleteDownload(dl.contentId)
                                        downloads = store.listDownloads()
                                        Toast.makeText(context, "Removed ${dl.title}", Toast.LENGTH_SHORT).show()
                                    },
                                contentAlignment = Alignment.Center
                            ) {
                                Icon(Icons.Rounded.DeleteOutline, contentDescription = "Delete", tint = MaxxColors.ErrorSoft, modifier = Modifier.size(18.dp))
                            }
                        }
                    }
                }
            }
        }
    }
}

/**
 * Frosted-Glass SettingsScreen (persisted in SharedPreferences).
 */
@Composable
fun SettingsScreen(onBack: () -> Unit) {
    val context = LocalContext.current
    val prefs = remember { context.getSharedPreferences("maxx_app_settings", android.content.Context.MODE_PRIVATE) }

    var quality by remember { mutableStateOf(prefs.getString("video_quality", "Auto (Best)") ?: "Auto (Best)") }
    var wifiOnly by remember { mutableStateOf(prefs.getBoolean("wifi_only", false)) }
    var autoplay by remember { mutableStateOf(prefs.getBoolean("autoplay", true)) }
    var pushEnabled by remember { mutableStateOf(prefs.getBoolean("push_enabled", true)) }

    val qualities = listOf("Auto (Best)", "1080p Full HD", "720p HD", "480p Data Saver")

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = "App Settings", onBack = onBack)

        LazyColumn(
            contentPadding = PaddingValues(18.dp),
            verticalArrangement = Arrangement.spacedBy(18.dp)
        ) {
            item {
                Text(
                    "STREAMING QUALITY",
                    color = MaxxColors.TextMuted,
                    fontSize = 11.sp,
                    fontWeight = FontWeight.Black,
                    letterSpacing = 1.2.sp,
                    modifier = Modifier.padding(start = 6.dp)
                )
                Spacer(Modifier.height(8.dp))
                Surface(
                    color = Color.White.copy(alpha = 0.06f),
                    shape = RoundedCornerShape(22.dp),
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f))
                ) {
                    Column {
                        qualities.forEachIndexed { idx, q ->
                            val selected = quality == q
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .clickable {
                                        quality = q
                                        prefs.edit().putString("video_quality", q).apply()
                                    }
                                    .padding(horizontal = 16.dp, vertical = 15.dp),
                                horizontalArrangement = Arrangement.SpaceBetween,
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Text(
                                    text = q,
                                    color = if (selected) MaxxColors.Primary else Color.White,
                                    fontSize = 14.5.sp,
                                    fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium
                                )
                                Box(
                                    modifier = Modifier
                                        .size(22.dp)
                                        .clip(CircleShape)
                                        .background(if (selected) MaxxColors.Primary else Color.White.copy(alpha = 0.10f)),
                                    contentAlignment = Alignment.Center
                                ) {
                                    if (selected) {
                                        Icon(
                                            Icons.Rounded.Check,
                                            contentDescription = null,
                                            tint = MaxxColors.OnPrimaryDark,
                                            modifier = Modifier.size(14.dp)
                                        )
                                    }
                                }
                            }
                            if (idx < qualities.lastIndex) {
                                HorizontalDivider(
                                    thickness = 0.5.dp,
                                    color = Color.White.copy(alpha = 0.08f),
                                    modifier = Modifier.padding(horizontal = 16.dp)
                                )
                            }
                        }
                    }
                }
            }

            item {
                Text(
                    "PLAYBACK & NOTIFICATIONS",
                    color = MaxxColors.TextMuted,
                    fontSize = 11.sp,
                    fontWeight = FontWeight.Black,
                    letterSpacing = 1.2.sp,
                    modifier = Modifier.padding(start = 6.dp)
                )
                Spacer(Modifier.height(8.dp))
                Surface(
                    color = Color.White.copy(alpha = 0.06f),
                    shape = RoundedCornerShape(22.dp),
                    border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f))
                ) {
                    Column {
                        SettingToggleRow("Wi-Fi Only Streaming", "Save mobile data while watching", wifiOnly) {
                            wifiOnly = it; prefs.edit().putBoolean("wifi_only", it).apply()
                        }
                        HorizontalDivider(thickness = 0.5.dp, color = Color.White.copy(alpha = 0.08f), modifier = Modifier.padding(horizontal = 16.dp))
                        SettingToggleRow("Autoplay Next Episode", "Automatically play the next episode", autoplay) {
                            autoplay = it; prefs.edit().putBoolean("autoplay", it).apply()
                        }
                        HorizontalDivider(thickness = 0.5.dp, color = Color.White.copy(alpha = 0.08f), modifier = Modifier.padding(horizontal = 16.dp))
                        SettingToggleRow("Push Notifications", "New releases and offers", pushEnabled) {
                            pushEnabled = it; prefs.edit().putBoolean("push_enabled", it).apply()
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun SettingToggleRow(title: String, subtitle: String, checked: Boolean, onCheckedChange: (Boolean) -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(title, color = Color.White, fontSize = 14.5.sp, fontWeight = FontWeight.Bold)
            Spacer(Modifier.height(2.dp))
            Text(subtitle, color = MaxxColors.TextSecondary, fontSize = 12.sp)
        }
        Switch(
            checked = checked,
            onCheckedChange = onCheckedChange,
            colors = SwitchDefaults.colors(
                checkedThumbColor = MaxxColors.OnPrimaryDark,
                checkedTrackColor = MaxxColors.Primary,
                uncheckedThumbColor = Color.White,
                uncheckedTrackColor = Color.White.copy(alpha = 0.16f)
            )
        )
    }
}

/**
 * Frosted-Glass StorageScreen (real Android cache size + clear cache).
 */
@Composable
fun StorageScreen(onBack: () -> Unit) {
    val context = LocalContext.current
    fun calcDirBytes(dir: File?): Long =
        dir?.walkTopDown()?.filter { it.isFile }?.sumOf { it.length() } ?: 0L

    var cacheMb by remember { mutableStateOf(calcDirBytes(context.cacheDir) / (1024.0 * 1024.0)) }
    var cleared by remember { mutableStateOf(false) }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = "Storage & Data", onBack = onBack)

        Column(modifier = Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            Surface(
                color = Color.White.copy(alpha = 0.06f),
                shape = RoundedCornerShape(24.dp),
                border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f)),
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(modifier = Modifier.padding(20.dp)) {
                    Text(
                        text = "APP & IMAGE CACHE",
                        color = MaxxColors.TextMuted,
                        fontSize = 11.sp,
                        fontWeight = FontWeight.Black,
                        letterSpacing = 1.sp
                    )
                    Spacer(Modifier.height(8.dp))
                    Text(
                        text = String.format(Locale.US, "%.2f MB", cacheMb),
                        color = Color.White,
                        fontSize = 30.sp,
                        fontWeight = FontWeight.Black
                    )
                    Spacer(Modifier.height(4.dp))
                    Text(
                        text = "Temporary posters, thumbnails, and API cache stored on this device.",
                        color = MaxxColors.TextSecondary,
                        fontSize = 12.5.sp
                    )
                    Spacer(Modifier.height(18.dp))
                    Box(
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(48.dp)
                            .clip(RoundedCornerShape(999.dp))
                            .background(MaxxColors.BrandGradient)
                            .clickable {
                                context.cacheDir?.deleteRecursively()
                                cacheMb = calcDirBytes(context.cacheDir) / (1024.0 * 1024.0)
                                cleared = true
                            },
                        contentAlignment = Alignment.Center
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.DeleteOutline, null, tint = MaxxColors.OnPrimaryDark, modifier = Modifier.size(18.dp))
                            Spacer(Modifier.width(6.dp))
                            Text(
                                text = if (cleared) "Cache Cleared" else "Clear Cache",
                                color = MaxxColors.OnPrimaryDark,
                                fontSize = 14.sp,
                                fontWeight = FontWeight.ExtraBold
                            )
                        }
                    }
                }
            }
        }
    }
}

/**
 * Frosted-Glass HelpSupportScreen (FAQ Accordion + Email Support CTA).
 */
@Composable
fun HelpSupportScreen(onBack: () -> Unit) {
    val context = LocalContext.current
    val faqs = listOf(
        "How do I activate my MaxxPixels subscription?" to "Go to My Space -> Subscription, choose a plan, apply any coupon code, and complete payment via Razorpay.",
        "Can I watch on multiple devices?" to "Yes, your MaxxPixels account works seamlessly across Web, Android Mobile, and Smart TV.",
        "How do MAXX GAMES coins work?" to "Open MAXX GAMES from the Portal Hub to play Ludo, Carrom, Snooker, and Chess using your linked wallet.",
        "How do I contact support?" to "Email support@maxxpixels.com with your registered mobile number for priority assistance."
    )
    var expandedIdx by remember { mutableIntStateOf(0) }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = "Help & Support", onBack = onBack)

        LazyColumn(
            contentPadding = PaddingValues(18.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            items(faqs.indices.toList()) { idx ->
                val (q, a) = faqs[idx]
                val open = expandedIdx == idx
                Surface(
                    color = Color.White.copy(alpha = if (open) 0.09f else 0.06f),
                    shape = RoundedCornerShape(18.dp),
                    border = BorderStroke(
                        1.dp,
                        if (open) MaxxColors.Primary.copy(alpha = 0.45f) else Color.White.copy(alpha = 0.12f)
                    ),
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { expandedIdx = if (open) -1 else idx }
                ) {
                    Column(modifier = Modifier.padding(16.dp)) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Text(q, color = Color.White, fontSize = 14.sp, fontWeight = FontWeight.Bold, modifier = Modifier.weight(1f))
                            Spacer(Modifier.width(8.dp))
                            Icon(
                                if (open) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore,
                                contentDescription = null,
                                tint = if (open) MaxxColors.Primary else MaxxColors.TextSecondary
                            )
                        }
                        if (open) {
                            Spacer(Modifier.height(10.dp))
                            Text(a, color = MaxxColors.TextSecondary, fontSize = 12.5.sp, lineHeight = 19.sp)
                        }
                    }
                }
            }

            item {
                Spacer(Modifier.height(6.dp))
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(50.dp)
                        .clip(RoundedCornerShape(999.dp))
                        .background(MaxxColors.BrandGradient)
                        .clickable {
                            runCatching {
                                context.startActivity(Intent(Intent.ACTION_SENDTO, Uri.parse("mailto:support@maxxpixels.com")))
                            }
                        },
                    contentAlignment = Alignment.Center
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.Email, null, tint = MaxxColors.OnPrimaryDark, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("Email Support", color = MaxxColors.OnPrimaryDark, fontSize = 14.5.sp, fontWeight = FontWeight.ExtraBold)
                    }
                }
            }
        }
    }
}

/**
 * Frosted-Glass PrivacyLegalScreen with live GET /api/v1/legal API integration.
 */
@Composable
fun PrivacyLegalScreen(
    repository: MaxxRepository,
    onBack: () -> Unit
) {
    var pages by remember { mutableStateOf<Map<String, String>>(emptyMap()) }
    var loading by remember { mutableStateOf(true) }

    LaunchedEffect(Unit) {
        pages = repository.getLegalPages()
        loading = false
    }

    val displayPages = if (pages.isNotEmpty()) pages else mapOf(
        "Terms of Use" to "By accessing MaxxPixels OTT and MAXX GAMES, you agree to stream content for personal, non-commercial use in accordance with applicable Indian laws.",
        "Privacy Policy" to "We collect only the account details required to authenticate your mobile session, manage your subscription, and sync your watchlist across devices.",
        "Refund & Cancellation Policy" to "Subscriptions can be managed anytime from My Space -> Subscription. For billing queries, write to support@maxxpixels.com."
    )

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        ScreenTopHeader(title = "Privacy & Legal", onBack = onBack)

        if (loading) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = MaxxColors.Primary)
            }
        } else {
            LazyColumn(
                contentPadding = PaddingValues(18.dp),
                verticalArrangement = Arrangement.spacedBy(14.dp)
            ) {
                items(displayPages.entries.toList()) { (title, body) ->
                    Surface(
                        color = Color.White.copy(alpha = 0.06f),
                        shape = RoundedCornerShape(22.dp),
                        border = BorderStroke(1.dp, Color.White.copy(alpha = 0.12f)),
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Column(modifier = Modifier.padding(18.dp)) {
                            Text(title, color = MaxxColors.Primary, fontSize = 15.5.sp, fontWeight = FontWeight.ExtraBold)
                            Spacer(Modifier.height(8.dp))
                            Text(
                                text = stripHtml(body),
                                color = MaxxColors.TextSecondary,
                                fontSize = 13.sp,
                                lineHeight = 20.sp
                            )
                        }
                    }
                }
            }
        }
    }
}
