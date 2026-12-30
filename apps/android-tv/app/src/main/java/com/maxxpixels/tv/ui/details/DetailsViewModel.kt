package com.maxxpixels.tv.ui.details

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.repository.CatalogRepository
import com.maxxpixels.tv.data.repository.PlaybackRepository
import com.maxxpixels.tv.domain.model.CatalogItem
import com.maxxpixels.tv.domain.model.Episode
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class DetailsUiState(
    val loading: Boolean = true,
    val item: CatalogItem? = null,
    val error: String? = null,
    val selectedSeasonIndex: Int = 0,
    val watchlistMessage: String? = null,
)

@HiltViewModel
class DetailsViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val catalogRepository: CatalogRepository,
    private val playbackRepository: PlaybackRepository,
) : ViewModel() {
    private val contentId: String = savedStateHandle["contentId"] ?: ""
    private val _state = MutableStateFlow(DetailsUiState())
    val state: StateFlow<DetailsUiState> = _state.asStateFlow()

    init { load() }

    fun load() {
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null)
            when (val r = catalogRepository.getDetail(contentId)) {
                is AppResult.Success -> _state.value = _state.value.copy(loading = false, item = r.data)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }

    fun selectSeason(index: Int) { _state.value = _state.value.copy(selectedSeasonIndex = index) }

    fun addToWatchlist() {
        val id = _state.value.item?.id ?: return
        viewModelScope.launch {
            when (val r = playbackRepository.addToWatchlist(id)) {
                is AppResult.Success -> _state.value = _state.value.copy(watchlistMessage = "Added to watchlist")
                is AppResult.Error -> _state.value = _state.value.copy(watchlistMessage = r.message)
                AppResult.Loading -> {}
            }
        }
    }
}
