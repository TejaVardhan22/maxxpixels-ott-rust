package com.maxxpixels.tv.ui.player

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.repository.PlaybackRepository
import com.maxxpixels.tv.domain.model.PlaybackData
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class PlayerUiState(
    val loading: Boolean = true,
    val playback: PlaybackData? = null,
    val error: String? = null,
)

@HiltViewModel
class PlayerViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val playbackRepository: PlaybackRepository,
) : ViewModel() {
    val contentId: Long = savedStateHandle["contentId"] ?: 0L
    val episodeId: Long? = (savedStateHandle.get<Long>("episodeId") ?: -1L).takeIf { it > 0 }

    private val _state = MutableStateFlow(PlayerUiState())
    val state: StateFlow<PlayerUiState> = _state.asStateFlow()
    private var progressJob: Job? = null

    init { load() }

    fun load() {
        viewModelScope.launch {
            _state.value = PlayerUiState(loading = true)
            when (val r = playbackRepository.play(contentId, episodeId)) {
                is AppResult.Success -> _state.value = PlayerUiState(loading = false, playback = r.data)
                is AppResult.Error -> _state.value = PlayerUiState(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }

    fun reportVideoAd(item: com.maxxpixels.shared.ads.AdBreak, ad: com.maxxpixels.shared.ads.AdCreative, event: String) {
        playbackRepository.reportVideoAd(contentId, _state.value.playback?.sessionId, item, ad, event)
    }

    fun startProgress(getPositionSeconds: () -> Int, getDurationSeconds: () -> Int) {
        progressJob?.cancel()
        progressJob = viewModelScope.launch {
            while (true) {
                delay(15000)
                val pos = getPositionSeconds()
                val dur = getDurationSeconds()
                val token = _state.value.playback?.sessionId
                val error = playbackRepository.heartbeat(token, contentId, episodeId, pos, dur)
                if (error != null) {
                    _state.value = _state.value.copy(error = error)
                    break
                }
            }
        }
    }

    fun reportStop(positionSeconds: Int, durationSeconds: Int) {
        progressJob?.cancel()
        playbackRepository.stop(_state.value.playback?.sessionId, contentId, episodeId, positionSeconds, durationSeconds)
    }

    override fun onCleared() {
        progressJob?.cancel()
        super.onCleared()
    }
}
