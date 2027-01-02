package com.maxxpixels.tv.ui.details

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.focusRestorer
import androidx.compose.foundation.focusGroup
import androidx.compose.ui.ExperimentalComposeUiApi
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
import androidx.tv.foundation.lazy.list.itemsIndexed
import androidx.tv.material3.*
import coil.compose.AsyncImage
import com.maxxpixels.tv.core.designsystem.MaxxBg
import com.maxxpixels.tv.core.designsystem.MaxxRed
import com.maxxpixels.tv.core.designsystem.MaxxMuted
import com.maxxpixels.tv.domain.model.Episode

@OptIn(ExperimentalTvMaterial3Api::class, ExperimentalComposeUiApi::class)
@Composable
fun DetailsScreen(
    contentId: String,
    onBack: () -> Unit,
    onPlay: (contentId: Long, episodeId: Long?) -> Unit,
    vm: DetailsViewModel = hiltViewModel(),
) {
    val state by vm.state.collectAsState()
    val item = state.item
    val selectedSeason = item?.seasons?.getOrNull(state.selectedSeasonIndex)
    val firstEpisode = selectedSeason?.episodes?.firstOrNull()
    val primaryFocus = remember { FocusRequester() }
    LaunchedEffect(item?.id, state.loading) {
        if (!state.loading) runCatching { primaryFocus.requestFocus() }
    }
    if (item == null) {
        Box(Modifier.fillMaxSize().background(MaxxBg), contentAlignment = Alignment.Center) {
            Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(16.dp)) {
                Text(if (state.loading) "Loading details…" else state.error ?: "Title unavailable", color = Color.White, fontSize = 22.sp)
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    if (!state.loading) Button(onClick = vm::load, modifier = Modifier.focusRequester(primaryFocus)) { Text("Retry") }
                    Button(onClick = onBack, modifier = if (state.loading) Modifier.focusRequester(primaryFocus) else Modifier) { Text("Back") }
                }
            }
        }
        return
    }

    BoxWithConstraints(Modifier.fillMaxSize()) {
    val heroHeight = (maxHeight * 0.82f).coerceIn(340.dp, 560.dp)
    val copyWidth = (maxWidth * 0.63f).coerceAtLeast(280.dp)
    TvLazyColumn(modifier = Modifier.fillMaxSize().background(MaxxBg), contentPadding = PaddingValues(bottom = 56.dp)) {
        item {
            Box(Modifier.fillMaxWidth().height(heroHeight)) {
                AsyncImage(model = item?.backdrop ?: item?.landscape ?: item?.thumbnail, contentDescription = item?.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxHeight().fillMaxWidth(0.82f).align(Alignment.CenterEnd))
                Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(0f to MaxxBg, 0.30f to MaxxBg.copy(alpha = 0.9f), 0.70f to MaxxBg.copy(alpha = 0.30f), 1f to Color.Transparent)))
                Box(Modifier.fillMaxSize().background(Brush.verticalGradient(0f to Color.Transparent, 0.52f to Color.Transparent, 1f to MaxxBg)))
                Column(Modifier.align(Alignment.BottomStart).padding(horizontal = 32.dp, vertical = 24.dp).widthIn(max = copyWidth)) {
                    Text(if (item.isSeries) "WEB SERIES" else "MAXXPIXELS", color = MaxxMuted, fontSize = 12.sp, fontWeight = FontWeight.Bold, letterSpacing = 2.sp)
                    Spacer(Modifier.height(8.dp))
                    Text(item?.name ?: "Loading...", color = Color.White, fontSize = if (heroHeight < 430.dp) 34.sp else 46.sp, fontWeight = FontWeight.ExtraBold, lineHeight = if (heroHeight < 430.dp) 39.sp else 50.sp, maxLines = 2, overflow = TextOverflow.Ellipsis)
                    Spacer(Modifier.height(12.dp))
                    val meta = listOfNotNull(item.releaseYear, item.languageName, item.maturityRating, if (item.isSeries) "${item.seasons.size} seasons" else item.durationSeconds?.let { "${it / 60} min" }).filter { it.isNotBlank() }
                    if (meta.isNotEmpty()) {
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
                            meta.forEachIndexed { index, value ->
                                Text(value, color = Color.White.copy(alpha = 0.85f), fontSize = 15.sp, fontWeight = FontWeight.Medium)
                                if (index < meta.lastIndex) Text("•", color = Color.White.copy(alpha = 0.5f))
                            }
                        }
                        Spacer(Modifier.height(12.dp))
                    }
                    item?.description?.let { Text(it, color = Color.White.copy(alpha = 0.86f), fontSize = 15.sp, maxLines = 3, overflow = TextOverflow.Ellipsis, lineHeight = 21.sp) }
                    Spacer(Modifier.height(22.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                        val canPlay = !item.isSeries || firstEpisode != null
                        if (canPlay) {
                            Button(
                                onClick = { onPlay(item.id, firstEpisode?.id) },
                                modifier = Modifier.focusRequester(primaryFocus),
                                colors = ButtonDefaults.colors(containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
                            ) { Text(if (item.isSeries) "Play S${selectedSeason?.seasonNumber} E${firstEpisode?.episodeNumber}" else "Play", fontWeight = FontWeight.Bold) }
                        }
                        Button(onClick = { vm.addToWatchlist() }, modifier = if (!canPlay) Modifier.focusRequester(primaryFocus) else Modifier, colors = ButtonDefaults.colors(containerColor = Color.White.copy(alpha = 0.16f), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("＋ My List") }
                        Button(onClick = onBack, colors = ButtonDefaults.colors(containerColor = Color.White.copy(alpha = 0.16f), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Back") }
                    }
                    state.watchlistMessage?.let { Spacer(Modifier.height(10.dp)); Text(it, color = Color(0xFF8BC34A)) }
                    state.error?.let { Spacer(Modifier.height(10.dp)); Text(it, color = Color(0xFFFF6B6B)) }
                }
            }
        }

        if (item?.isSeries == true && item.seasons.isNotEmpty()) {
            item { Text("Episodes", color = Color.White, fontSize = 28.sp, fontWeight = FontWeight.Bold, modifier = Modifier.padding(horizontal = 56.dp, vertical = 8.dp)) }
            item {
                TvLazyRow(modifier = Modifier.focusRestorer().focusGroup(), contentPadding = PaddingValues(horizontal = 32.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    itemsIndexed(item.seasons) { index, season ->
                        val selected = index == state.selectedSeasonIndex
                        Button(
                            onClick = { vm.selectSeason(index) },
                            colors = ButtonDefaults.colors(
                                containerColor = if (selected) MaxxRed else Color.White.copy(alpha = 0.12f),
                                contentColor = Color.White,
                                focusedContainerColor = Color.White,
                                focusedContentColor = Color.Black
                            )
                        ) { Text(season.title.ifBlank { "Season ${season.seasonNumber}" }) }
                    }
                }
            }
            val episodes = item.seasons.getOrNull(state.selectedSeasonIndex)?.episodes.orEmpty()
            item { Spacer(Modifier.height(10.dp)) }
            items(episodes, key = { it.id }) { ep -> EpisodeRow(ep = ep, onPlay = { onPlay(item.id, ep.id) }) }
            if (episodes.isEmpty()) item { Text("No episodes available for this season.", color = Color.White.copy(alpha = 0.7f), modifier = Modifier.padding(horizontal = 56.dp, vertical = 16.dp)) }
        } else if (item != null) {
            item {
                Column(Modifier.padding(horizontal = 56.dp, vertical = 8.dp)) {
                    Text("About ${item.name}", color = Color.White, fontSize = 24.sp, fontWeight = FontWeight.Bold)
                    Spacer(Modifier.height(10.dp))
                    item.genres.takeIf { it.isNotEmpty() }?.let { Text("Genres: ${it.joinToString(", ")}", color = Color.White.copy(alpha = 0.75f), fontSize = 15.sp) }
                    item.languageName?.let { Spacer(Modifier.height(6.dp)); Text("Language: $it", color = Color.White.copy(alpha = 0.75f), fontSize = 15.sp) }
                    item.maturityRating?.let { Spacer(Modifier.height(6.dp)); Text("Rating: $it", color = Color.White.copy(alpha = 0.75f), fontSize = 15.sp) }
                }
            }
        }

        if (state.loading) item { Text("Loading details...", color = Color.White, modifier = Modifier.padding(32.dp)) }
    }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun EpisodeRow(ep: Episode, onPlay: () -> Unit) {
    Card(
        onClick = onPlay,
        modifier = Modifier.padding(horizontal = 32.dp, vertical = 8.dp).fillMaxWidth().height(112.dp),
        colors = CardDefaults.colors(containerColor = Color(0xFF18181D), focusedContainerColor = Color(0xFF2A2A30)),
        scale = CardDefaults.scale(focusedScale = 1.01f),
        shape = CardDefaults.shape(RoundedCornerShape(10.dp))
    ) {
        Row(Modifier.fillMaxSize(), verticalAlignment = Alignment.CenterVertically) {
            Text("${ep.episodeNumber}", color = Color.White.copy(alpha = 0.6f), fontSize = 22.sp, fontWeight = FontWeight.Bold, modifier = Modifier.padding(start = 20.dp, end = 16.dp))
            AsyncImage(model = ep.thumbnailUrl, contentDescription = ep.title, contentScale = ContentScale.Crop, modifier = Modifier.width(176.dp).fillMaxHeight().padding(vertical = 8.dp).clip(RoundedCornerShape(8.dp)))
            Column(Modifier.padding(horizontal = 20.dp).weight(1f)) {
                Text(ep.title, color = Color.White, fontSize = 17.sp, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                ep.description?.let { Spacer(Modifier.height(6.dp)); Text(it, color = Color.White.copy(alpha = 0.72f), fontSize = 14.sp, maxLines = 2, overflow = TextOverflow.Ellipsis) }
                val info = listOfNotNull(ep.durationSeconds?.let { "${it / 60} min" }, if (ep.isRent) ep.rentPrice?.let { "Rent ₹$it" } ?: "Rental" else null).joinToString(" • ")
                if (info.isNotBlank()) { Spacer(Modifier.height(6.dp)); Text(info, color = Color.White.copy(alpha = 0.7f), fontSize = 12.sp) }
            }
            Text("▶", color = Color.White, fontSize = 20.sp, modifier = Modifier.padding(end = 24.dp))
        }
    }
}
