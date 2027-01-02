package com.maxxpixels.tv.ui.watchlist

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.Alignment
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.focusRestorer
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.foundation.focusGroup
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.tv.material3.*
import coil.compose.AsyncImage
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.core.designsystem.MaxxBg
import com.maxxpixels.tv.data.repository.PlaybackRepository
import com.maxxpixels.tv.domain.model.CatalogItem
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class WatchlistUiState(val loading: Boolean = true, val items: List<CatalogItem> = emptyList(), val error: String? = null)

@HiltViewModel
class WatchlistViewModel @Inject constructor(private val repo: PlaybackRepository) : ViewModel() {
    private val _state = MutableStateFlow(WatchlistUiState())
    val state: StateFlow<WatchlistUiState> = _state.asStateFlow()
    init { load() }
    fun load() { viewModelScope.launch {
        _state.value = WatchlistUiState(loading = true)
        when (val r = repo.getWatchlist()) {
            is AppResult.Success -> _state.value = WatchlistUiState(loading = false, items = r.data)
            is AppResult.Error -> _state.value = WatchlistUiState(loading = false, error = r.message)
            AppResult.Loading -> {}
        }
    } }
}

@OptIn(ExperimentalTvMaterial3Api::class, ExperimentalComposeUiApi::class)
@Composable
fun WatchlistScreen(onBack: () -> Unit, onOpenDetails: (Long) -> Unit, vm: WatchlistViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    val initialFocus = remember { FocusRequester() }
    LaunchedEffect(Unit) { initialFocus.requestFocus() }
    Column(Modifier.fillMaxSize().background(MaxxBg).padding(48.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(onClick = onBack, modifier = Modifier.focusRequester(initialFocus), colors = ButtonDefaults.colors(containerColor = Color(0xFF2A2A30), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Back") }
            Text("My Watchlist", color = Color.White, fontSize = 32.sp, fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(16.dp))
        if (state.loading) Text("Loading...", color = Color.White)
        state.error?.let { Text(it, color = Color(0xFFFF6B6B)); Button(onClick = vm::load) { Text("Retry") } }
        if (!state.loading && state.error == null && state.items.isEmpty()) Text("Titles you save will appear here.", color = Color.LightGray)
        LazyVerticalGrid(columns = GridCells.Adaptive(138.dp), contentPadding = PaddingValues(8.dp), horizontalArrangement = Arrangement.spacedBy(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp), modifier = Modifier.fillMaxSize().focusRestorer().focusGroup()) {
            items(state.items, key = { it.id }) { item ->
                Card(onClick = { onOpenDetails(item.id) }, modifier = Modifier.aspectRatio(2f / 3f), scale = CardDefaults.scale(focusedScale = 1.05f)) {
                    Box(Modifier.fillMaxSize()) {
                        AsyncImage(model = item.thumbnail ?: item.landscape, contentDescription = item.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
                        Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, Color.Black.copy(alpha = 0.85f)), startY = 80f)))
                        Text(item.name, color = Color.White, modifier = Modifier.align(Alignment.BottomStart).padding(10.dp), maxLines = 2)
                    }
                }
            }
        }
    }
}
