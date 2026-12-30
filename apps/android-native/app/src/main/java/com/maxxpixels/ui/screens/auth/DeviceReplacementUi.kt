package com.maxxpixels.ui.screens.auth

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.maxxpixels.data.model.DeviceItem
import com.maxxpixels.ui.theme.MaxxColors
import java.text.SimpleDateFormat
import java.util.Locale

/** Formats an ISO-ish device timestamp as "12 Dec 2026", or null if unparseable. */
fun formatDeviceLastActive(raw: String?): String? {
    val value = raw?.trim().orEmpty()
    if (value.isBlank()) return null
    val patterns = listOf(
        "yyyy-MM-dd'T'HH:mm:ss.SSSXXX",
        "yyyy-MM-dd'T'HH:mm:ssXXX",
        "yyyy-MM-dd'T'HH:mm:ss.SSS'Z'",
        "yyyy-MM-dd'T'HH:mm:ss'Z'",
        "yyyy-MM-dd'T'HH:mm:ss",
        "yyyy-MM-dd HH:mm:ss",
        "yyyy-MM-dd"
    )
    for (pattern in patterns) {
        val parsed = runCatching {
            SimpleDateFormat(pattern, Locale.US).apply { isLenient = false }.parse(value)
        }.getOrNull()
        if (parsed != null) {
            return SimpleDateFormat("dd MMM yyyy", Locale.US).format(parsed)
        }
    }
    // Fall back to the date part of an ISO timestamp.
    val datePart = value.take(10)
    return datePart.takeIf { Regex("""\d{4}-\d{2}-\d{2}""").matches(it) }
}

/**
 * Shown during sign-in when the account has reached its device limit:
 * lists the signed-in devices and lets the user log one out to continue
 * on this device. Mirrors the React Native login flow.
 */
@Composable
fun DeviceReplacementContent(
    devices: List<DeviceItem>,
    replacingDeviceId: String?,
    replacementError: String,
    onReplace: (DeviceItem) -> Unit,
    onCancel: () -> Unit,
    modifier: Modifier = Modifier
) {
    var pending by remember { mutableStateOf<DeviceItem?>(null) }

    Column(modifier = modifier.fillMaxWidth()) {
        Text("Phone verified", color = MaxxColors.Primary, fontSize = 12.sp, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(6.dp))
        Text("Device limit reached", color = Color.White, fontSize = 24.sp, fontWeight = FontWeight.Black)
        Spacer(Modifier.height(6.dp))
        Text(
            text = "Choose a signed-in device to log out, then continue on this device.",
            color = MaxxColors.TextSecondary,
            fontSize = 13.sp,
            lineHeight = 18.sp
        )
        Spacer(Modifier.height(18.dp))

        devices.forEach { device ->
            val name = device.displayName
            val lastSeen = formatDeviceLastActive(device.lastActiveAt)?.let { "Last active $it" }
            val busy = replacingDeviceId == device.deviceId
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(bottom = 10.dp)
                    .clip(RoundedCornerShape(14.dp))
                    .background(Color.White.copy(alpha = 0.06f))
                    .border(1.dp, Color.White.copy(alpha = 0.10f), RoundedCornerShape(14.dp))
                    .clickable(enabled = replacingDeviceId == null) { pending = device }
                    .padding(horizontal = 16.dp, vertical = 14.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(name, color = Color.White, fontSize = 15.sp, fontWeight = FontWeight.SemiBold)
                    val detail = (device.detailLine.takeIf { it.isNotBlank() }?.plus("\n") ?: "") +
                        (lastSeen ?: "")
                    if (detail.isNotBlank()) {
                        Spacer(Modifier.height(3.dp))
                        Text(detail.trim(), color = Color.White.copy(alpha = 0.6f), fontSize = 12.sp, lineHeight = 16.sp)
                    }
                }
                if (busy) {
                    CircularProgressIndicator(
                        color = MaxxColors.Primary,
                        strokeWidth = 2.dp,
                        modifier = Modifier.size(20.dp)
                    )
                } else {
                    Text(
                        "Log out",
                        color = Color(0xFFFF7B7B),
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Bold,
                        modifier = Modifier.padding(start = 12.dp)
                    )
                }
            }
        }

        if (replacementError.isNotBlank()) {
            Spacer(Modifier.height(4.dp))
            Text(replacementError, color = Color(0xFFFF8A8A), fontSize = 13.sp, lineHeight = 18.sp)
            Spacer(Modifier.height(8.dp))
        }

        TextButton(
            onClick = onCancel,
            enabled = replacingDeviceId == null,
            modifier = Modifier.fillMaxWidth()
        ) {
            Text("Cancel sign-in", color = Color.White.copy(alpha = 0.65f), fontSize = 13.sp)
        }
    }

    pending?.let { device ->
        val name = device.displayName
        AlertDialog(
            onDismissRequest = { pending = null },
            title = { Text("Log out this device?") },
            text = { Text("Log out $name and sign in on this device.") },
            confirmButton = {
                TextButton(onClick = {
                    pending = null
                    onReplace(device)
                }) {
                    Text("Log out & continue", color = Color(0xFFFF5252), fontWeight = FontWeight.Bold)
                }
            },
            dismissButton = {
                TextButton(onClick = { pending = null }) { Text("Cancel") }
            }
        )
    }
}
