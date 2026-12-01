package com.maxxpixels.ui.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.maxxpixels.data.repository.ApiResult
import com.maxxpixels.data.repository.MaxxRepository
import com.maxxpixels.ui.theme.MaxxColors
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

sealed class HomeUiState {
    object Loading : HomeUiState()
    data class Success(
        val banners: List<com.maxxpixels.data.model.CatalogItem> = emptyList(),
        val sections: List<com.maxxpixels.data.repository.MaxxRepository.HomeData?> = emptyList(),
        val contentTypes: List<com.maxxpixels.data.model.ContentTypeItem> = emptyList(),
        val continueWatching: List<com.maxxpixels.data.model.CatalogItem> = emptyList(),
        val fromCache: Boolean = false
    ) : HomeUiState()
    data class Error(val message: String, val isDisconnected: Boolean = false) : HomeUiState()
}

@HiltViewModel
class HomeViewModel @Inject constructor(
    private val repository: MaxxRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<HomeUiState>(HomeUiState.Loading)
    val uiState: StateFlow<HomeUiState> = _uiState.asStateFlow()

    fun loadHomeCatalog(typeId: Int = 0, language: String? = null) {
        viewModelScope.launch {
            _uiState.value = HomeUiState.Loading
            when (val res = repository.loadHomeCatalog(typeId, language)) {
                is ApiResult.Success -> {
                    _uiState.value = HomeUiState.Success(
                        banners = res.data.banners,
                        sections = listOf(res.data),
                        contentTypes = res.data.contentTypes,
                        continueWatching = res.data.continueWatching,
                        fromCache = res.data.fromCache
                    )
                }
                is ApiResult.Error -> {
                    _uiState.value = HomeUiState.Error(res.message, res.isDisconnected)
                }
            }
        }
    }
}

sealed class DetailsUiState {
    object Loading : DetailsUiState()
    data class Success(
        val item: com.maxxpixels.data.model.CatalogItem,
        val episodes: List<com.maxxpixels.data.model.EpisodeItem> = emptyList(),
        val inWatchlist: Boolean = false,
        val rentUnlocked: Boolean = false
    ) : DetailsUiState()
    data class Error(val message: String) : DetailsUiState()
}

@HiltViewModel
class DetailsViewModel @Inject constructor(
    private val repository: MaxxRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<DetailsUiState>(DetailsUiState.Loading)
    val uiState: StateFlow<DetailsUiState> = _uiState.asStateFlow()

    fun loadDetails(contentId: Long) {
        viewModelScope.launch {
            _uiState.value = DetailsUiState.Loading
            when (val res = repository.getContentDetail(contentId)) {
                is ApiResult.Success -> {
                    val detail = res.data
                    val inWatchlist = repository.sessionManager.session.value?.let { session ->
                        if (session.isLoggedIn) {
                            repository.getWatchlist().any { it.id == contentId }
                        } else false
                    } ?: false
                    _uiState.value = DetailsUiState.Success(
                        item = detail,
                        episodes = detail.seasons.firstOrNull()?.let {
                            repository.getSeasonEpisodes(it.id)
                        } ?: emptyList(),
                        inWatchlist = inWatchlist,
                        rentUnlocked = detail.isPurchased
                    )
                }
                is ApiResult.Error -> {
                    _uiState.value = DetailsUiState.Error(res.message)
                }
            }
        }
    }

    fun toggleWatchlist(contentId: Long, title: String, add: Boolean) {
        viewModelScope.launch {
            repository.toggleWatchlist(contentId, title, add)
        }
    }
}

sealed class PlayerUiState {
    object Loading : PlayerUiState()
    data class Success(
        val streamUrl: String,
        val sessionToken: String = "",
        val resumePositionSeconds: Int = 0,
        val durationSeconds: Int = 0,
        val showAds: Boolean = false,
        val vastTagUrl: String? = null,
        val isHls: Boolean = true
    ) : PlayerUiState()
    data class Error(val message: String) : PlayerUiState()
}

