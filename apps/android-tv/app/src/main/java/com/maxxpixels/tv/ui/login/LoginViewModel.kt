package com.maxxpixels.tv.ui.login

import android.content.Context
import android.provider.Settings
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.repository.AuthRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class LoginUiState(
    val phone: String = "",
    val otp: String = "",
    val otpSent: Boolean = false,
    val loading: Boolean = false,
    val message: String? = null,
    val error: String? = null,
    val loggedIn: Boolean = false,
    val qrCode: String? = null,
    val qrStatus: String? = null,
)

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val authRepository: AuthRepository,
    @ApplicationContext private val context: Context,
) : ViewModel() {
    private val _state = MutableStateFlow(LoginUiState())
    val state: StateFlow<LoginUiState> = _state.asStateFlow()
    private var pollJob: Job? = null

    init {
        startQrLogin()
    }

    private fun deviceId(): String = Settings.Secure.getString(context.contentResolver, Settings.Secure.ANDROID_ID) ?: "android-tv"

    fun onPhoneChange(v: String) { _state.value = _state.value.copy(phone = v.filter { it.isDigit() }.take(10), error = null) }
    fun onOtpChange(v: String) { _state.value = _state.value.copy(otp = v.filter { it.isDigit() }.take(6), error = null) }
    fun editPhone() { _state.value = _state.value.copy(otpSent = false, otp = "", error = null, message = null) }

    fun sendOtp() {
        val phone = _state.value.phone
        if (phone.length < 10) { _state.value = _state.value.copy(error = "Enter a valid 10-digit phone number"); return }
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null, message = null)
            when (val r = authRepository.sendOtp(phone)) {
                is AppResult.Success -> _state.value = _state.value.copy(loading = false, otpSent = true, message = r.data)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }

    fun verifyOtp() {
        val s = _state.value
        if (s.otp.length < 4) { _state.value = s.copy(error = "Enter OTP"); return }
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null)
            when (val r = authRepository.verifyOtp(s.phone, s.otp, deviceId())) {
                is AppResult.Success -> _state.value = _state.value.copy(loading = false, loggedIn = true)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }

    fun startQrLogin() {
        pollJob?.cancel()
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null, qrStatus = "Generating code...")
            when (val r = authRepository.requestTvCode()) {
                is AppResult.Success -> {
                    _state.value = _state.value.copy(loading = false, qrCode = r.data.code, qrStatus = "Scan QR or enter code on your phone")
                    pollQr(r.data.code)
                }
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message, qrStatus = null)
                AppResult.Loading -> {}
            }
        }
    }

    private fun pollQr(code: String) {
        pollJob = viewModelScope.launch {
            repeat(300) { // ~10 minutes (backend expiry is typically 10 min)
                when (val r = authRepository.pollTvCode(code)) {
                    is AppResult.Success -> {
                        if (r.data != null) {
                            _state.value = _state.value.copy(loggedIn = true, qrStatus = "Logged in")
                            return@launch
                        }
                    }
                    is AppResult.Error -> {
                        _state.value = _state.value.copy(error = r.message, qrStatus = "QR login failed")
                        return@launch
                    }
                    AppResult.Loading -> {}
                }
                delay(2000)
            }
            _state.value = _state.value.copy(qrStatus = "Code expired. Generate a new QR.")
        }
    }

    override fun onCleared() { pollJob?.cancel(); super.onCleared() }
}
