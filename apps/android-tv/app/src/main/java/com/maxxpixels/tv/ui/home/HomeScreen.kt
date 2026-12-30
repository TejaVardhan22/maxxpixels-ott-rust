package com.maxxpixels.tv.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.tv.foundation.lazy.list.TvLazyColumn
import androidx.tv.foundation.lazy.list.TvLazyRow
import androidx.tv.foundation.lazy.list.items
import androidx.tv.material3.*
import coil.compose.AsyncImage
import com.maxxpixels.tv.core.designsystem.MaxxBg
import com.maxxpixels.tv.core.designsystem.MaxxRed
import com.maxxpixels.tv.domain.model.Banner
import com.maxxpixels.tv.domain.model.CatalogItem
import com.maxxpixels.tv.domain.model.HomeSection

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun HomeScreen(
    onOpenDetails: (Long) -> Unit,
    onOpenSearch: () -> Unit,
    onOpenProfile: () -> Unit,
    onOpenWatchlist: () -> Unit,
    onOpenSubscription: () -> Unit,
    vm: HomeViewModel = hiltViewModel(),
) {
    val state by vm.state.collectAsState()
    val firstFocus = remember { FocusRequester() }
    LaunchedEffect(state.loading) {
        if (!state.loading) {
            kotlinx.coroutines.delay(150)
            runCatching { firstFocus.requestFocus() }
        }
    }

    Box(Modifier.fillMaxSize().background(MaxxBg)) {
        TvLazyColumn(
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(bottom = 56.dp),
            verticalArrangement = Arrangement.spacedBy(26.dp)
        ) {
            item { Spacer(Modifier.height(8.dp)) }
            val featured = state.catalog.banners.firstOrNull()
            item {
                HeroBanner(
                    featured = featured,
                    onPlay = { featured?.contentId?.toLongOrNull()?.let(onOpenDetails) },
                    onMoreInfo = { featured?.contentId?.toLongOrNull()?.let(onOpenDetails) },
                    primaryFocus = firstFocus
                )
            }

            item {
                MenuRow(
                    onOpenSearch = onOpenSearch,
                    onOpenWatchlist = onOpenWatchlist,
                    onOpenSubscription = onOpenSubscription,
                    onOpenProfile = onOpenProfile,
                    searchFocusRequester = if (featured == null) firstFocus else null
                )
            }

            if (state.loading) {
                item { Text("Loading your experience...", color = Color.White.copy(alpha = 0.8f), modifier = Modifier.padding(horizontal = 56.dp)) }
            }
            state.error?.let { err ->
                item {
                    Column(Modifier.padding(horizontal = 56.dp)) {
                        Text(err, color = Color(0xFFFF6B6B))
                        Spacer(Modifier.height(8.dp))
                        Button(onClick = vm::load, colors = navButtonColors()) { Text("Retry") }
                    }
                }
            }
            if (!state.loading && state.error == null && state.catalog.sections.isEmpty() && state.catalog.banners.isEmpty()) {
                item {
                    Column(Modifier.padding(horizontal = 56.dp)) {
                        Text("No content available right now.", color = Color.White, fontSize = 20.sp)
                        Spacer(Modifier.height(12.dp))
                        Button(onClick = vm::load, colors = navButtonColors()) { Text("Retry") }
                    }
                }
            }
            items(state.catalog.sections, key = { it.id }) { section ->
                SectionRow(section = section, onOpenDetails = onOpenDetails)
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun navButtonColors() = ButtonDefaults.colors(
    containerColor = Color.White.copy(alpha = 0.12f),
    contentColor = Color.White,
    focusedContainerColor = Color.White,
    focusedContentColor = Color.Black
)

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun MenuRow(
    onOpenSearch: () -> Unit,
    onOpenWatchlist: () -> Unit,
    onOpenSubscription: () -> Unit,
    onOpenProfile: () -> Unit,
    searchFocusRequester: FocusRequester? = null,
) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = 56.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(22.dp)) {
            Text("M", color = MaxxRed, fontSize = 42.sp, fontWeight = FontWeight.Black)
            Text("Home", color = Color.White, fontSize = 17.sp, fontWeight = FontWeight.Bold)
            Text("Shows", color = Color.White.copy(alpha = 0.72f), fontSize = 17.sp)
            Text("Movies", color = Color.White.copy(alpha = 0.72f), fontSize = 17.sp)
            Text("New & Popular", color = Color.White.copy(alpha = 0.72f), fontSize = 17.sp)
            Text("My List", color = Color.White.copy(alpha = 0.72f), fontSize = 17.sp)
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            NavButton("Search", onOpenSearch, modifier = if (searchFocusRequester != null) Modifier.focusRequester(searchFocusRequester) else Modifier)
            NavButton("My List", onOpenWatchlist)
            NavButton("Plans", onOpenSubscription)
            NavButton("Profile", onOpenProfile)
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun NavButton(label: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Button(onClick = onClick, modifier = modifier, colors = navButtonColors()) { Text(label) }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun HeroBanner(featured: Banner?, onPlay: () -> Unit, onMoreInfo: () -> Unit, primaryFocus: FocusRequester) {
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(520.dp)
            .padding(horizontal = 24.dp)
            .clip(RoundedCornerShape(18.dp))
    ) {
        if (featured?.imageUrl != null) {
            AsyncImage(model = featured.imageUrl, contentDescription = featured.title, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
        } else {
            Box(Modifier.fillMaxSize().background(Color(0xFF1A1A20)))
        }
        Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(listOf(Color.Black.copy(alpha = 0.92f), Color.Black.copy(alpha = 0.35f), Color.Transparent), endX = 1400f)))
        Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, Color.Transparent, MaxxBg.copy(alpha = 0.95f)), startY = 120f)))
        Column(modifier = Modifier.align(Alignment.BottomStart).padding(start = 56.dp, bottom = 56.dp, end = 56.dp).widthIn(max = 700.dp)) {
            Text("MAXXPIXELS ORIGINAL", color = MaxxRed, fontSize = 14.sp, fontWeight = FontWeight.Bold, letterSpacing = 3.sp)
            Spacer(Modifier.height(10.dp))
            Text(featured?.title ?: "Welcome to MaxxPixels", color = Color.White, fontSize = 54.sp, fontWeight = FontWeight.ExtraBold, maxLines = 2, overflow = TextOverflow.Ellipsis, lineHeight = 58.sp)
            featured?.description?.let {
                Spacer(Modifier.height(12.dp))
                Text(it, color = Color.White.copy(alpha = 0.86f), fontSize = 18.sp, maxLines = 3, overflow = TextOverflow.Ellipsis, lineHeight = 26.sp)
            }
            Spacer(Modifier.height(22.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                Button(
                    onClick = onPlay,
                    modifier = Modifier.focusRequester(primaryFocus),
                    colors = ButtonDefaults.colors(containerColor = Color.White, contentColor = Color.Black, focusedContainerColor = MaxxRed, focusedContentColor = Color.White)
                ) { Text("  ▶  Play  ", fontWeight = FontWeight.Bold, fontSize = 18.sp) }
                Button(onClick = onMoreInfo, colors = ButtonDefaults.colors(containerColor = Color.White.copy(alpha = 0.28f), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("  ⓘ  More Info  ", fontWeight = FontWeight.SemiBold, fontSize = 18.sp) }
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun SectionRow(section: HomeSection, onOpenDetails: (Long) -> Unit) {
    Column(Modifier.fillMaxWidth()) {
        Row(Modifier.padding(horizontal = 56.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(section.title, color = Color.White, fontSize = 24.sp, fontWeight = FontWeight.Bold)
            Spacer(Modifier.width(10.dp))
            Text("›", color = MaxxRed, fontSize = 28.sp, fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(14.dp))
        TvLazyRow(contentPadding = PaddingValues(horizontal = 56.dp), horizontalArrangement = Arrangement.spacedBy(18.dp)) {
            items(section.items, key = { "${section.id}-${it.id}" }) { item ->
                ContentCard(item = item, wide = section.landscape, onClick = { onOpenDetails(item.id) })
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun ContentCard(item: CatalogItem, wide: Boolean, onClick: () -> Unit) {
    var focused by remember { mutableStateOf(false) }
    val width = if (wide) 340.dp else 190.dp
    val height = if (wide) 192.dp else 285.dp
    Card(
        onClick = onClick,
        modifier = Modifier.width(width).height(height).onFocusChanged { focused = it.isFocused },
        colors = CardDefaults.colors(containerColor = Color(0xFF1A1A20), focusedContainerColor = Color(0xFF1A1A20)),
        scale = CardDefaults.scale(focusedScale = 1.08f),
        shape = CardDefaults.shape(RoundedCornerShape(10.dp))
    ) {
        Box(Modifier.fillMaxSize()) {
            AsyncImage(model = item.landscape ?: item.thumbnail ?: item.backdrop, contentDescription = item.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
            Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, Color.Black.copy(alpha = 0.25f), Color.Black.copy(alpha = 0.92f)), startY = 80f)))
            if (item.isPremium) {
                Text("PREMIUM", color = Color.White, fontSize = 10.sp, fontWeight = FontWeight.Bold, modifier = Modifier.align(Alignment.TopEnd).padding(10.dp).background(MaxxRed, RoundedCornerShape(4.dp)).padding(horizontal = 8.dp, vertical = 4.dp))
            }
            Column(Modifier.align(Alignment.BottomStart).padding(14.dp)) {
                Text(item.name, color = Color.White, fontSize = 15.sp, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                val meta = listOfNotNull(item.languageName, item.releaseYear).joinToString(" • ")
                if (meta.isNotBlank()) Text(meta, color = Color.White.copy(alpha = 0.72f), fontSize = 11.sp, maxLines = 1)
            }
            if (focused) {
                Box(Modifier.fillMaxSize().background(Color.Transparent).padding(0.dp))
            }
        }
    }
}