@HiltViewModel
class PlayerViewModel @Inject constructor(
    private val repository: MaxxRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<PlayerUiState>(PlayerUiState.Loading)
    val uiState: StateFlow<PlayerUiState> = _uiState.asStateFlow()

    fun authorizePlayback(contentId: Long, episodeId: Long? = null) {
        viewModelScope.launch {
            _uiState.value = PlayerUiState.Loading
            when (val res = repository.authorizePlayback(contentId, episodeId)) {
                is ApiResult.Success -> {
                    val auth = res.data
                    _uiState.value = PlayerUiState.Success(
                        streamUrl = auth.streamUrl,
                        sessionToken = auth.sessionToken,
                        resumePositionSeconds = auth.resumePositionSeconds,
                        durationSeconds = auth.durationSeconds,
                        showAds = auth.showAds,
                        vastTagUrl = auth.vastTagUrl,
                        isHls = auth.isHls
                    )
                }
                is ApiResult.Error -> {
                    _uiState.value = PlayerUiState.Error(res.message)
                }
            }
        }
    }
}

sealed class SubscriptionUiState {
    object Loading : SubscriptionUiState()
    data class Success(
        val plans: List<com.maxxpixels.data.model.SubscriptionPlan> = emptyList()
    ) : SubscriptionUiState()
    data class Error(val message: String) : SubscriptionUiState()
}

@HiltViewModel
class SubscriptionViewModel @Inject constructor(
    private val repository: MaxxRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<SubscriptionUiState>(SubscriptionUiState.Loading)
    val uiState: StateFlow<SubscriptionUiState> = _uiState.asStateFlow()

    fun loadPlans() {
        viewModelScope.launch {
            _uiState.value = SubscriptionUiState.Loading
            when (val res = repository.getPlans()) {
                is ApiResult.Success -> {
                    _uiState.value = SubscriptionUiState.Success(res.data)
                }
                is ApiResult.Error -> {
                    _uiState.value = SubscriptionUiState.Error(res.message)
                }
            }
        }
    }

    fun validateCoupon(code: String, amount: Double, planId: Long) {
        viewModelScope.launch {
            when (val res = repository.validateCoupon(code, amount, planId)) {
                is ApiResult.Success -> {
                    // discount applied - emit success with updated state handled by UI
                }
                is ApiResult.Error -> {
                    // error handled via UI
                }
            }
        }
    }

    fun createOrder(plan: com.maxxpixels.data.model.SubscriptionPlan, couponCode: String?) {
        viewModelScope.launch {
            repository.createSubscriptionOrder(plan, couponCode)
        }
    }

    fun verifyPayment(orderId: String, paymentId: String, signature: String, planName: String) {
        viewModelScope.launch {
            repository.verifyPayment(orderId, paymentId, signature, planName)
        }
    }
}

sealed class AuthUiState {
    object Loading : AuthUiState()
    data class Success(
        val hasActiveSubscription: Boolean = false
    ) : AuthUiState()
    data class Error(val message: String) : AuthUiState()
}

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val repository: MaxxRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<AuthUiState>(AuthUiState.Loading)
    val uiState: StateFlow<AuthUiState> = _uiState.asStateFlow()

    fun verifyPhoneOtp(
        phone: String,
        otp: String,
        isRegister: Boolean,
        firstName: String?,
        lastName: String?,
        email: String?,
        agentCode: String?
    ) {
        viewModelScope.launch {
            _uiState.value = AuthUiState.Loading
            when (val res = repository.verifyPhoneOtp(
                phone = phone,
                otp = otp,
                isRegister = isRegister,
                firstName = firstName,
                lastName = lastName,
                email = email,
                agentCode = agentCode
            )) {
                is ApiResult.Success -> {
                    _uiState.value = AuthUiState.Success(res.data.hasActiveSubscription)
                }
                is ApiResult.Error -> {
                    _uiState.value = AuthUiState.Error(res.message)
                }
            }
        }
    }
}

@HiltViewModel
class ProfileViewModel @Inject constructor(
    private val repository: MaxxRepository
) : ViewModel() {

    private val _uiState = MutableStateFlow<List<com.maxxpixels.data.model.CatalogItem>>(emptyList())
    val watchlist: StateFlow<List<com.maxxpixels.data.model.CatalogItem>> = _uiState.asStateFlow()

    fun loadWatchlist() {
        viewModelScope.launch {
            _uiState.value = repository.getWatchlist()
        }
    }
}
