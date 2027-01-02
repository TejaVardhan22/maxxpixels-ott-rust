package com.maxxpixels.tv.ui.login

import android.content.Context
import android.os.Build
import java.util.UUID
import android.os.SystemClock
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
    val qrLoading: Boolean = false,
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
        if (s.loading || s.loggedIn) return
        if (s.otp.length < 4) { _state.value = s.copy(error = "Enter OTP"); return }
        pollJob?.cancel()
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, error = null, qrCode = null, qrLoading = false, qrStatus = "QR pairing paused. Generate a new code if needed.")
            when (val r = authRepository.verifyOtp(s.phone, s.otp, deviceId())) {
                is AppResult.Success -> _state.value = _state.value.copy(loading = false, loggedIn = true)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, error = r.message)
                AppResult.Loading -> {}
            }
        }
    }

    fun startQrLogin() {
        if (_state.value.loading || _state.value.loggedIn) return
        pollJob?.cancel()
        pollJob = viewModelScope.launch {
            _state.value = _state.value.copy(qrLoading = true, qrCode = null, qrStatus = "Generating code…")
            // The public six-character approval code is not the TV's polling credential.
            val secret = UUID.randomUUID().toString() + UUID.randomUUID().toString()
            val deviceName = "${Build.MANUFACTURER} ${Build.MODEL}".trim().ifBlank { "Android TV" }
            when (val result = authRepository.requestTvCode(secret, deviceName)) {
                is AppResult.Success -> {
                    val code = result.data.code
                    val end = SystemClock.elapsedRealtime() + (result.data.expiresInSeconds ?: 600).coerceIn(1, 600) * 1000L
                    _state.value = _state.value.copy(qrLoading = false, qrCode = code, qrStatus = "Waiting for approval on your phone…")
                    while (SystemClock.elapsedRealtime() < end) {
                        when (val r = authRepository.pollTvCode(code, secret)) {
                            is AppResult.Success -> if (r.data != null) {
                                _state.value = _state.value.copy(loggedIn = true, qrCode = null, qrStatus = "TV linked")
                                return@launch
                            }
                            is AppResult.Error -> {
                                _state.value = _state.value.copy(qrCode = null, qrStatus = r.message)
                                return@launch
                            }
                            AppResult.Loading -> Unit
                        }
                        delay(2000)
                    }
                    _state.value = _state.value.copy(qrCode = null, qrStatus = "Code expired. Generate a new code.")
                }
                is AppResult.Error -> _state.value = _state.value.copy(qrLoading = false, qrStatus = result.message)
                AppResult.Loading -> Unit
            }
        }
    }

    override fun onCleared() { pollJob?.cancel(); super.onCleared() }
}
