package com.maxxpixels.tv.ui.subscription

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
import androidx.tv.foundation.lazy.list.TvLazyColumn
import androidx.tv.foundation.lazy.list.items
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Text
import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.core.designsystem.MaxxBg
import com.maxxpixels.tv.core.designsystem.MaxxRed
import com.maxxpixels.tv.data.repository.SubscriptionRepository
import com.maxxpixels.tv.domain.model.SubscriptionPlan
import com.maxxpixels.tv.domain.model.SubscriptionStatus
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

data class SubUiState(val loading: Boolean = true, val status: SubscriptionStatus? = null, val plans: List<SubscriptionPlan> = emptyList(), val error: String? = null)

@HiltViewModel
class SubscriptionViewModel @Inject constructor(private val repo: SubscriptionRepository) : ViewModel() {
    private val _state = MutableStateFlow(SubUiState())
    val state: StateFlow<SubUiState> = _state.asStateFlow()
    init { viewModelScope.launch {
        val status = (repo.getMySubscription() as? AppResult.Success)?.data
        when (val plans = repo.getPlans()) {
            is AppResult.Success -> _state.value = SubUiState(loading = false, status = status, plans = plans.data)
            is AppResult.Error -> _state.value = SubUiState(loading = false, status = status, error = plans.message)
            AppResult.Loading -> {}
        }
    } }
}

@Composable
fun SubscriptionScreen(onBack: () -> Unit, vm: SubscriptionViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    TvLazyColumn(Modifier.fillMaxSize().background(MaxxBg), contentPadding = PaddingValues(48.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item {
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Button(onClick = onBack, colors = ButtonDefaults.colors(containerColor = Color(0xFF2A2A30), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)) { Text("Back") }
                Text("Subscription", color = Color.White, fontSize = 32.sp, fontWeight = FontWeight.Bold)
            }
        }
        item {
            val s = state.status
            Text(if (s?.isSubscribed == true) "Current plan: ${s.planName ?: "Active"}" else "Current plan: Free", color = Color.White, fontSize = 20.sp)
            s?.expiryDate?.let { Text("Expires: $it", color = Color.White.copy(alpha = 0.75f)) }
            Spacer(Modifier.height(8.dp))
            Text("To subscribe or renew, scan the MaxxPixels web/mobile app. TV billing is not processed in this app.", color = Color.White.copy(alpha = 0.75f), fontSize = 14.sp)
        }
        if (state.loading) item { Text("Loading plans...", color = Color.White) }
        state.error?.let { item { Text(it, color = Color(0xFFFF6B6B)) } }
        items(state.plans, key = { it.id }) { plan ->
            Column(Modifier.fillMaxWidth().background(Color(0xFF18181D)).padding(20.dp)) {
                Text(plan.name, color = Color.White, fontSize = 22.sp, fontWeight = FontWeight.SemiBold)
                Text("${plan.currency} ${plan.price}", color = MaxxRed, fontSize = 18.sp, fontWeight = FontWeight.Bold)
                plan.durationDays?.let { Text("$it days", color = Color.White.copy(alpha = 0.75f)) }
                plan.description?.let { Text(it, color = Color.White.copy(alpha = 0.75f)) }
            }
        }
    }
}
