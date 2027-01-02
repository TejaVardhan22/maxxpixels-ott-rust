package com.maxxpixels.ui.screens.profile

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.filled.PhoneAndroid
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.maxxpixels.data.model.DeviceItem
import com.maxxpixels.data.repository.ApiResult
import com.maxxpixels.data.repository.MaxxRepository
import com.maxxpixels.ui.screens.auth.formatDeviceLastActive
import com.maxxpixels.ui.theme.MaxxColors
import kotlinx.coroutines.launch

/**
 * Signed-in devices: lists every active device session for the account
 * (this device marked) and lets the user log out any device, log out all
 * other devices, or log out this device (-> back to login).
 * Mirrors the React Native DevicesScreen behaviour.
 */
@Composable
fun DevicesScreen(
    repository: MaxxRepository,
    onBack: () -> Unit,
    onSignedOut: () -> Unit = {}
) {
    val scope = rememberCoroutineScope()
    val session by repository.sessionManager.session.collectAsState()
    var loading by remember { mutableStateOf(true) }
    var error by remember { mutableStateOf<String?>(null) }
    var devices by remember { mutableStateOf<List<DeviceItem>>(emptyList()) }
    var actionMessage by remember { mutableStateOf<String?>(null) }
    var pendingDeviceId by remember { mutableStateOf<String?>(null) }
    var pendingLogoutOthers by remember { mutableStateOf(false) }
    var deviceToConfirm by remember { mutableStateOf<DeviceItem?>(null) }
    var confirmLogoutOthers by remember { mutableStateOf(false) }

    var tvCode by remember { mutableStateOf("") }
    var linking by remember { mutableStateOf(false) }
    var tvError by remember { mutableStateOf<String?>(null) }
    val busy = pendingDeviceId != null || pendingLogoutOthers || loading || linking

    fun load() {
        scope.launch {
            loading = true
            error = null
            when (val res = repository.getDevices()) {
                is ApiResult.Success -> devices = res.data
                is ApiResult.Error -> error = res.message
            }
            loading = false
        }
    }

    fun signOut(device: DeviceItem) {
        if (busy) return
        scope.launch {
            pendingDeviceId = device.deviceId
            actionMessage = null
            error = null
            when (val res = repository.signOutDevice(device.deviceId, device.isCurrent)) {
                is ApiResult.Success -> {
                    if (device.isCurrent) {
                        onSignedOut()
                    } else {
                        actionMessage = "${device.displayName} logged out"
                        load()
                    }
                }
                is ApiResult.Error -> error = res.message
            }
            pendingDeviceId = null
        }
    }

    fun signOutOthers() {
        if (busy) return
        scope.launch {
            pendingLogoutOthers = true
            actionMessage = null
            error = null
            when (val res = repository.logoutOtherDevices()) {
                is ApiResult.Success -> {
                    actionMessage = "All other devices logged out"
                    load()
                }
                is ApiResult.Error -> error = res.message
            }
            pendingLogoutOthers = false
        }
    }

    LaunchedEffect(session?.id) {
        tvCode = ""; tvError = null
        if (session?.isLoggedIn == true) load() else loading = false
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaxxColors.AmbientScreenBackground)
            .statusBarsPadding()
    ) {
        LazyColumn(
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(20.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            item {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = Color.White)
                    }
                    Text("Signed-in devices", color = Color.White, fontSize = 26.sp, fontWeight = FontWeight.Bold)
                    Spacer(Modifier.weight(1f))
                    TextButton(onClick = { load() }, enabled = !busy) {
                        Text("Refresh", color = MaxxColors.Primary, fontWeight = FontWeight.SemiBold)
                    }
                }
                Spacer(Modifier.height(4.dp))
                Text(
                    "Devices signed in to your account. Log out any device you don't recognise.",
                    color = Color.White.copy(alpha = 0.72f),
                    fontSize = 14.sp,
                    lineHeight = 19.sp
                )

                if (session?.isLoggedIn != true) {
                    Spacer(Modifier.height(16.dp))
                    Text("Sign in to manage your devices.", color = Color.White.copy(alpha = 0.8f))
                    Spacer(Modifier.height(10.dp))
                    Button(
                        onClick = onSignedOut,
                        colors = ButtonDefaults.buttonColors(containerColor = MaxxColors.Primary)
                    ) { Text("Go to login") }
                }
            }

            if (session?.isLoggedIn == true) {
                item {
                    Surface(Modifier.fillMaxWidth(), shape = RoundedCornerShape(16.dp), color = Color(0xFF20232B)) {
                        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                            Text("Link a TV", color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.Bold)
                            Text("Open MaxxPixels on your TV and enter the six-character code shown there. Only link a TV you trust.", color = Color.LightGray, fontSize = 14.sp)
                            OutlinedTextField(
                                value = tvCode, onValueChange = { tvCode = it.uppercase().filter { ch -> ch in 'A'..'Z' || ch in '0'..'9' }.take(6); tvError = null },
                                modifier = Modifier.fillMaxWidth(), label = { Text("TV pairing code") },
                                singleLine = true, enabled = !linking, keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Characters)
                            )
                            tvError?.let { Text(it, color = Color(0xFFFF8A8A)) }
                            Button(onClick = {
                                if (!busy && tvCode.length == 6) {
                                    linking = true
                                    scope.launch {
                                        val accountId = session?.id
                                        tvError = null; actionMessage = null
                                        when (val res = repository.linkTv(tvCode)) {
                                            is ApiResult.Success -> if (repository.sessionManager.session.value?.id == accountId) {
                                                tvCode = ""; actionMessage = "TV linked. Your TV will sign in automatically."; load()
                                            }
                                            is ApiResult.Error -> tvError = res.message
                                        }
                                        linking = false
                                    }
                                }
                            }, enabled = !busy && tvCode.matches(Regex("[A-HJ-NP-Z2-9]{6}")),
                                modifier = Modifier.fillMaxWidth(), colors = ButtonDefaults.buttonColors(containerColor = MaxxColors.Primary)) {
                                Text(if (linking) "Linking…" else "Link TV")
                            }
                        }
                    }
                }
                if (loading) {
                    item { Text("Loading devices...", color = Color.White.copy(alpha = 0.8f)) }
                }
                error?.let { msg ->
                    item {
                        Text(msg, color = Color(0xFFFF8A8A), lineHeight = 19.sp)
                    }
                }
                actionMessage?.let { msg ->
                    item { Text(msg, color = Color(0xFF8BC34A)) }
                }

                if (!loading && devices.isNotEmpty()) {
                    item {
                        Text(
                            if (devices.size == 1) "1 device signed in" else "${devices.size} devices signed in",
                            color = Color.White.copy(alpha = 0.6f),
                            fontSize = 13.sp
                        )
                    }
                }

                items(devices, key = { it.deviceId }) { device ->
                    Surface(
                        modifier = Modifier.fillMaxWidth(),
                        shape = RoundedCornerShape(16.dp),
                        color = Color.White.copy(alpha = 0.06f)
                    ) {
                        Row(
                            modifier = Modifier.padding(16.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Icon(
                                Icons.Filled.PhoneAndroid,
                                contentDescription = null,
                                tint = Color(0xFF60A5FA),
                                modifier = Modifier.size(26.dp)
                            )
                            Spacer(Modifier.width(14.dp))
                            Column(modifier = Modifier.weight(1f)) {
                                Text(device.displayName, color = Color.White, fontWeight = FontWeight.SemiBold)
                                if (device.isCurrent) {
                                    Spacer(Modifier.height(2.dp))
                                    Text("This device", color = Color(0xFF8BC34A), fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                                }
                                val detail = device.detailLine
                                if (detail.isNotBlank()) {
                                    Spacer(Modifier.height(2.dp))
                                    Text(detail, color = Color.White.copy(alpha = 0.65f), fontSize = 12.sp)
                                }
                                formatDeviceLastActive(device.lastActiveAt)?.let { date ->
                                    Spacer(Modifier.height(2.dp))
                                    Text("Last active $date", color = Color.White.copy(alpha = 0.55f), fontSize = 12.sp)
                                }
                            }
                            Spacer(Modifier.width(10.dp))
                            if (pendingDeviceId == device.deviceId) {
                                CircularProgressIndicator(
                                    color = MaxxColors.Primary,
                                    strokeWidth = 2.dp,
                                    modifier = Modifier.size(20.dp)
                                )
                            } else {
                                TextButton(
                                    onClick = { deviceToConfirm = device },
                                    enabled = !busy
                                ) {
                                    Text(
                                        "Log out",
                                        color = Color(0xFFFF7B7B),
                                        fontSize = 14.sp,
                                        fontWeight = FontWeight.Bold
                                    )
                                }
                            }
                        }
                    }
                }

                if (!loading && error == null && devices.isEmpty()) {
                    item { Text("There are no signed-in devices to show.", color = Color.White.copy(alpha = 0.75f)) }
                }

                if (devices.any { !it.isCurrent }) {
                    item {
                        Spacer(Modifier.height(4.dp))
                        OutlinedButton(
                            onClick = { confirmLogoutOthers = true },
                            enabled = !busy,
                            modifier = Modifier.fillMaxWidth()
                        ) {
                            if (pendingLogoutOthers) {
                                CircularProgressIndicator(
                                    color = MaxxColors.Primary,
                                    strokeWidth = 2.dp,
                                    modifier = Modifier.size(18.dp)
                                )
                                Spacer(Modifier.width(10.dp))
                                Text("Logging out other devices...", color = Color.White)
                            } else {
                                Text("Log out all other devices", color = Color.White, fontWeight = FontWeight.SemiBold)
                            }
                        }
                    }
                }
            }
        }
    }

    deviceToConfirm?.let { device ->
        AlertDialog(
            onDismissRequest = { deviceToConfirm = null },
            title = {
                Text(if (device.isCurrent) "Log out this device?" else "Log out this device?")
            },
            text = {
                Text(
                    if (device.isCurrent) {
                        "Log out ${device.displayName} and return to the sign-in screen."
                    } else {
                        "Log out ${device.displayName} from this account?"
                    }
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    deviceToConfirm = null
                    signOut(device)
                }) {
                    Text("Log out", color = Color(0xFFFF5252), fontWeight = FontWeight.Bold)
                }
            },
            dismissButton = {
                TextButton(onClick = { deviceToConfirm = null }) { Text("Cancel") }
            }
        )
    }

    if (confirmLogoutOthers) {
        AlertDialog(
            onDismissRequest = { confirmLogoutOthers = false },
            title = { Text("Log out all other devices?") },
            text = { Text("Every other signed-in device will be logged out. This device stays signed in.") },
            confirmButton = {
                TextButton(onClick = {
                    confirmLogoutOthers = false
                    signOutOthers()
                }) {
                    Text("Log out others", color = Color(0xFFFF5252), fontWeight = FontWeight.Bold)
                }
            },
            dismissButton = {
                TextButton(onClick = { confirmLogoutOthers = false }) { Text("Cancel") }
            }
        )
    }
}
