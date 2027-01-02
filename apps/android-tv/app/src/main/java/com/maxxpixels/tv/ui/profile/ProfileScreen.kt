package com.maxxpixels.tv.ui.profile

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Text
import coil.compose.AsyncImage
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.core.designsystem.*
import com.maxxpixels.tv.data.repository.AuthRepository
import com.maxxpixels.tv.domain.model.User
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class ProfileUiState(val user: User? = null, val loading: Boolean = true, val message: String? = null,
    val deviceCount: Int? = null, val signingOut: Boolean = false)

@HiltViewModel
class ProfileViewModel @Inject constructor(private val authRepository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(ProfileUiState())
    val state: StateFlow<ProfileUiState> = _state.asStateFlow()
    init { load() }
    fun load() {
        viewModelScope.launch {
            _state.value = _state.value.copy(loading = true, message = null)
            when (val r = authRepository.getProfile()) {
                is AppResult.Success -> _state.value = _state.value.copy(user = r.data, loading = false)
                is AppResult.Error -> _state.value = _state.value.copy(loading = false, message = r.message)
                AppResult.Loading -> Unit
            }
            when (val r = authRepository.getActiveDeviceCount()) {
                is AppResult.Success -> _state.value = _state.value.copy(deviceCount = r.data)
                else -> Unit
            }
        }
    }
    fun logout(onDone: () -> Unit) {
        if (_state.value.signingOut) return
        viewModelScope.launch {
            _state.value = _state.value.copy(signingOut = true)
            authRepository.logout()
            onDone()
        }
    }
}

@Composable
fun ProfileScreen(onBack: () -> Unit, onLoggedOut: () -> Unit, onOpenSubscription: () -> Unit,
    onOpenWatchlist: () -> Unit, vm: ProfileViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    val initialFocus = remember { FocusRequester() }
    var confirmLogout by remember { mutableStateOf(false) }
    LaunchedEffect(state.loading) { if (!state.loading) runCatching { initialFocus.requestFocus() } }
    Row(Modifier.fillMaxSize().background(MaxxBg).padding(32.dp), horizontalArrangement = Arrangement.spacedBy(26.dp)) {
        Column(Modifier.weight(1f).fillMaxHeight().verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text("My Space", color = Color.White, fontSize = 34.sp, fontWeight = FontWeight.Bold)
            Column(Modifier.fillMaxWidth().background(MaxxSurface, RoundedCornerShape(18.dp)).padding(24.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)) {
                val u = state.user
                Box(Modifier.size(76.dp).clip(CircleShape).background(MaxxRed), contentAlignment = Alignment.Center) {
                    Text(u?.fullName?.firstOrNull()?.uppercase() ?: "M", color = Color.White, fontSize = 32.sp, fontWeight = FontWeight.Bold)
                    u?.image?.let { AsyncImage(it, "Profile photo", Modifier.fillMaxSize(), contentScale = ContentScale.Crop) }
                }
                Text(u?.fullName?.ifBlank { "MaxxPixels account" } ?: if (state.loading) "Loading profile…" else "Account unavailable",
                    color = Color.White, fontSize = 26.sp, fontWeight = FontWeight.Bold)
                u?.phoneNumber?.takeIf { it.length >= 4 }?.let { Text("Phone ending in ${it.takeLast(4)}", color = MaxxMuted) }
                u?.let {
                    Text(it.packageName ?: if (it.isSubscribed) "Active membership" else "Free plan",
                        color = if (it.isSubscribed) Color(0xFFB6E1A9) else MaxxText, fontSize = 17.sp)
                    it.expiryDate?.let { date -> Text("Valid until ${date.take(10)}", color = MaxxMuted) }
                }
                state.message?.let { Text(it, color = MaxxMuted) }
                Button(onClick = vm::load, enabled = !state.loading && !state.signingOut,
                    modifier = Modifier.focusRequester(initialFocus), colors = profileButtonColors()) { Text("Refresh account") }
            }
        }
        Column(Modifier.weight(1f).fillMaxHeight().verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Spacer(Modifier.height(8.dp))
            Text("Account & devices", color = Color.White, fontSize = 24.sp, fontWeight = FontWeight.Bold)
            Column(Modifier.fillMaxWidth().background(MaxxSurface, RoundedCornerShape(14.dp)).padding(18.dp),
                verticalArrangement = Arrangement.spacedBy(7.dp)) {
                Text("Connected to MaxxPixels", color = Color.White, fontWeight = FontWeight.SemiBold)
                state.deviceCount?.let { Text("$it signed-in devices on this account", color = MaxxMuted) }
                Text("Your subscription, watchlist and viewing history follow your MaxxPixels account. Manage this TV in the mobile app: My Space → Signed-in devices.", color = MaxxMuted, fontSize = 14.sp, lineHeight = 20.sp)
            }
            Button(onClick = onOpenSubscription, modifier = Modifier.fillMaxWidth(), colors = profileButtonColors()) { Text("Subscription") }
            Button(onClick = onOpenWatchlist, modifier = Modifier.fillMaxWidth(), colors = profileButtonColors()) { Text("My List") }
            Button(onClick = onBack, modifier = Modifier.fillMaxWidth(), colors = profileButtonColors()) { Text("Back") }
            if (confirmLogout) {
                Text("Sign out this TV? You can link it again from your phone.", color = MaxxText)
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Button(onClick = { vm.logout(onLoggedOut) }, enabled = !state.signingOut, colors = profileButtonColors()) {
                        Text(if (state.signingOut) "Signing out…" else "Confirm")
                    }
                    Button(onClick = { confirmLogout = false }, enabled = !state.signingOut, colors = profileButtonColors()) { Text("Cancel") }
                }
            } else Button(onClick = { confirmLogout = true }, modifier = Modifier.fillMaxWidth(), colors = profileButtonColors()) { Text("Sign out this TV") }
        }
    }
}

@Composable
private fun profileButtonColors() = ButtonDefaults.colors(
    containerColor = Color(0xFF30333A), contentColor = Color.White,
    focusedContainerColor = Color.White, focusedContentColor = Color.Black
)
