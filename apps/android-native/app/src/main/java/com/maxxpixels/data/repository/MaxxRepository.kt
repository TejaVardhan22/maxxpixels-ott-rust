package com.maxxpixels.data.repository

import android.os.Build
import com.maxxpixels.BuildConfig
import com.maxxpixels.data.local.SessionManager
import com.maxxpixels.data.model.BrandIdentity
import com.maxxpixels.data.model.CatalogItem
import com.maxxpixels.data.model.CoinOrderData
import com.maxxpixels.data.model.CoinPackItem
import com.maxxpixels.data.model.ContentTypeItem
import com.maxxpixels.data.model.CreatedOrder
import com.maxxpixels.data.model.EpisodeItem
import com.maxxpixels.data.model.GamerProfile
import com.maxxpixels.data.model.HomeSection
import com.maxxpixels.data.model.JsonParsers
import com.maxxpixels.data.model.MaintenanceStatus
import com.maxxpixels.data.model.MediaUrlNormalizer
import com.maxxpixels.data.model.NotificationEntry
import com.maxxpixels.data.model.PlaybackAuth
import com.maxxpixels.data.model.PortalBannerItem
import com.maxxpixels.data.model.SubscriptionPlan
import com.maxxpixels.data.model.UserSession
import com.maxxpixels.data.network.MaxxApiService
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.toRequestBody
import retrofit2.HttpException
import java.io.IOException
import java.util.concurrent.ConcurrentHashMap

sealed class ApiResult<out T> {
    data class Success<T>(val data: T, val fromCache: Boolean = false) : ApiResult<T>()
    data class Error(
        val message: String,
        val isDisconnected: Boolean = false,
        val code: String = "",
        val deviceReplacementToken: String = "",
        val devices: List<com.maxxpixels.data.model.DeviceItem> = emptyList()
    ) : ApiResult<Nothing>()
}

