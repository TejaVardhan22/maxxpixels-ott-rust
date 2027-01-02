package com.maxxpixels.tv.ui.search

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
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
import com.maxxpixels.tv.core.designsystem.MaxxRed
import com.maxxpixels.tv.data.repository.CatalogRepository
import com.maxxpixels.tv.domain.model.CatalogItem
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class SearchUiState(val query: String = "", val loading: Boolean = false, val results: List<CatalogItem> = emptyList(), val error: String? = null)

@HiltViewModel
class SearchViewModel @Inject constructor(private val repo: CatalogRepository) : ViewModel() {
    private val _state = MutableStateFlow(SearchUiState())
    val state: StateFlow<SearchUiState> = _state.asStateFlow()
    fun onQuery(v: String) { _state.value = _state.value.copy(query = v) }
    fun search() {
        val q = _state.value.query.trim()
        if (q.isBlank()) return
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null)
            when (val r = repo.search(q)) {
                is AppResult.Success -> _state.value = _state.value.copy(loading = false, results = r.data)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class, ExperimentalComposeUiApi::class)
@Composable
fun SearchScreen(onBack: () -> Unit, onOpenDetails: (Long) -> Unit, vm: SearchViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    val initialFocus = remember { FocusRequester() }
    LaunchedEffect(Unit) { initialFocus.requestFocus() }
    Column(Modifier.fillMaxSize().background(MaxxBg).padding(48.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(onClick = onBack, colors = ButtonDefaults.colors(containerColor = Color(0xFF2A2A30), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Back") }
            Text("Search", color = Color.White, fontSize = 32.sp, fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(16.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            OutlinedTextField(
                value = state.query, onValueChange = vm::onQuery, modifier = Modifier.weight(1f).focusRequester(initialFocus),
                label = { androidx.compose.material3.Text("Search movies, series...") }, singleLine = true,
                colors = OutlinedTextFieldDefaults.colors(focusedTextColor = Color.White, unfocusedTextColor = Color.White, focusedBorderColor = MaxxRed, unfocusedBorderColor = Color.Gray, focusedLabelColor = MaxxRed, unfocusedLabelColor = Color.LightGray, cursorColor = MaxxRed)
            )
            Button(onClick = vm::search, colors = ButtonDefaults.colors(containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Search") }
        }
        Spacer(Modifier.height(16.dp))
        state.error?.let { Text(it, color = Color(0xFFFF6B6B)); Spacer(Modifier.height(8.dp)) }
        if (state.loading) Text("Searching…", color = Color.White)
        else if (state.error == null && state.results.isEmpty()) Text(
            if (state.query.isBlank()) "Enter a title to find movies or series." else "No results to display.", color = Color.LightGray)
        LazyVerticalGrid(columns = GridCells.Adaptive(138.dp), contentPadding = PaddingValues(8.dp), horizontalArrangement = Arrangement.spacedBy(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp), modifier = Modifier.fillMaxSize().focusRestorer().focusGroup()) {
            items(state.results, key = { it.id }) { item ->
                Card(onClick = { onOpenDetails(item.id) }, modifier = Modifier.aspectRatio(2f / 3f), scale = CardDefaults.scale(focusedScale = 1.05f), shape = CardDefaults.shape(RoundedCornerShape(10.dp))) {
                    Box(Modifier.fillMaxSize()) {
                        AsyncImage(model = item.thumbnail ?: item.landscape, contentDescription = item.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
                        Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, Color.Black.copy(alpha = 0.85f)), startY = 80f)))
                        Text(item.name, color = Color.White, fontSize = 13.sp, modifier = Modifier.align(Alignment.BottomStart).padding(10.dp), maxLines = 2)
                    }
                }
            }
        }
    }
}
