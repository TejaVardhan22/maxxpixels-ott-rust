package com.maxxpixels.tv.ui.login

import android.graphics.Bitmap
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Text
import com.maxxpixels.tv.BuildConfig
import com.maxxpixels.tv.core.designsystem.MaxxBg
import com.maxxpixels.tv.core.designsystem.MaxxRed
import com.maxxpixels.tv.core.designsystem.MaxxSurface
import com.google.zxing.BarcodeFormat
import com.google.zxing.qrcode.QRCodeWriter

@Composable
fun LoginScreen(onLoggedIn: () -> Unit, vm: LoginViewModel = hiltViewModel()) {
    val state by vm.state.collectAsState()
    val phoneFocus = remember { FocusRequester() }

    LaunchedEffect(state.loggedIn) { if (state.loggedIn) onLoggedIn() }
    LaunchedEffect(Unit) { phoneFocus.requestFocus() }

    Row(
        modifier = Modifier.fillMaxSize().background(MaxxBg).padding(48.dp),
        horizontalArrangement = Arrangement.spacedBy(48.dp)
    ) {
        Column(modifier = Modifier.weight(1f).verticalScroll(rememberScrollState())) {
            Text("MAXXPIXELS", color = MaxxRed, fontSize = 40.sp, fontWeight = FontWeight.ExtraBold)
            Spacer(Modifier.height(12.dp))
            Text("Sign in to continue", color = Color.White, fontSize = 28.sp, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.height(8.dp))
            Text("Use phone OTP or scan QR with your logged-in mobile app.", color = Color.White.copy(alpha = 0.75f), fontSize = 16.sp)
            Spacer(Modifier.height(28.dp))

            OutlinedTextField(
                value = state.phone,
                onValueChange = vm::onPhoneChange,
                label = { androidx.compose.material3.Text("Mobile number") },
                placeholder = { androidx.compose.material3.Text("Enter 10-digit number") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
                modifier = Modifier.fillMaxWidth().focusRequester(phoneFocus),
                colors = OutlinedTextFieldDefaults.colors(
                    focusedTextColor = Color.White, unfocusedTextColor = Color.White,
                    focusedBorderColor = MaxxRed, unfocusedBorderColor = Color.Gray,
                    focusedLabelColor = MaxxRed, unfocusedLabelColor = Color.LightGray,
                    cursorColor = MaxxRed,
                    focusedPlaceholderColor = Color.Gray,
                    unfocusedPlaceholderColor = Color.Gray
                )
            )
            Spacer(Modifier.height(16.dp))
            if (state.otpSent) {
                OutlinedTextField(
                    value = state.otp,
                    onValueChange = vm::onOtpChange,
                    label = { androidx.compose.material3.Text("OTP") },
                    placeholder = { androidx.compose.material3.Text("Enter OTP") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    modifier = Modifier.fillMaxWidth(),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedTextColor = Color.White, unfocusedTextColor = Color.White,
                        focusedBorderColor = MaxxRed, unfocusedBorderColor = Color.Gray,
                        focusedLabelColor = MaxxRed, unfocusedLabelColor = Color.LightGray,
                        cursorColor = MaxxRed,
                        focusedPlaceholderColor = Color.Gray,
                        unfocusedPlaceholderColor = Color.Gray
                    )
                )
                Spacer(Modifier.height(16.dp))
            }

            Spacer(Modifier.height(12.dp))
            Text("TV keypad (use D-pad + OK):", color = Color.White.copy(alpha = 0.7f), fontSize = 12.sp)
            Spacer(Modifier.height(8.dp))
            val digits = listOf("1","2","3","4","5","6","7","8","9","0","⌫")
            digits.chunked(4).forEach { row ->
              Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                row.forEach { d ->
                    Button(
                        onClick = {
                            if (d == "⌫") {
                                if (state.otpSent) vm.onOtpChange(state.otp.dropLast(1)) else vm.onPhoneChange(state.phone.dropLast(1))
                            } else {
                                if (state.otpSent) vm.onOtpChange(state.otp + d) else vm.onPhoneChange(state.phone + d)
                            }
                        },
                        colors = ButtonDefaults.colors(containerColor = Color(0xFF2A2A30), contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
                    ) { Text(d) }
                }
            }
            }
            Spacer(Modifier.height(8.dp))
            if (state.otpSent) {
                Text("Entering OTP. Use Edit number to change the phone number.", color = Color.White.copy(alpha = 0.6f), fontSize = 12.sp)
            }

            Row(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                Button(
                    onClick = { if (state.otpSent) vm.verifyOtp() else vm.sendOtp() },
                    enabled = !state.loading,
                    colors = ButtonDefaults.colors(containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
                ) {
                    Text(if (state.otpSent) "Verify OTP" else "Send OTP")
                }
                if (state.otpSent) {
                    Button(
                        onClick = { vm.sendOtp() },
                        enabled = !state.loading,
                        colors = ButtonDefaults.colors(containerColor = MaxxSurface, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
                    ) { Text("Resend OTP") }
                    Button(
                        onClick = { vm.editPhone() },
                        enabled = !state.loading,
                        colors = ButtonDefaults.colors(containerColor = MaxxSurface, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
                    ) { Text("Edit number") }
                }
            }

            state.message?.let { Spacer(Modifier.height(12.dp)); Text(it, color = Color(0xFF8BC34A)) }
            state.error?.let { Spacer(Modifier.height(12.dp)); Text(it, color = Color(0xFFFF6B6B)) }
            if (state.loading) { Spacer(Modifier.height(12.dp)); Text("Please wait...", color = Color.White.copy(alpha = 0.8f)) }
        }

        // QR login panel
        Column(
            modifier = Modifier.weight(1f).verticalScroll(rememberScrollState()).background(MaxxSurface, RoundedCornerShape(16.dp)).padding(20.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text("Link with your phone", color = Color.White, fontSize = 24.sp, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.height(16.dp))
            val qr = state.qrCode
            if (qr != null) {
                val bmp = remember(qr) { qrBitmap("${BuildConfig.WEB_BASE_URL}tvactivate?code=$qr") }
                if (bmp != null) {
                    Image(bitmap = bmp.asImageBitmap(), contentDescription = "QR code", modifier = Modifier.size(176.dp).background(Color.White, RoundedCornerShape(8.dp)).padding(8.dp))
                }
                Spacer(Modifier.height(12.dp))
                Text("Code: $qr", color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.Bold)
            } else {
                Box(modifier = Modifier.size(176.dp).background(Color.Black, RoundedCornerShape(8.dp)), contentAlignment = Alignment.Center) {
                    Text("QR", color = Color.Gray, fontSize = 24.sp)
                }
            }
            Spacer(Modifier.height(16.dp))
            Button(
                onClick = { vm.startQrLogin() },
                enabled = !state.loading && !state.qrLoading,
                colors = ButtonDefaults.colors(containerColor = MaxxRed, contentColor = Color.White, focusedContainerColor = Color.White, focusedContentColor = Color.Black)
            ) { Text(if (qr == null) "Generate QR Code" else "Refresh QR Code") }
            Spacer(Modifier.height(12.dp))
            Text("On the mobile app: My Space → Signed-in devices → Link a TV. Or scan using your phone camera.", color = Color.White.copy(alpha = 0.75f), fontSize = 13.sp)
            Spacer(Modifier.height(8.dp))
            Text(state.qrStatus ?: "Open MaxxPixels on your phone, go to My Space → Signed-in devices → Link a TV.", color = Color.White.copy(alpha = 0.8f), fontSize = 14.sp)

        }
    }
}

private fun qrBitmap(content: String): Bitmap? = runCatching {
    val matrix = QRCodeWriter().encode(content, BarcodeFormat.QR_CODE, 512, 512)
    val bmp = Bitmap.createBitmap(matrix.width, matrix.height, Bitmap.Config.RGB_565)
    for (x in 0 until matrix.width) for (y in 0 until matrix.height) bmp.setPixel(x, y, if (matrix[x, y]) android.graphics.Color.BLACK else android.graphics.Color.WHITE)
    bmp
}.getOrNull()
