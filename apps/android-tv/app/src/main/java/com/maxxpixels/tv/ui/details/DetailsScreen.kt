package com.maxxpixels.tv.ui.details

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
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
import com.maxxpixels.tv.domain.model.Episode

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun DetailsScreen(
    contentId: String,
    onBack: () -> Unit,
    onPlay: (contentId: Long, episodeId: Long?) -> Unit,
    vm: DetailsViewModel = hiltViewModel(),
) {
    val state by vm.state.collectAsState()
    val item = state.item

    TvLazyColumn(modifier = Modifier.fillMaxSize().background(MaxxBg), contentPadding = PaddingValues(bottom = 56.dp)) {
        item {
            Box(Modifier.fillMaxWidth().height(560.dp)) {
                AsyncImage(model = item?.backdrop ?: item?.landscape ?: item?.thumbnail, contentDescription = item?.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
                Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(listOf(Color.Black.copy(alpha = 0.95f), Color.Black.copy(alpha = 0.45f), Color.Transparent), endX = 1500f)))
                Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, Color.Transparent, MaxxBg), startY = 120f)))
                Column(Modifier.align(Alignment.BottomStart).padding(horizontal = 56.dp, vertical = 40.dp).widthIn(max = 820.dp)) {
                    Text("MAXXPIXELS", color = MaxxRed, fontSize = 14.sp, fontWeight = FontWeight.Bold, letterSpacing = 3.sp)
                    Spacer(Modifier.height(8.dp))
                    Text(item?.name ?: "Loading...", color = Color.White, fontSize = 52.sp, fontWeight = FontWeight.ExtraBold, lineHeight = 56.sp, maxLines = 2, overflow = TextOverflow.Ellipsis)
                    Spacer(Modifier.height(12.dp))
                    val meta = listOfNotNull(item?.releaseYear, item?.languageName, item?.maturityRating, item?.durationSeconds?.let { "${it / 60} min" }).filter { it.isNotBlank() }
                    if (meta.isNotEmpty()) {
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
                            meta.forEachIndexed { index, value ->
                                Text(value, color = if (index == 0) Color(0xFF7CFC9A) else Color.White.copy(alpha = 0.85f), fontSize = 15.sp, fontWeight = FontWeight.Medium)
                                if (index < meta.lastIndex) Text("•", color = Color.White.copy(alpha = 0.5f))
                            }
                        }
                        Spacer(Modifier.height(12.dp))
                    }
                    item?.description?.let { Text(it, color = Color.White.copy(alpha = 0.86f), fontSize = 17.sp, maxLines = 4, overflow = TextOverflow.Ellipsis, lineHeight = 25.sp) }
                    Spacer(Modifier.height(22.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                        Button(
                            onClick = {
                                val c = item ?: return@Button
                                if (!c.isSeries) onPlay(c.id, null)
                                else {
                                    val ep = c.seasons.getOrNull(state.selectedSeasonIndex)?.episodes?.firstOrNull()
                                    if (ep != null) onPlay(c.id, ep.id)
                                }
                            },
                            colors = ButtonDefaults.colors(containerColor = Color.White, contentColor = Color.Black, focusedContainerColor = MaxxRed, focusedContentColor = Color.White)
                        ) { Text(if (item?.isSeries == true) "  ▶  Play S1 E1  " else "  ▶  Play  ", fontWeight = FontWeight.Bold) }
                        Button(onClick = { vm.addToWatchlist() }, colors = ButtonDefaults.colors(containerColor = Color.White.copy(alpha = 0.16f), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("＋ My List") }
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
                TvLazyRow(contentPadding = PaddingValues(horizontal = 56.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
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

        if (state.loading) item { Text("Loading details...", color = Color.White, modifier = Modifier.padding(56.dp)) }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun EpisodeRow(ep: Episode, onPlay: () -> Unit) {
    Card(
        onClick = onPlay,
        modifier = Modifier.padding(horizontal = 56.dp, vertical = 8.dp).fillMaxWidth().height(140.dp),
        colors = CardDefaults.colors(containerColor = Color(0xFF18181D), focusedContainerColor = Color(0xFF2A2A30)),
        scale = CardDefaults.scale(focusedScale = 1.01f),
        shape = CardDefaults.shape(RoundedCornerShape(10.dp))
    ) {
        Row(Modifier.fillMaxSize(), verticalAlignment = Alignment.CenterVertically) {
            Text("${ep.episodeNumber}", color = Color.White.copy(alpha = 0.6f), fontSize = 22.sp, fontWeight = FontWeight.Bold, modifier = Modifier.padding(start = 20.dp, end = 16.dp))
            AsyncImage(model = ep.thumbnailUrl, contentDescription = ep.title, contentScale = ContentScale.Crop, modifier = Modifier.width(240.dp).fillMaxHeight().padding(vertical = 8.dp).clip(RoundedCornerShape(8.dp)))
            Column(Modifier.padding(horizontal = 20.dp).weight(1f)) {
                Text(ep.title, color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                ep.description?.let { Spacer(Modifier.height(6.dp)); Text(it, color = Color.White.copy(alpha = 0.72f), fontSize = 14.sp, maxLines = 2, overflow = TextOverflow.Ellipsis) }
                ep.durationSeconds?.let { Spacer(Modifier.height(6.dp)); Text("${it / 60} min", color = Color.White.copy(alpha = 0.55f), fontSize = 12.sp) }
            }
            Text("▶", color = Color.White, fontSize = 20.sp, modifier = Modifier.padding(end = 24.dp))
        }
    }
}
