package com.maxxpixels.tv.ui.home

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.focusGroup
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRestorer
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.tv.foundation.lazy.list.TvLazyColumn
import androidx.tv.foundation.lazy.list.TvLazyRow
import androidx.tv.foundation.lazy.list.items
import androidx.tv.material3.*
import coil.compose.AsyncImage
import com.maxxpixels.tv.core.designsystem.*
import com.maxxpixels.tv.domain.model.Banner
import com.maxxpixels.tv.domain.model.CatalogItem
import com.maxxpixels.tv.domain.model.HomeSection

@OptIn(ExperimentalTvMaterial3Api::class, androidx.compose.ui.ExperimentalComposeUiApi::class)
@Composable
fun HomeScreen(
    onOpenDetails: (Long) -> Unit,
    onResume: (Long, Long?) -> Unit,
    onOpenSearch: () -> Unit,
    onOpenProfile: () -> Unit,
    onOpenWatchlist: () -> Unit,
    onOpenSubscription: () -> Unit,
    vm: HomeViewModel = hiltViewModel(),
) {
    val state by vm.state.collectAsState()
    var browse by rememberSaveable { mutableStateOf(TvBrowse.HOME) }
    var heroIndex by rememberSaveable(browse) { mutableIntStateOf(0) }
    val rails = remember(state.catalog, browse) { state.catalog.visibleSections(browse) }
    val banners = remember(state.catalog, browse, rails) { state.catalog.visibleBanners(browse, rails) }
    val featured = banners.getOrNull(heroIndex.coerceIn(0, (banners.size - 1).coerceAtLeast(0)))
    val menuFocus = remember { FocusRequester() }
    val contentFocus = remember { FocusRequester() }
    BackHandler(browse != TvBrowse.HOME) { browse = TvBrowse.HOME; menuFocus.requestFocus() }
    LaunchedEffect(Unit) { menuFocus.requestFocus(); vm.load() }
    Row(Modifier.fillMaxSize().background(MaxxBg)) {
        BoxWithConstraints(Modifier.fillMaxHeight().width(160.dp).background(Color(0xFF151820))) {
            val compact = maxHeight < 600.dp
            Column(Modifier.fillMaxSize().padding(horizontal = 12.dp, vertical = 16.dp)
                .verticalScroll(rememberScrollState()).focusRestorer().focusGroup(),
                verticalArrangement = Arrangement.spacedBy(if (compact) 4.dp else 9.dp)) {
                Text("MAXX", color = MaxxRed, fontSize = 28.sp, fontWeight = FontWeight.Black,
                    modifier = Modifier.padding(start = 8.dp))
                Text("PIXELS", color = Color.White, fontSize = 15.sp, fontWeight = FontWeight.Bold,
                    letterSpacing = 4.sp, modifier = Modifier.padding(start = 9.dp))
                Spacer(Modifier.height(12.dp))
                SidebarItem("Search", Icons.Outlined.Search, false, onOpenSearch)
                SidebarItem("Home", Icons.Outlined.Home, browse == TvBrowse.HOME, { browse = TvBrowse.HOME },
                    Modifier.focusRequester(menuFocus))
                SidebarItem("Movies", Icons.Outlined.Movie, browse == TvBrowse.MOVIES, { browse = TvBrowse.MOVIES })
                SidebarItem("Web Series", Icons.Outlined.Tv, browse == TvBrowse.SERIES, { browse = TvBrowse.SERIES })
                SidebarItem("Short Films", Icons.Outlined.VideoLibrary, browse == TvBrowse.SHORTS, { browse = TvBrowse.SHORTS })
                SidebarItem("More", Icons.Outlined.Explore, browse == TvBrowse.MORE, { browse = TvBrowse.MORE })
                Spacer(Modifier.height(8.dp))
                SidebarItem("My List", Icons.Outlined.BookmarkBorder, false, onOpenWatchlist)
                SidebarItem("Plans", Icons.Outlined.CreditCard, false, onOpenSubscription)
                SidebarItem("Profile", Icons.Outlined.PersonOutline, false, onOpenProfile)
            }
        }
        BoxWithConstraints(Modifier.weight(1f).fillMaxHeight().padding(end = 18.dp)) {
            val heroHeight = (maxHeight * 0.64f).coerceIn(270.dp, 490.dp)
            val cardWidth = (maxWidth / 4.6f).coerceIn(140.dp, 250.dp)
            val posterWidth = (maxWidth / 6.5f).coerceIn(100.dp, 170.dp)
            key(browse) {
                TvLazyColumn(Modifier.fillMaxSize().focusRestorer().focusGroup(),
                    contentPadding = PaddingValues(top = 14.dp, bottom = 38.dp),
                    verticalArrangement = Arrangement.spacedBy(18.dp)) {
                    if (featured != null) {
                        item {
                            HeroBanner(featured, heroHeight, heroIndex, banners.size,
                                onOpen = { featured.contentId?.toLongOrNull()?.takeIf { it > 0 }?.let(onOpenDetails) },
                                onPrevious = { heroIndex = (heroIndex - 1 + banners.size) % banners.size },
                                onNext = { heroIndex = (heroIndex + 1) % banners.size },
                                focusModifier = Modifier.focusRequester(contentFocus)
                                    .focusProperties { left = menuFocus })
                        }
                    } else {
                        item {
                            Column(Modifier.padding(start = 28.dp, end = 20.dp, top = 28.dp)) {
                                Text(if (browse == TvBrowse.HOME) "Discover MaxxPixels" else browse.label,
                                    fontSize = 32.sp, color = Color.White, fontWeight = FontWeight.Bold)
                                Spacer(Modifier.height(10.dp))
                                when {
                                    state.loading -> Text("Loading content…", color = MaxxMuted)
                                    rails.isEmpty() -> {
                                        Text(state.error ?: "No titles available in this category.", color = MaxxMuted)
                                        Spacer(Modifier.height(14.dp))
                                        Button(onClick = vm::load, modifier = Modifier.focusRequester(contentFocus),
                                            colors = tvButtonColors()) { Text("Refresh") }
                                    }
                                }
                            }
                        }
                    }
                    if (state.error != null && (featured != null || rails.isNotEmpty())) {
                        item {
                            Row(Modifier.padding(horizontal = 28.dp), verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                Text(state.error.orEmpty(), color = MaxxMuted, modifier = Modifier.weight(1f))
                                Button(onClick = vm::load, colors = tvButtonColors()) { Text("Retry") }
                            }
                        }
                    }
                    items(rails, key = { it.id }) { section ->
                        SectionRow(section, cardWidth, posterWidth, menuFocus, onOpenDetails, onResume)
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun tvButtonColors() = ButtonDefaults.colors(
    containerColor = Color(0xFF30333A), contentColor = Color.White,
    focusedContainerColor = Color.White, focusedContentColor = Color.Black
)

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun SidebarItem(label: String, icon: ImageVector, selected: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Button(onClick = onClick, modifier = modifier.fillMaxWidth().height(41.dp),
        contentPadding = PaddingValues(horizontal = 10.dp),
        shape = ButtonDefaults.shape(RoundedCornerShape(9.dp)),
        scale = ButtonDefaults.scale(focusedScale = 1.035f),
        colors = ButtonDefaults.colors(
            containerColor = if (selected) Color(0xFF353A46) else Color.Transparent,
            contentColor = if (selected) Color.White else MaxxMuted,
            focusedContainerColor = Color.White, focusedContentColor = Color.Black
        )) {
        Icon(icon, contentDescription = null, modifier = Modifier.size(19.dp))
        Spacer(Modifier.width(8.dp))
        Text(label, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis,
            fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium)
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun HeroBanner(featured: Banner, height: Dp, index: Int, total: Int,
    onOpen: () -> Unit, onPrevious: () -> Unit, onNext: () -> Unit, focusModifier: Modifier) {
    BoxWithConstraints(Modifier.fillMaxWidth().height(height).clip(RoundedCornerShape(14.dp)).background(MaxxSurface)) {
        AsyncImage(model = featured.imageUrl, contentDescription = null, contentScale = ContentScale.Crop,
            modifier = Modifier.fillMaxHeight().fillMaxWidth(0.80f).align(Alignment.CenterEnd))
        Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(
            0f to MaxxBg, 0.36f to MaxxBg.copy(alpha = 0.90f), 0.70f to MaxxBg.copy(alpha = 0.14f), 1f to Color.Transparent)))
        Box(Modifier.fillMaxSize().background(Brush.verticalGradient(
            0f to Color.Transparent, 0.55f to Color.Transparent, 1f to MaxxBg)))
        Column(Modifier.align(Alignment.BottomStart).padding(start = 28.dp, bottom = 22.dp, end = 12.dp)
            .widthIn(max = (maxWidth * 0.62f).coerceAtLeast(220.dp))) {
            Text(featured.title.ifBlank { "Featured" }, fontSize = if (height < 350.dp) 32.sp else 44.sp,
                lineHeight = if (height < 350.dp) 36.sp else 48.sp, fontWeight = FontWeight.Black,
                color = Color.White, maxLines = 2, overflow = TextOverflow.Ellipsis)
            featured.description?.takeIf { it.isNotBlank() }?.let {
                Spacer(Modifier.height(8.dp))
                Text(it, color = MaxxText.copy(alpha = 0.84f), fontSize = 14.sp, lineHeight = 19.sp, maxLines = 3, overflow = TextOverflow.Ellipsis)
            }
            Spacer(Modifier.height(14.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(9.dp), verticalAlignment = Alignment.CenterVertically) {
                if (featured.contentId?.toLongOrNull()?.let { it > 0 } == true) {
                    Button(onClick = onOpen, modifier = focusModifier, colors = ButtonDefaults.colors(
                        containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) {
                        Icon(Icons.Outlined.PlayArrow, null); Spacer(Modifier.width(5.dp)); Text("View title", fontWeight = FontWeight.Bold)
                    }
                }
                if (total > 1) {
                    Button(onClick = onPrevious, colors = tvButtonColors(), modifier = Modifier.sizeIn(minWidth = 38.dp)) { Icon(Icons.Outlined.ChevronLeft, "Previous banner") }
                    Text("${index.coerceIn(0, total - 1) + 1} / $total", fontSize = 12.sp, color = MaxxText)
                    Button(onClick = onNext, colors = tvButtonColors(), modifier = Modifier.sizeIn(minWidth = 38.dp)) { Icon(Icons.Outlined.ChevronRight, "Next banner") }
                }
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class, androidx.compose.ui.ExperimentalComposeUiApi::class)
@Composable
private fun SectionRow(section: HomeSection, landscapeWidth: Dp, posterWidth: Dp,
    menuFocus: FocusRequester, onOpenDetails: (Long) -> Unit, onResume: (Long, Long?) -> Unit) {
    val wide = section.landscape || section.sectionType == "CONTINUE_WATCHING"
    val width = if (wide) landscapeWidth else posterWidth
    Column(Modifier.fillMaxWidth()) {
        Text(section.title, color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.Bold,
            modifier = Modifier.padding(start = 28.dp, bottom = 9.dp))
        TvLazyRow(Modifier.focusRestorer().focusGroup(), contentPadding = PaddingValues(start = 28.dp, end = 24.dp, top = 8.dp, bottom = 8.dp),
            horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            items(section.items, key = { it.id }) { item ->
                ContentCard(item, wide, width,
                    modifier = if (section.items.firstOrNull()?.id == item.id) Modifier.focusProperties { left = menuFocus } else Modifier,
                    showProgress = section.sectionType == "CONTINUE_WATCHING", onClick = {
                        if (section.sectionType == "CONTINUE_WATCHING" && (!item.isSeries || item.resumeEpisodeId != null)) onResume(item.id, item.resumeEpisodeId)
                        else onOpenDetails(item.id)
                    })
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun ContentCard(item: CatalogItem, wide: Boolean, width: Dp, modifier: Modifier = Modifier,
    showProgress: Boolean = false, onClick: () -> Unit) {
    var focused by remember { mutableStateOf(false) }
    val height = if (wide) width * (9f / 16f) else width * 1.5f
    Card(onClick = onClick, modifier = modifier.width(width).height(height).onFocusChanged { focused = it.isFocused },
        colors = CardDefaults.colors(containerColor = MaxxSurface, focusedContainerColor = MaxxSurface),
        scale = CardDefaults.scale(focusedScale = 1.055f), shape = CardDefaults.shape(RoundedCornerShape(10.dp))) {
        Box(Modifier.fillMaxSize().then(if (focused) Modifier.border(2.dp, Color.White, RoundedCornerShape(10.dp)) else Modifier)) {
            AsyncImage(model = if (wide) item.landscape ?: item.backdrop ?: item.thumbnail else item.thumbnail ?: item.landscape,
                contentDescription = item.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize().clip(RoundedCornerShape(10.dp)))
            Box(Modifier.fillMaxSize().background(Brush.verticalGradient(0f to Color.Transparent, 0.52f to Color.Transparent, 1f to Color.Black.copy(alpha = 0.92f))))
            val badge = when { item.isRented -> "RENTED"; item.isRent -> "RENT"; item.isPremium -> "PREMIUM"; else -> null }
            badge?.let {
                Text(it, fontSize = 9.sp, fontWeight = FontWeight.Bold, color = Color.White,
                    modifier = Modifier.align(Alignment.TopEnd).padding(8.dp).background(Color(0xDB242832), RoundedCornerShape(4.dp)).padding(horizontal = 6.dp, vertical = 3.dp))
            }
            Column(Modifier.align(Alignment.BottomStart).padding(horizontal = 9.dp, vertical = 9.dp)) {
                Text(item.name, color = Color.White, fontSize = 13.sp, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                if (wide) {
                    val meta = listOfNotNull(item.languageName, item.releaseYear).joinToString(" • ")
                    if (meta.isNotBlank()) Text(meta, color = MaxxMuted, fontSize = 11.sp, maxLines = 1)
                }
                if (showProgress) {
                    val fraction = item.percentage?.let { it.coerceIn(0, 100) / 100f }
                        ?: item.stopTime?.let { pos -> item.durationSeconds?.takeIf { it > 0 }?.let { (pos.toFloat() / it).coerceIn(0f, 1f) } }
                    if (fraction != null) {
                        Spacer(Modifier.height(5.dp))
                        Box(Modifier.fillMaxWidth().height(3.dp).background(Color.White.copy(alpha = 0.4f), RoundedCornerShape(2.dp))) {
                            Box(Modifier.fillMaxWidth(fraction).fillMaxHeight().background(MaxxRed, RoundedCornerShape(2.dp)))
                        }
                    }
                }
            }
        }
    }
}
