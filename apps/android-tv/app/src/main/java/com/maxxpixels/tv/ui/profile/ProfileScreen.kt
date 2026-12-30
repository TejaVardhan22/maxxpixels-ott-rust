package com.maxxpixels.tv.ui.profile

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Text
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.core.designsystem.MaxxBg
import com.maxxpixels.tv.core.designsystem.MaxxRed
import com.maxxpixels.tv.data.repository.AuthRepository
import com.maxxpixels.tv.domain.model.User
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class ProfileUiState(val user: User? = null, val loading: Boolean = true, val message: String? = null)

@HiltViewModel
class ProfileViewModel @Inject constructor(private val authRepository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(ProfileUiState())
    val state: StateFlow<ProfileUiState> = _state.asStateFlow()
    init { viewModelScope.launch {
        when (val r = authRepository.getProfile()) {
            is AppResult.Success -> _state.value = ProfileUiState(user = r.data, loading = false)
            is AppResult.Error -> _state.value = ProfileUiState(loading = false, message = r.message)
            AppResult.Loading -> {}
        }
    } }
    fun logout(onDone: () -> Unit) { viewModelScope.launch { authRepository.logout(); onDone() } }
}

@Composable
fun ProfileScreen(onBack: () -> Unit, onLoggedOut: () -> Unit, onOpenSubscription: () -> Unit, onOpenWatchlist: () -> Unit, vm: ProfileViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    Column(Modifier.fillMaxSize().background(MaxxBg).padding(48.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Text("Profile", color = Color.White, fontSize = 32.sp, fontWeight = FontWeight.Bold)
        state.user?.let { u ->
            Text(u.fullName.ifBlank { "MaxxPixels User" }, color = Color.White, fontSize = 24.sp)
            u.phoneNumber?.let { Text("Phone: $it", color = Color.White.copy(alpha = 0.8f)) }
            u.email?.let { Text("Email: $it", color = Color.White.copy(alpha = 0.8f)) }
            Text(if (u.isSubscribed) "Subscription: ${u.packageName ?: "Active"}" else "Subscription: Free", color = if (u.isSubscribed) Color(0xFF8BC34A) else Color.White.copy(alpha = 0.8f))
            u.expiryDate?.let { Text("Expiry: $it", color = Color.White.copy(alpha = 0.7f)) }
        }
        if (state.loading) Text("Loading...", color = Color.White)
        state.message?.let { Text(it, color = Color(0xFFFF6B6B)) }
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(onClick = onOpenSubscription, colors = ButtonDefaults.colors(containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Subscription") }
            Button(onClick = onOpenWatchlist, colors = ButtonDefaults.colors(containerColor = Color(0xFF2A2A30), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Watchlist") }
            Button(onClick = onBack, colors = ButtonDefaults.colors(containerColor = Color(0xFF2A2A30), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Back") }
            Button(onClick = { vm.logout(onLoggedOut) }, colors = ButtonDefaults.colors(containerColor = Color(0xFF552222), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Logout") }
        }
    }
}