class MaxxRepository(
    private val api: MaxxApiService,
    val sessionManager: SessionManager
) {
    private data class CacheEntry<T>(val value: T, val cachedAtMs: Long = System.currentTimeMillis())
    private val cacheTtlMs = 90_000L
    private val homeCache = ConcurrentHashMap<String, CacheEntry<HomeData>>()
    private val detailCache = ConcurrentHashMap<Long, CacheEntry<CatalogItem>>()
    private var trendingCache: CacheEntry<List<CatalogItem>>? = null
    private var watchlistCache: CacheEntry<List<CatalogItem>>? = null
    private var plansCache: CacheEntry<List<SubscriptionPlan>>? = null
    private var portalBannersCache: CacheEntry<List<PortalBannerItem>>? = null

    private fun <T> CacheEntry<T>?.validOrNull(): T? =
        if (this != null && (System.currentTimeMillis() - cachedAtMs) < cacheTtlMs) value else null

    fun clearMemoryCaches() {
        homeCache.clear()
        detailCache.clear()
        trendingCache = null
        watchlistCache = null
        plansCache = null
        portalBannersCache = null
    }
    private fun extractError(e: Throwable): ApiResult.Error {
        if (e is IOException) {
            return ApiResult.Error("No internet connection. Please check your network and try again.", isDisconnected = true)
        }
        if (e is HttpException) {
            val raw = runCatching { e.response()?.errorBody()?.string() }.getOrNull().orEmpty()
            val errObj = runCatching {
                com.maxxpixels.data.network.ApiClientFactory.json.parseToJsonElement(raw) as? JsonObject
            }.getOrNull()
            val parsedMsg = JsonParsers.str(errObj, "message", "error")
            val code = JsonParsers.str(errObj, "code")
            val token = JsonParsers.str(errObj, "deviceReplacementToken")
            val devices = parseErrorDevices(errObj)
            val msg = parsedMsg.ifBlank {
                when (e.code()) {
                    401 -> "Session expired. Please sign in again."
                    403 -> if (code == "DEVICE_LIMIT_REACHED") {
                        "Device limit reached. Please log out a signed-in device to continue."
                    } else "Active subscription required."
                    404 -> "Requested resource was not found."
                    409 -> "Account already exists."
                    in 500..599 -> "Server is temporarily unreachable. Please try again."
                    else -> "Request failed (${e.code()})."
                }
            }
            return ApiResult.Error(
                message = msg,
                isDisconnected = e.code() >= 500,
                code = code,
                deviceReplacementToken = token,
                devices = devices
            )
        }
        return ApiResult.Error(e.message ?: "Something went wrong.")
    }

    private fun checkEnvelopeError(res: kotlinx.serialization.json.JsonElement): String? {
        val root = res as? JsonObject ?: return null
        val successVal = root["success"]
        val isExplicitFalse = successVal != null && !JsonParsers.bool(root, "success")
        val statusCode = JsonParsers.int(root, "status")
        if (isExplicitFalse || statusCode >= 400) {
            return JsonParsers.str(root, "message", "error").ifBlank { "Request failed ($statusCode)." }
        }
        return null
    }

    data class MobileAdSettings(val bannerId: String?, val interstitialId: String?, val testMode: Boolean)
    private var mobileAdSettingsCache: CacheEntry<MobileAdSettings>? = null
    private val adSettingsMutex = kotlinx.coroutines.sync.Mutex()

    suspend fun getMobileAdSettings(): MobileAdSettings = adSettingsMutex.withLock {
        mobileAdSettingsCache.validOrNull()?.let { return@withLock it }
        val result = try {
            val obj = JsonParsers.unwrapObject(api.getSettings()) ?: return@withLock MobileAdSettings(null, null, false)
            fun setting(key: String) = JsonParsers.str(obj, key, key.uppercase())
            fun enabled(key: String) = setting(key).lowercase() !in listOf("false", "0", "off", "no")
            val test = com.maxxpixels.BuildConfig.DEBUG || setting("admob_test_mode").lowercase() in listOf("true", "1")
            val prodBanner = "ca-app-pub-2191993313473081/9642555174"
            val prodInterstitial = "ca-app-pub-2191993313473081/2987672632"
            val legacyPartner = "ca-app-pub-2191993313473081/7343539365"
            val legacyBanner = "ca-app-pub-2191993313473081/8776873716"
            fun unit(key: String, fallback: String, testId: String, excluded: Set<String>): String {
                if (test) return testId
                val configured = setting(key)
                return configured.takeIf {
                    it.matches(Regex("ca-app-pub-[0-9]{16}/[0-9]{10}")) &&
                        !it.startsWith("ca-app-pub-3940256099942544/") && it !in excluded
                } ?: fallback
            }
            val adsEnabled = enabled("admob_enabled")
            val banner = if (adsEnabled && enabled("admob_banner_enabled"))
                unit("admob_banner_id", prodBanner, "ca-app-pub-3940256099942544/9214589741", setOf(legacyPartner, prodInterstitial)) else null
            val interstitial = if (adsEnabled && enabled("admob_interstitial_enabled"))
                unit("admob_interstitial_id", prodInterstitial, "ca-app-pub-3940256099942544/1033173712",
                    setOf(prodBanner, legacyBanner, legacyPartner, banner.orEmpty())) else null
            MobileAdSettings(banner, interstitial, test)
        } catch (e: CancellationException) { throw e } catch (_: Exception) { MobileAdSettings(null, null, false) }
        mobileAdSettingsCache = CacheEntry(result)
        result
    }

    fun reportMobileAdImpression(placement: String, format: String) {
        playbackSyncScope.launch {
            runCatching { api.reportAdEvent(buildJsonObject {
                put("provider_code", "admob")
                put("event_type", "IMPRESSION")
                put("metadata", buildJsonObject { put("placement", placement); put("format", format); put("platform", "ANDROID") })
            }) }
        }
    }

    // ── Branding & Settings ─────────────────────────────────────────────────
    suspend fun syncBranding(): BrandIdentity {
        return try {
            val res = api.getSettings()
            val obj = JsonParsers.unwrapObject(res)
            if (obj != null) {
                val name = JsonParsers.str(obj, "APP_NAME", "app_name", "appName", "platform_name").ifBlank { "MaxxPixels" }
                val shortName = JsonParsers.str(obj, "APP_SHORT_NAME", "app_short_name", "appShortName").ifBlank { name }
                val logo = MediaUrlNormalizer.normalize(
                    JsonParsers.str(obj, "APP_LOGO_URL", "dark_logo_url", "darkLogoUrl", "logo_url", "logoUrl", "app_logo")
                )
                val desc = JsonParsers.str(obj, "APP_TAGLINE", "seo_description", "app_description")
                    .ifBlank { "Stream Movies, Short Films & Web Series" }
                val brand = BrandIdentity(name, shortName, logo, desc)
                sessionManager.saveBrand(brand)
                brand
            } else {
                sessionManager.brand.value
            }
        } catch (_: Exception) {
            sessionManager.brand.value
        }
    }

    // ── Auth ────────────────────────────────────────────────────────────────
    suspend fun sendPhoneOtp(
        phone: String,
        isRegister: Boolean = false,
        isResend: Boolean = false,
        agentCode: String? = null
    ): ApiResult<String> {
        return try {
            val clean = phone.trim().let { if (it.startsWith("+")) it else "+91${it.filter(Char::isDigit)}" }
            val body = buildJsonObject {
                put("identifier", clean)
                put("phone", clean)
                put("mode", if (isRegister) "register" else "login")
                put("isRegister", isRegister)
                if (!agentCode.isNullOrBlank()) put("agentCode", agentCode.trim().uppercase())
            }
            val res = if (isResend) api.resendOtp(body) else api.sendOtp(body)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res)
            ApiResult.Success(JsonParsers.str(obj, "message").ifBlank { "OTP sent to $clean" })
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun verifyPhoneOtp(
        phone: String,
        otp: String,
        isRegister: Boolean = false,
        firstName: String? = null,
        lastName: String? = null,
        email: String? = null,
        agentCode: String? = null
    ): ApiResult<UserSession> {
        return try {
            val clean = phone.trim().let { if (it.startsWith("+")) it else "+91${it.filter(Char::isDigit)}" }
            val fullName = listOfNotNull(firstName?.trim(), lastName?.trim())
                .filter { it.isNotBlank() }
                .joinToString(" ")
            val body = buildJsonObject {
                put("identifier", clean)
                put("phone", clean)
                put("mobile_number", clean)
                put("otp", otp.trim())
                put("code", otp.trim())
                put("mode", if (isRegister) "register" else "login")
                put("isRegister", isRegister)
                putDeviceMetadata(this)
                if (fullName.isNotBlank()) {
                    put("fullName", fullName)
                    put("full_name", fullName)
                    put("name", fullName)
                }
                if (!firstName.isNullOrBlank()) put("firstName", firstName.trim())
                if (!lastName.isNullOrBlank()) put("lastName", lastName.trim())
                if (!email.isNullOrBlank()) put("email", email.trim())
                if (!agentCode.isNullOrBlank()) put("agentCode", agentCode.trim().uppercase())
            }
            val res = api.verifyOtp(body)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res) ?: return ApiResult.Error("Invalid verification response.")
            val user = JsonParsers.parseUser(obj)
            if (!user.isLoggedIn) return ApiResult.Error("Could not establish session. Please try again.")
            sessionManager.saveSession(user)
            // Enrich this device's name/metadata so it shows correctly in
            // Profile > Devices. Non-fatal if it fails.
            registerCurrentDevice()
            ApiResult.Success(user)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    /**
     * Authoritative subscription sync with network-disconnect demotion guard:
     * never revokes a locally verified VIP subscription if the server is offline.
     */
    suspend fun syncSubscription(): Boolean {
        val current = sessionManager.session.value ?: return false
        return try {
            val res = api.getMySubscription()
            val obj = JsonParsers.unwrapObject(res)
            if (obj != null) {
                val subStatus = JsonParsers.str(obj, "status")
                val active = JsonParsers.int(obj, "is_buy", "isBuy") == 1 ||
                    JsonParsers.bool(obj, "isSubscribed", "is_subscribed") ||
                    subStatus.equals("ACTIVE", true) ||
                    subStatus.equals("TRIALING", true) ||
                    subStatus.equals("AUTHENTICATED", true)
                val pkg = JsonParsers.str(obj, "package_name", "packageName", "planName", "plan_name")
                    .ifBlank { if (active) "VIP Membership" else "Free" }
                val exp = JsonParsers.str(obj, "expiryDate", "expiry_date", "endDate", "end_date")
                sessionManager.updateSubscription(if (active) 1 else 0, pkg, exp)
                active
            } else {
                current.hasActiveSubscription
            }
        } catch (_: Exception) {
            current.hasActiveSubscription
        }
    }

    suspend fun logout() {
        val refresh = sessionManager.getRefreshToken()
        if (!refresh.isNullOrBlank()) {
            runCatching { api.logout(buildJsonObject { put("refreshToken", refresh) }) }
        }
        sessionManager.clearSession()
    }

    suspend fun registerDeviceToken(
        fcmToken: String,
        platform: String,
        deviceId: String
    ): ApiResult<Boolean> {
        return try {
            val res = api.registerDeviceToken(buildJsonObject {
                put("fcmToken", fcmToken)
                put("platform", platform)
                put("deviceId", deviceId)
            })
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            ApiResult.Success(true)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    // ── Home Catalog (Cache-First Offline Resilience) ───────────────────────
    data class HomeData(
        val banners: List<CatalogItem>,
        val sections: List<HomeSection>,
        val contentTypes: List<ContentTypeItem>,
        val continueWatching: List<CatalogItem>,
        val fromCache: Boolean = false
    )

    // ── Devices ────────────────────────────────────────────────────────────
    private fun deviceMetadata(): Map<String, String> {
        val brand = Build.BRAND?.trim().orEmpty()
        val model = Build.MODEL?.trim().orEmpty()
        val deviceName = when {
            brand.isBlank() -> model
            model.isBlank() -> brand
            model.lowercase().startsWith(brand.lowercase()) -> model
            else -> "$brand $model"
        }.trim()
        val fingerprint = Build.FINGERPRINT?.lowercase().orEmpty()
        val isEmulator = fingerprint.startsWith("generic") ||
            fingerprint.startsWith("unknown") ||
            Build.MODEL?.contains("emulator", true) == true ||
            Build.MODEL?.contains("google_sdk", true) == true ||
            Build.MANUFACTURER?.contains("Genymotion", true) == true ||
            Build.HARDWARE?.contains("goldfish", true) == true ||
            Build.HARDWARE?.contains("ranchu", true) == true
        return linkedMapOf(
            "deviceId" to sessionManager.getOrCreateDeviceId(),
            "device_id" to sessionManager.getOrCreateDeviceId(),
            "deviceName" to deviceName.ifBlank { "Android Mobile" },
            "device_name" to deviceName.ifBlank { "Android Mobile" },
            "deviceBrand" to brand,
            "device_brand" to brand,
            "deviceModel" to model,
            "device_model" to model,
            "deviceType" to "ANDROID",
            "device_type" to "ANDROID",
            "platform" to "ANDROID",
            "osName" to "Android",
            "os_name" to "Android",
            "osVersion" to Build.VERSION.RELEASE.orEmpty(),
            "os_version" to Build.VERSION.RELEASE.orEmpty(),
            "appVersion" to BuildConfig.VERSION_NAME,
            "app_version" to BuildConfig.VERSION_NAME,
            "appBuild" to BuildConfig.VERSION_CODE.toString(),
            "app_build" to BuildConfig.VERSION_CODE.toString(),
            "appSource" to "MOBILE_ANDROID",
            "app_source" to "MOBILE_ANDROID",
            "userAgent" to (System.getProperty("http.agent") ?: ""),
            "user_agent" to (System.getProperty("http.agent") ?: ""),
            "isEmulator" to isEmulator.toString(),
            "is_emulator" to isEmulator.toString()
        )
    }

    private fun putDeviceMetadata(builder: kotlinx.serialization.json.JsonObjectBuilder) {
        deviceMetadata().forEach { (key, value) -> builder.put(key, value) }
    }

    /**
     * Registers/refreshes this device after login so it appears in the
     * signed-in devices list. Non-fatal: never blocks login on failure
     * (e.g. device limit — the OTP verify itself already handled that).
     */
    suspend fun registerCurrentDevice() {
        if (sessionManager.getAuthToken().isNullOrBlank()) return
        runCatching {
            api.registerDevice(buildJsonObject { putDeviceMetadata(this) })
        }
    }

    private fun parseDevice(obj: JsonObject, currentId: String): com.maxxpixels.data.model.DeviceItem? {
        val id = JsonParsers.str(obj, "deviceId", "device_id", "id", "deviceID")
        if (id.isBlank()) return null
        val hasActive = obj.containsKey("isActive") || obj.containsKey("is_active") ||
            obj.containsKey("active")
        val isActive = if (hasActive) JsonParsers.bool(obj, "isActive", "is_active", "active") else true
        return com.maxxpixels.data.model.DeviceItem(
            deviceId = id,
            deviceName = JsonParsers.str(obj, "deviceName", "device_name", "name"),
            deviceModel = JsonParsers.str(obj, "deviceModel", "device_model", "model"),
            deviceBrand = JsonParsers.str(obj, "deviceBrand", "device_brand", "brand"),
            deviceType = JsonParsers.str(obj, "deviceType", "device_type"),
            platform = JsonParsers.str(obj, "platform", "os"),
            osName = JsonParsers.str(obj, "osName", "os_name"),
            osVersion = JsonParsers.str(obj, "osVersion", "os_version"),
            appVersion = JsonParsers.str(obj, "appVersion", "app_version"),
            lastActiveAt = JsonParsers.str(obj, "lastActiveAt", "last_active_at", "updatedAt", "updated_at", "createdAt", "created_at"),
            isActive = isActive,
            isCurrent = id == currentId
        )
    }

    private fun parseErrorDevices(errObj: JsonObject?): List<com.maxxpixels.data.model.DeviceItem> {
        val arr = (errObj?.get("devices") as? JsonArray)
            ?: (errObj?.get("data") as? JsonObject)?.get("devices") as? JsonArray
            ?: return emptyList()
        val currentId = sessionManager.getOrCreateDeviceId()
        return arr.mapNotNull { (it as? JsonObject)?.let { obj -> parseDevice(obj, currentId) } }
    }

    suspend fun linkTv(rawCode: String): ApiResult<Unit> {
        val code = rawCode.uppercase().filter { it in 'A'..'Z' || it in '0'..'9' }
        if (!code.matches(Regex("[A-HJ-NP-Z2-9]{6}"))) return ApiResult.Error("Enter the six-character code displayed on your TV.")
        return try {
            val response = api.activateTv(buildJsonObject { put("code", code) })
            checkEnvelopeError(response)?.let { return ApiResult.Error(it) }
            ApiResult.Success(Unit)
        } catch (e: Throwable) { extractError(e) }
    }

    suspend fun getDevices(): ApiResult<List<com.maxxpixels.data.model.DeviceItem>> {
        return try {
            // Ensure this device is registered so it shows in the list even
            // for sessions restored from before device registration existed.
            registerCurrentDevice()
            val res = api.getDevices()
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val currentId = sessionManager.getOrCreateDeviceId()
            val deviceObjs: List<JsonObject> =
                ((res as? JsonObject)?.get("devices") as? JsonArray)
                    ?.mapNotNull { it as? JsonObject }
                    ?: JsonParsers.unwrapArray(res)
            val items = deviceObjs.mapNotNull { parseDevice(it, currentId) }
                .filter { it.isActive }
            // Current device first; backend order (last active desc) otherwise.
            val sorted = items.filter { it.isCurrent } + items.filterNot { it.isCurrent }
            ApiResult.Success(sorted)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun logoutDevice(deviceId: String): ApiResult<Unit> {
        return try {
            val res = api.deleteDevice(deviceId)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            ApiResult.Success(Unit)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun logoutOtherDevices(): ApiResult<Unit> {
        return try {
            val body = buildJsonObject {
                put("currentDeviceId", sessionManager.getOrCreateDeviceId())
                put("currentDeviceID", sessionManager.getOrCreateDeviceId())
                put("deviceId", sessionManager.getOrCreateDeviceId())
            }
            val res = api.logoutOtherDevices(body)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            ApiResult.Success(Unit)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    /**
     * Signs out [deviceId]. When it is this device, also clears the local
     * session; callers should then navigate back to the login screen.
     */
    suspend fun signOutDevice(deviceId: String, isCurrent: Boolean): ApiResult<Unit> {
        val res = logoutDevice(deviceId)
        if (res is ApiResult.Success && isCurrent) {
            logout()
        }
        return res
    }

    suspend fun replaceLoginDevice(
        deviceReplacementToken: String,
        replaceDeviceId: String
    ): ApiResult<UserSession> {
        return try {
            val body = buildJsonObject {
                put("deviceReplacementToken", deviceReplacementToken)
                put("replaceDeviceId", replaceDeviceId)
                putDeviceMetadata(this)
            }
            val res = api.verifyOtp(body)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res) ?: return ApiResult.Error("Invalid verification response.")
            val user = JsonParsers.parseUser(obj)
            if (!user.isLoggedIn) return ApiResult.Error("Could not establish session. Please try again.")
            sessionManager.saveSession(user)
            registerCurrentDevice()
            ApiResult.Success(user)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    fun isKannadaItem(item: CatalogItem): Boolean {
        val l = item.language.trim().lowercase()
        return l == "kannada" || l == "kn" || l.startsWith("kannada")
    }

    fun matchesLanguagePortal(item: CatalogItem, portalLang: String?): Boolean {
        val norm = portalLang?.trim()?.lowercase().orEmpty()
        if (norm.isBlank()) return true
        return when (norm) {
            "kannada", "kn" -> isKannadaItem(item)
            "non-kannada", "all-indian", "all_indian" -> item.language.isNotBlank() && !isKannadaItem(item)
            else -> item.language.trim().lowercase() == norm
        }
    }

    suspend fun loadHomeCatalog(typeId: Int = 0, language: String? = null, forceRefresh: Boolean = false): ApiResult<HomeData> {
        val cacheKey = "${typeId}_all"
        if (!forceRefresh) {
            homeCache[cacheKey].validOrNull()?.let { return ApiResult.Success(it) }
        }
        return try {
            // Unified OTT: load ALL content regardless of language (no Kannada / All-Indian split)
            val (bannerRes, sectionRes, typesRes, cwRes) = coroutineScope {
                val b = async { runCatching { api.getBanners("MOBILE", typeId.takeIf { it > 0 }, null) }.getOrNull() }
                val s = async { api.getSections(typeId.takeIf { it > 0 }, null) }
                val t = async { runCatching { api.getContentTypes() }.getOrNull() }
                val c = async {
                    if (sessionManager.getAuthToken() != null) {
                        runCatching { api.getContinueWatching() }.getOrNull()
                    } else null
                }
                listOf(b.await(), s.await(), t.await(), c.await())
            }

            val banners = JsonParsers.unwrapArray(bannerRes)
                .map(JsonParsers::parseCatalogItem)

            val progress = JsonParsers.unwrapArray(cwRes)
                .map(JsonParsers::parseCatalogItem)
                .distinctBy { it.id }
            val subscriber = sessionManager.session.value?.hasActiveSubscription == true
            val heroItems = mutableListOf<CatalogItem>()
            var emittedHistory = false
            val cmsSections = JsonParsers.unwrapArray(sectionRes).mapNotNull { secObj ->
                val id = JsonParsers.long(secObj, "id")
                val title = JsonParsers.str(secObj, "title", "name").trim()
                val kind = JsonParsers.str(secObj, "sectionType", "section_type", "type").uppercase()
                val audience = JsonParsers.str(secObj, "targetAudience", "target_audience").uppercase()
                if (id <= 0 || title.isBlank() || kind == "LIVE_TV") return@mapNotNull null
                if (audience == "SUBSCRIBERS_ONLY" && !subscriber || audience == "FREE_TIER" && subscriber) return@mapNotNull null
                if (listOf("active", "isActive", "is_active").any { it in secObj && !JsonParsers.bool(secObj, it) }) return@mapNotNull null
                val resume = kind == "CONTINUE_WATCHING"
                val rows = if (resume) progress else (secObj["items"] as? JsonArray ?: secObj["data"] as? JsonArray)
                    ?.mapNotNull { it as? JsonObject }
                    ?.map(JsonParsers::parseCatalogItem)
                    .orEmpty()
                val items = rows.filter { typeId == 0 || it.typeId == typeId || it.videoType == typeId }
                if (items.isEmpty()) return@mapNotNull null
                if (resume) {
                    if (emittedHistory) return@mapNotNull null
                    emittedHistory = true
                }
                if (kind == "HERO_BANNER") {
                    heroItems.addAll(items)
                    return@mapNotNull null
                }
                val layout = JsonParsers.str(secObj, "layout", "screenLayout", "screen_layout").lowercase()
                val sectionTypeId = JsonParsers.int(secObj, "contentTypeId", "content_type_id", "typeId", "type_id")
                    .takeIf { it > 0 }
                    ?: items.firstOrNull()?.typeId?.takeIf { it > 0 }
                    ?: 0
                val sectionCategoryId = JsonParsers.int(secObj, "categoryId", "category_id")
                HomeSection(
                    id = id,
                    title = if (resume) "Continue Watching" else title,
                    isLandscape = layout == "landscape" || layout == "horizontal",
                    items = if (kind == "TOP_10") items.take(10) else items,
                    isResume = resume,
                    typeId = sectionTypeId,
                    categoryId = sectionCategoryId
                )
            }

            val types = JsonParsers.unwrapArray(typesRes).mapNotNull { t ->
                val title = JsonParsers.str(t, "title", "name")
                val slug = JsonParsers.str(t, "slug").ifBlank { title.lowercase() }
                if (title.isBlank()) null else ContentTypeItem(
                    id = JsonParsers.int(t, "id").let { if (it > 0) it else 1 },
                    slug = slug,
                    title = title
                )
            }.ifEmpty {
                listOf(
                    ContentTypeItem(1, "movie", "Movies"),
                    ContentTypeItem(6, "series", "Web Series"),
                    ContentTypeItem(3, "short_film", "Short Films"),
                    ContentTypeItem(4, "microdrama", "Micro-Drama"),
                    ContentTypeItem(2, "album", "Songs"),
                    ContentTypeItem(5, "podcast", "Podcasts")
                )
            }

            val effectiveBanners = banners.ifEmpty {
                heroItems.ifEmpty { cmsSections.filterNot { it.isResume }.flatMap { it.items } }
                    .distinctBy { it.id }.take(6)
            }
            sessionManager.saveCachedHome(effectiveBanners, cmsSections.filterNot { it.isResume })
            val cw = cmsSections.firstOrNull { it.isResume }?.items.orEmpty()
            val resultData = HomeData(effectiveBanners, cmsSections, types, cw, fromCache = false)
            homeCache[cacheKey] = CacheEntry(resultData)
            ApiResult.Success(resultData)
        } catch (e: Throwable) {
            val cachedBanners = sessionManager.loadCachedBanners()
            val cachedSections = sessionManager.loadCachedSections()
            if (cachedSections.isNotEmpty()) {
                ApiResult.Success(
                    HomeData(
                        banners = cachedBanners,
                        sections = cachedSections,
                        contentTypes = listOf(
                            ContentTypeItem(1, "movie", "Movies"),
                            ContentTypeItem(6, "series", "Web Series"),
                            ContentTypeItem(3, "short_film", "Short Films"),
                            ContentTypeItem(4, "microdrama", "Micro-Drama")
                        ),
                        continueWatching = emptyList(),
                        fromCache = true
                    ),
                    fromCache = true
                )
            } else {
                extractError(e)
            }
        }
    }

    // ── Content Details, Search, Episodes & Watchlist ───────────────────────
    suspend fun getContentDetail(id: Long, forceRefresh: Boolean = false): ApiResult<CatalogItem> {
        if (!forceRefresh) {
            detailCache[id].validOrNull()?.let { return ApiResult.Success(it) }
        }
        return try {
            val res = api.getContentDetail(id.toString())
            val obj = JsonParsers.unwrapObject(res) ?: return ApiResult.Error("Title not found.")
            val item = JsonParsers.parseCatalogItem(obj)
            detailCache[id] = CacheEntry(item)
            recordEvent(item.id, item.title, "CONTENT_VIEW", "VIEW")
            ApiResult.Success(item)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun getSeasonEpisodes(seasonId: Long): List<EpisodeItem> {
        return runCatching {
            val res = api.getSeasonEpisodes(seasonId)
            JsonParsers.unwrapArray(res).mapIndexed { idx, ep ->
                val durSec = JsonParsers.int(ep, "durationSeconds", "duration_seconds", "video_duration")
                EpisodeItem(
                    id = JsonParsers.long(ep, "id"),
                    name = JsonParsers.str(ep, "name", "title").ifBlank { "Episode ${idx + 1}" },
                    description = JsonParsers.str(ep, "description", "synopsis"),
                    thumbnailUrl = MediaUrlNormalizer.normalize(
                        JsonParsers.str(ep, "landscape", "thumbnail", "image", "imageUrl")
                    ),
                    durationLabel = JsonParsers.formatDuration(durSec),
                    isPremium = JsonParsers.bool(ep, "is_premium", "isPremium"),
                    episodeNumber = JsonParsers.int(ep, "episodeNumber", "episode_number").let { if (it > 0) it else idx + 1 }
                )
            }
        }.getOrDefault(emptyList())
    }

    suspend fun search(query: String): ApiResult<List<CatalogItem>> {
        return try {
            val res = api.search(query.trim())
            ApiResult.Success(JsonParsers.unwrapArray(res).map(JsonParsers::parseCatalogItem))
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun getTrending(): List<CatalogItem> {
        trendingCache.validOrNull()?.let { return it }
        val fresh = runCatching { JsonParsers.unwrapArray(api.getTrending()).map(JsonParsers::parseCatalogItem) }.getOrDefault(emptyList())
        if (fresh.isNotEmpty()) trendingCache = CacheEntry(fresh)
        return fresh
    }

    suspend fun getWatchlist(forceRefresh: Boolean = false): List<CatalogItem> {
        if (!forceRefresh) {
            watchlistCache.validOrNull()?.let { return it }
        }
        val fresh = runCatching { JsonParsers.unwrapArray(api.getWatchlist()).map(JsonParsers::parseCatalogItem) }.getOrDefault(emptyList())
        watchlistCache = CacheEntry(fresh)
        return fresh
    }

    suspend fun toggleWatchlist(contentId: Long, title: String, add: Boolean): Boolean {
        return try {
            if (add) {
                api.addToWatchlist(contentId, buildJsonObject {
                    put("contentId", contentId)
                    put("content_id", contentId)
                })
                recordEvent(contentId, title, "WATCHLIST_ADD", "WATCHLIST")
            } else {
                api.removeFromWatchlist(contentId)
            }
            watchlistCache = null
            true
        } catch (_: Exception) {
            false
        }
    }

    suspend fun toggleLike(contentId: Long, title: String) {
        recordEvent(contentId, title, "CONTENT_LIKE", "LIKE")
    }

    suspend fun recordEvent(contentId: Long, title: String, eventType: String, interactionType: String) {
        runCatching {
            api.recordAnalyticsEvent(buildJsonObject {
                put("contentId", contentId)
                put("contentTitle", title)
                put("eventType", eventType)
                put("interactionType", interactionType)
                put("deviceType", "ANDROID")
            })
        }
    }

    suspend fun getNotifications(): List<NotificationEntry> {
        val clearedIds = sessionManager.getClearedNotificationIds()
        return runCatching {
            JsonParsers.unwrapArray(api.getNotifications()).map { n ->
                NotificationEntry(
                    id = JsonParsers.long(n, "id", "notification_id"),
                    title = JsonParsers.str(n, "title", "name").ifBlank { "MaxxPixels" },
                    message = JsonParsers.str(n, "message", "description"),
                    imageUrl = MediaUrlNormalizer.normalize(JsonParsers.str(n, "imageUrl", "image_url", "image")),
                    createdAt = JsonParsers.str(n, "createdAt", "created_at"),
                    isRead = JsonParsers.bool(n, "isRead", "is_read", "read")
                )
            }.filterNot { it.id in clearedIds }
        }.getOrDefault(emptyList())
    }

    suspend fun markNotificationRead(id: Long) {
        runCatching { api.markNotificationRead(id, buildJsonObject {}) }
    }

    suspend fun markAllNotificationsRead() {
        runCatching { api.markAllNotificationsRead(buildJsonObject {}) }
    }

    suspend fun clearNotification(id: Long) {
        sessionManager.markNotificationsCleared(listOf(id))
        runCatching { api.markNotificationRead(id, buildJsonObject {}) }
    }

    suspend fun clearAllNotifications(currentIds: List<Long>) {
        sessionManager.markNotificationsCleared(currentIds)
        runCatching { api.clearAllNotifications() }
        runCatching { api.markAllNotificationsRead(buildJsonObject {}) }
    }

    suspend fun refreshAccountProfile() {
        val userId = sessionManager.session.value?.id ?: return
        try {
            val root = JsonParsers.unwrapObject(api.getProfile()) ?: return
            val remote = JsonParsers.parseUser(root)
            val current = sessionManager.session.value ?: return
            if (current.id != userId || remote.id != userId) return
            // Preserve the latest local auth tokens and subscription state.
            sessionManager.saveSession(current.copy(
                fullName = remote.fullName.ifBlank { current.fullName },
                email = remote.email,
                phoneNumber = remote.phoneNumber.ifBlank { current.phoneNumber },
                avatarUrl = remote.avatarUrl
            ))
        } catch (e: CancellationException) { throw e } catch (_: Exception) { /* Keep the last verified profile offline. */ }
    }

    suspend fun updateProfile(
        fullName: String,
        email: String,
        avatarUrl: String? = null
    ): ApiResult<UserSession> {
        return try {
            val parts = fullName.trim().split(" ", limit = 2)
            val body = buildJsonObject {
                put("fullName", fullName.trim())
                put("full_name", fullName.trim())
                put("name", fullName.trim())
                put("firstName", parts.firstOrNull().orEmpty())
                if (parts.size > 1) put("lastName", parts[1])
                if (email.isNotBlank()) put("email", email.trim())
                if (!avatarUrl.isNullOrBlank()) {
                    put("avatarUrl", avatarUrl.trim())
                    put("avatar_url", avatarUrl.trim())
                }
            }
            api.updateProfile(body)
            val current = sessionManager.session.value
            val updated = (current ?: UserSession()).copy(
                fullName = fullName.trim(),
                email = email.trim(),
                avatarUrl = avatarUrl?.takeIf { it.isNotBlank() }?.let { MediaUrlNormalizer.normalize(it) }
                    ?: current?.avatarUrl.orEmpty()
            )
            sessionManager.saveSession(updated)
            ApiResult.Success(updated)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun uploadAvatar(bytes: ByteArray, fileName: String, mimeType: String): ApiResult<String> {
        return try {
            val mediaType = mimeType.ifBlank { "image/jpeg" }.toMediaTypeOrNull()
            val part = MultipartBody.Part.createFormData(
                name = "file",
                filename = fileName.ifBlank { "avatar.jpg" },
                body = bytes.toRequestBody(mediaType)
            )
            val folderBody = "avatars".toRequestBody("text/plain".toMediaTypeOrNull())
            val res = api.uploadFile(part, folderBody)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res)
            val rawUrl = JsonParsers.str(obj, "url", "fileUrl", "file_url", "avatarUrl")
            if (rawUrl.isBlank()) return ApiResult.Error("Upload succeeded but no image URL returned.")
            val normalized = MediaUrlNormalizer.normalize(rawUrl)
            val current = sessionManager.session.value
            if (current != null) {
                updateProfile(current.fullName, current.email, normalized)
            }
            ApiResult.Success(normalized)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun getLegalPages(): Map<String, String> {
        return runCatching {
            val res = api.getLegalPages()
            val arr = JsonParsers.unwrapArray(res)
            if (arr.isNotEmpty()) {
                arr.associate { obj ->
                    val title = JsonParsers.str(obj, "title", "name", "slug").ifBlank { "Policy" }
                    val content = JsonParsers.str(obj, "content", "body", "description")
                    title to content
                }
            } else {
                val obj = JsonParsers.unwrapObject(res)
                if (obj != null) {
                    buildMap {
                        JsonParsers.str(obj, "terms", "terms_of_use").takeIf { it.isNotBlank() }?.let { put("Terms of Use", it) }
                        JsonParsers.str(obj, "privacy", "privacy_policy").takeIf { it.isNotBlank() }?.let { put("Privacy Policy", it) }
                        JsonParsers.str(obj, "refund", "refund_policy").takeIf { it.isNotBlank() }?.let { put("Refund Policy", it) }
                    }
                } else emptyMap()
            }
        }.getOrDefault(emptyMap())
    }

    suspend fun getRentableContent(): List<CatalogItem> {
        return runCatching {
            val tvodList = runCatching {
                JsonParsers.unwrapArray(api.getTvodProducts()).map(JsonParsers::parseCatalogItem)
            }.getOrDefault(emptyList())
            val home = loadHomeCatalog(typeId = 0, language = "kannada")
            val homeRent = if (home is ApiResult.Success) {
                (home.data.banners + home.data.sections.flatMap { it.items }).filter { it.isRent }
            } else emptyList()
            (tvodList + homeRent).distinctBy { it.id }
        }.getOrDefault(emptyList())
    }

    suspend fun getMyRentals(): List<CatalogItem> {
        return runCatching {
            JsonParsers.unwrapArray(api.getMyTvodPurchases()).map(JsonParsers::parseCatalogItem)
        }.getOrDefault(emptyList())
    }

    /** A Home rail is a curated CMS collection, not a generic content category. */
    suspend fun getBrowseItems(sectionId: Long, typeId: Int, categoryId: Int): ApiResult<List<CatalogItem>> {
        return try {
            val rows = if (sectionId > 0) {
                JsonParsers.unwrapArray(api.getSectionItems(sectionId)).map(JsonParsers::parseCatalogItem)
            } else {
                when (val res = loadHomeCatalog(typeId = typeId)) {
                    is ApiResult.Success -> res.data.banners + res.data.sections.filterNot { it.isResume }.flatMap { it.items }
                    is ApiResult.Error -> return res
                }
            }
            ApiResult.Success(rows.filter { item ->
                item.id > 0 &&
                    (typeId == 0 || item.typeId == typeId || item.videoType == typeId) &&
                    (sectionId > 0 || categoryId == 0 || item.categoryId == categoryId)
            }.distinctBy { it.id })
        } catch (e: CancellationException) { throw e } catch (e: Exception) { extractError(e) }
    }

    suspend fun getCategoryItems(typeId: Int, categoryId: Int = 0, language: String? = null): List<CatalogItem> {
        return runCatching {
            when (val res = loadHomeCatalog(typeId = typeId, language = null)) {
                is ApiResult.Success -> (res.data.banners + res.data.sections.flatMap { it.items })
                    .filter {
                        val typeMatch = typeId == 0 || it.typeId == typeId || it.videoType == typeId
                        val categoryMatch = categoryId == 0 || it.categoryId == categoryId
                        typeMatch && categoryMatch
                    }
                    .distinctBy { it.id }
                is ApiResult.Error -> getTrending()
            }
        }.getOrDefault(emptyList())
    }

    suspend fun getNewAndUpcoming(language: String? = null): List<CatalogItem> {
        return runCatching {
            // Unified OTT: load all new/upcoming content regardless of language
            val kannadaRes = runCatching { api.getContentByLanguage("kannada") }.getOrNull()
            val nonKannadaRes = runCatching { api.getNonKannadaContent() }.getOrNull()
            val poolItems = mutableListOf<CatalogItem>()
            poolItems.addAll(JsonParsers.unwrapArray(kannadaRes).map(JsonParsers::parseCatalogItem))
            poolItems.addAll(JsonParsers.unwrapArray(nonKannadaRes).map(JsonParsers::parseCatalogItem))
            val trendingItems = getTrending()
            (poolItems + trendingItems)
                .distinctBy { it.id }
        }.getOrDefault(emptyList())
    }

    // ── Subscriptions, Coupons & Razorpay Checkout ──────────────────────────
    suspend fun getPlans(): ApiResult<List<SubscriptionPlan>> {
        return try {
            val res = api.getPlans()
            ApiResult.Success(JsonParsers.unwrapArray(res).map(JsonParsers::parsePlan))
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun validateCoupon(code: String, amountInRupees: Double, planId: Long): ApiResult<Double> {
        return try {
            val res = api.validateCoupon(code.trim().uppercase(), amountInRupees, planId)
            val obj = JsonParsers.unwrapObject(res)
            val discount = JsonParsers.double(obj, "discountAmount", "discount_amount")
            ApiResult.Success(discount)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun createSubscriptionOrder(plan: SubscriptionPlan, couponCode: String?): ApiResult<CreatedOrder> {
        return try {
            val user = sessionManager.session.value
            val body = buildJsonObject {
                put("planId", plan.id)
                put("plan_id", plan.id)
                put("package_id", plan.id)
                put("provider", "RAZORPAY")
                put("gateway", "RAZORPAY")
                if (user != null) {
                    put("userId", user.id)
                    put("email", user.email)
                    put("phone", user.phoneNumber)
                    put("full_name", user.fullName)
                }
                if (!couponCode.isNullOrBlank()) {
                    put("couponCode", couponCode.trim().uppercase())
                    put("coupon_code", couponCode.trim().uppercase())
                }
            }
            val res = api.createOrder(body)
            val obj = JsonParsers.unwrapObject(res) ?: return ApiResult.Error("Unable to create payment order.")
            val orderId = JsonParsers.str(obj, "gatewayOrderId", "razorpayOrderId", "orderId", "order_id", "id")
            val keyId = JsonParsers.str(obj, "keyId", "key_id", "key", "razorpay_key")
            val amountPaise = JsonParsers.long(obj, "amount")
            val isFree = JsonParsers.bool(obj, "isFree") || amountPaise <= 0L ||
                JsonParsers.str(obj, "status").equals("SUCCESS", true)
            if (isFree) {
                sessionManager.updateSubscription(1, plan.name)
            }
            ApiResult.Success(
                CreatedOrder(
                    orderId = orderId,
                    gatewayOrderId = orderId.takeIf { it.startsWith("order_") },
                    keyId = keyId,
                    amountPaise = amountPaise,
                    currency = JsonParsers.str(obj, "currency").ifBlank { "INR" },
                    isFree = isFree,
                    status = JsonParsers.str(obj, "status").ifBlank { "CREATED" }
                )
            )
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun verifyPayment(
        orderId: String,
        paymentId: String,
        signature: String,
        planName: String
    ): ApiResult<Boolean> {
        return try {
            val body = buildJsonObject {
                put("order_id", orderId)
                put("orderId", orderId)
                put("razorpay_order_id", orderId)
                put("razorpay_payment_id", paymentId)
                put("paymentId", paymentId)
                put("razorpay_signature", signature)
                put("signature", signature)
            }
            api.verifyPayment(body)
            sessionManager.updateSubscription(1, planName)
            ApiResult.Success(true)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun createTvodOrder(
        contentId: Long,
        priceInr: Double,
        purchaseType: String = "RENT"
    ): ApiResult<CreatedOrder> {
        return try {
            val user = sessionManager.session.value
            val body = buildJsonObject {
                put("contentId", contentId)
                put("content_id", contentId)
                put("video_id", contentId)
                put("type", purchaseType.uppercase())
                put("purchaseType", purchaseType.uppercase())
                put("orderType", "TVOD")
                if (priceInr > 0.0) put("amount", priceInr)
                put("provider", "RAZORPAY")
                put("gateway", "RAZORPAY")
                if (user != null) {
                    put("userId", user.id)
                    put("email", user.email)
                    put("phone", user.phoneNumber)
                    put("full_name", user.fullName)
                }
            }
            val res = api.createOrder(body)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res) ?: return ApiResult.Error("Unable to start rental checkout.")
            val orderId = JsonParsers.str(obj, "gatewayOrderId", "razorpayOrderId", "orderId", "order_id", "id")
            val keyId = JsonParsers.str(obj, "keyId", "key_id", "key", "razorpay_key")
            val amountPaise = JsonParsers.long(obj, "amount").let {
                if (it > 0L) it else (priceInr * 100).toLong()
            }
            val isFree = JsonParsers.bool(obj, "isFree") || amountPaise <= 0L ||
                JsonParsers.str(obj, "status").equals("SUCCESS", true)
            ApiResult.Success(
                CreatedOrder(
                    orderId = orderId,
                    gatewayOrderId = orderId.takeIf { it.startsWith("order_") },
                    keyId = keyId,
                    amountPaise = amountPaise,
                    currency = JsonParsers.str(obj, "currency").ifBlank { "INR" },
                    isFree = isFree,
                    status = JsonParsers.str(obj, "status").ifBlank { "CREATED" }
                )
            )
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun verifyTvodPayment(
        orderId: String,
        paymentId: String,
        signature: String
    ): ApiResult<Boolean> {
        return try {
            val body = buildJsonObject {
                put("order_id", orderId)
                put("orderId", orderId)
                put("razorpay_order_id", orderId)
                put("razorpay_payment_id", paymentId)
                put("paymentId", paymentId)
                put("razorpay_signature", signature)
                put("signature", signature)
            }
            val res = api.verifyPayment(body)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            ApiResult.Success(true)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    // ── Secure Playback & Heartbeats ────────────────────────────────────────
    suspend fun authorizePlayback(contentId: Long, episodeId: Long? = null): ApiResult<PlaybackAuth> {
        return try {
            val body = buildJsonObject {
                put("content_id", contentId)
                put("video_id", contentId)
                put("video_type", if (episodeId != null) 2 else 1)
                put("device", "mobile")
                put("device_type", "ANDROID")
                put("deviceType", "ANDROID")
                put("device_id", sessionManager.getOrCreateDeviceId())
                if (episodeId != null) put("episodeId", episodeId)
            }
            val res = api.authorizePlayback(body)
            val obj = JsonParsers.unwrapObject(res) ?: return ApiResult.Error("No playable stream returned.")
            val url = MediaUrlNormalizer.normalize(
                JsonParsers.str(obj, "stream_url", "streamUrl", "hls_url", "hlsUrl", "master_playlist_url")
            )
            if (url.isBlank()) return ApiResult.Error("This title has no playable stream yet.")
            ApiResult.Success(
                PlaybackAuth(
                    streamUrl = url,
                    sessionToken = JsonParsers.str(obj, "sessionToken", "session_token", "sessionId"),
                    resumePositionSeconds = JsonParsers.int(obj, "resumePositionSeconds", "resume_position_seconds"),
                    durationSeconds = JsonParsers.int(obj, "durationSeconds", "duration_seconds"),
                    showAds = JsonParsers.bool(obj, "showAds", "show_ads"),
                    vastTagUrl = JsonParsers.str(obj, "vastTagUrl", "vast_tag_url").takeIf { it.isNotBlank() },
                    adBreaks = com.maxxpixels.shared.ads.parseAdBreaks(obj),
                    isHls = url.contains(".m3u8", true) || url.contains("manifest", true)
                )
            )
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    private val playbackSyncScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    fun reportVideoAd(contentId: Long, sessionToken: String, item: com.maxxpixels.shared.ads.AdBreak, ad: com.maxxpixels.shared.ads.AdCreative, event: String) {
        playbackSyncScope.launch {
            runCatching { api.reportAdEvent(buildJsonObject {
                put("content_id", contentId)
                put("session_token", sessionToken)
                put("provider_code", ad.provider)
                put("event_type", event)
                item.campaignId?.let { put("campaign_id", it) }
                put("metadata", """{"platform":"ANDROID","placement":"${item.placement}"}""")
            }) }
        }
    }

    suspend fun sendHeartbeat(sessionToken: String, contentId: Long, episodeId: Long?, posSec: Int, durSec: Int): String? {
        if (sessionToken.isBlank()) return "Playback session unavailable"
        return try {
            val response = api.sendHeartbeat(buildJsonObject {
                put("sessionToken", sessionToken)
                put("contentId", contentId)
                if (episodeId != null) put("episodeId", episodeId)
                put("positionSeconds", posSec)
                put("durationSeconds", durSec)
                put("deviceType", "ANDROID")
            })
            val obj = JsonParsers.unwrapObject(response)
            if (JsonParsers.str(obj, "status") == "revoked" || (obj?.containsKey("active") == true && !JsonParsers.bool(obj, "active"))) {
                JsonParsers.str(obj, "message").ifBlank { "Playback access ended. Please sign in or start again." }
            } else null
        } catch (e: CancellationException) { throw e } catch (e: HttpException) {
            if (e.code() in listOf(401, 403, 404)) "Playback access ended. Please sign in or start again." else null
        } catch (_: Exception) { null }
    }

    suspend fun syncPlaybackStop(sessionToken: String, contentId: Long, episodeId: Long?, posSec: Int, durSec: Int) {
        if (sessionToken.isBlank()) return
        api.stopPlayback(buildJsonObject {
            put("sessionToken", sessionToken)
            put("contentId", contentId)
            if (episodeId != null) put("episodeId", episodeId)
            put("positionSeconds", posSec)
            put("durationSeconds", durSec)
            put("deviceType", "ANDROID")
        })
        homeCache.clear()
    }

    fun stopPlayback(sessionToken: String, contentId: Long, episodeId: Long?, posSec: Int, durSec: Int) {
        if (sessionToken.isBlank()) return
        val userId = sessionManager.session.value?.id
        playbackSyncScope.launch {
            if (sessionManager.session.value?.id != userId) return@launch
            runCatching { syncPlaybackStop(sessionToken, contentId, episodeId, posSec, durSec) }
        }
    }

    // ── Super-App Portal Banners & Games Arena ──────────────────────────────
    suspend fun getPortalBanners(): List<PortalBannerItem> {
        return runCatching {
            JsonParsers.unwrapArray(api.getPortalBanners("all")).map { obj ->
                PortalBannerItem(
                    id = JsonParsers.long(obj, "id"),
                    portalKey = JsonParsers.str(obj, "portalKey", "portal_key"),
                    title = JsonParsers.str(obj, "title"),
                    subtitle = JsonParsers.str(obj, "subtitle"),
                    imageUrl = MediaUrlNormalizer.normalize(
                        JsonParsers.str(obj, "mobileImageUrl", "imageUrl", "image_url")
                    ),
                    buttonLabel = JsonParsers.str(obj, "buttonLabel", "button_label")
                )
            }
        }.getOrDefault(emptyList())
    }

    suspend fun getGamerProfile(): GamerProfile {
        return runCatching {
            val obj = JsonParsers.unwrapObject(api.getGamerProfile())
            val lifetime = obj?.get("lifetime") as? JsonObject
            GamerProfile(
                gamerUid = JsonParsers.str(obj, "gamerUid", "gamer_uid"),
                name = JsonParsers.str(obj, "name"),
                coins = JsonParsers.int(obj, "coins"),
                matchesPlayed = JsonParsers.int(lifetime, "matchesPlayed"),
                matchesWon = JsonParsers.int(lifetime, "matchesWon")
            )
        }.getOrDefault(GamerProfile())
    }

    suspend fun getCoinPacks(): List<CoinPackItem> {
        return runCatching {
            val res = api.getCoinPacks()
            val arr = (JsonParsers.unwrapObject(res)?.get("packs") as? JsonArray)
                ?.mapNotNull { it as? JsonObject }
                ?: JsonParsers.unwrapArray(res)
            arr.mapNotNull { p ->
                val id = JsonParsers.str(p, "id", "packId")
                val coins = JsonParsers.int(p, "coins")
                if (id.isBlank() || coins <= 0) null else CoinPackItem(
                    id = id,
                    coins = coins,
                    amountInr = JsonParsers.double(p, "amountInr", "amount_inr"),
                    label = JsonParsers.str(p, "label")
                )
            }
        }.getOrDefault(emptyList())
    }

    suspend fun checkMaintenanceStatus(): MaintenanceStatus {
        return try {
            val res = api.getSettings()
            val obj = JsonParsers.unwrapObject(res)
            if (obj != null) {
                val active = JsonParsers.bool(obj, "maintenanceMode", "maintenance_mode", "maintenance_mode_enabled")
                val msg = JsonParsers.str(obj, "maintenanceMessage", "maintenance_message")
                    .ifBlank { "We are currently performing scheduled maintenance to improve your experience. Please check back shortly." }
                val name = JsonParsers.str(obj, "APP_NAME", "app_name", "appName", "appShortName")
                    .ifBlank { sessionManager.brand.value.name.ifBlank { "MaxxPixels" } }
                val logo = MediaUrlNormalizer.normalize(
                    JsonParsers.str(obj, "darkLogoUrl", "dark_logo_url", "logoUrl", "logo_url", "APP_LOGO_URL")
                ).ifBlank { sessionManager.brand.value.logoUrl }
                MaintenanceStatus(active = active, message = msg, appName = name, logoUrl = logo)
            } else {
                MaintenanceStatus()
            }
        } catch (_: Exception) {
            MaintenanceStatus()
        }
    }

    suspend fun launchGameUrl(game: String? = null): ApiResult<String> {
        return try {
            val res = api.launchGame(game)
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res)
            val url = JsonParsers.str(obj, "launchUrl", "launch_url", "url")
            if (url.isBlank()) ApiResult.Error("Could not launch game arena right now.")
            else ApiResult.Success(url)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun createCoinOrder(packId: String): ApiResult<CoinOrderData> {
        return try {
            val res = api.createCoinOrder(buildJsonObject { put("packId", packId) })
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res)
                ?: return ApiResult.Error("Could not start coin recharge order.")
            val orderId = JsonParsers.str(obj, "razorpayOrderId", "razorpay_order_id", "id")
            val keyId = JsonParsers.str(obj, "keyId", "key_id", "key", "razorpayKeyId")
            val amount = JsonParsers.int(obj, "amount")
            val currency = JsonParsers.str(obj, "currency").ifBlank { "INR" }
            val coins = JsonParsers.int(obj, "coins")
            if (orderId.isBlank()) return ApiResult.Error("Could not start payment (missing order id).")
            if (keyId.isBlank()) return ApiResult.Error("Payment gateway is not configured (missing Razorpay key).")
            ApiResult.Success(
                CoinOrderData(
                    razorpayOrderId = orderId,
                    keyId = keyId,
                    amountPaise = amount,
                    currency = currency,
                    coins = coins
                )
            )
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun verifyCoinPayment(
        razorpayOrderId: String,
        razorpayPaymentId: String,
        razorpaySignature: String
    ): ApiResult<Int> {
        return try {
            val res = api.verifyCoinPayment(buildJsonObject {
                put("razorpayOrderId", razorpayOrderId)
                put("razorpayPaymentId", razorpayPaymentId)
                put("razorpaySignature", razorpaySignature)
            })
            checkEnvelopeError(res)?.let { return ApiResult.Error(it) }
            val obj = JsonParsers.unwrapObject(res)
            val coins = JsonParsers.int(obj, "coins")
            ApiResult.Success(coins)
        } catch (e: Throwable) {
            extractError(e)
        }
    }

    suspend fun claimSubscriptionCoins(
        paymentId: String? = null,
        subscriptionId: String? = null,
        validUntil: String? = null
    ) {
        runCatching {
            api.claimSubscriptionCoins(buildJsonObject {
                if (!paymentId.isNullOrBlank()) put("paymentId", paymentId)
                if (!subscriptionId.isNullOrBlank()) put("subscriptionId", subscriptionId)
                if (!validUntil.isNullOrBlank()) put("validUntil", validUntil)
            })
        }
    }
}
