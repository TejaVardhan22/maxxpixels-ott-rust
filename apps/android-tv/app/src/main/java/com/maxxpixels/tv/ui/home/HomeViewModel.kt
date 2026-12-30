package com.maxxpixels.tv.ui.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.repository.CatalogRepository
import com.maxxpixels.tv.domain.model.HomeCatalog
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class HomeUiState(
    val loading: Boolean = true,
    val catalog: HomeCatalog = HomeCatalog(),
    val error: String? = null,
)

@HiltViewModel
class HomeViewModel @Inject constructor(private val repo: CatalogRepository) : ViewModel() {
    private val _state = MutableStateFlow(HomeUiState())
    val state: StateFlow<HomeUiState> = _state.asStateFlow()

    init { load() }

    fun load() {
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null)
            when (val r = repo.getHome()) {
                is AppResult.Success -> _state.value = HomeUiState(loading = false, catalog = r.data)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }
}
