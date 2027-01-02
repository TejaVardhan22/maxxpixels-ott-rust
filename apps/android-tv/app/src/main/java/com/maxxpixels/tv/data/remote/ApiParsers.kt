package com.maxxpixels.tv.data.remote

import com.maxxpixels.tv.BuildConfig
import com.maxxpixels.tv.domain.model.*
import kotlinx.serialization.json.*

fun JsonElement?.asObj(): JsonObject? = this as? JsonObject
fun JsonElement?.asArr(): JsonArray? = this as? JsonArray
fun JsonElement?.str(): String? = (this as? JsonPrimitive)?.contentOrNull?.takeIf { it.isNotBlank() && it != "null" }
fun JsonElement?.long(): Long? = this?.str()?.toLongOrNull() ?: (this as? JsonPrimitive)?.longOrNull
fun JsonElement?.int(): Int? = this?.str()?.toIntOrNull() ?: (this as? JsonPrimitive)?.intOrNull
fun JsonElement?.double(): Double? = this?.str()?.toDoubleOrNull() ?: (this as? JsonPrimitive)?.doubleOrNull
fun JsonElement?.bool(): Boolean? = when {
    this == null -> null
    this is JsonPrimitive && this.booleanOrNull != null -> this.booleanOrNull
    this is JsonPrimitive -> when (this.content.lowercase()) { "1","true","yes" -> true; "0","false","no" -> false; else -> null }
    else -> null
}

fun JsonObject.pick(vararg keys: String): JsonElement? = keys.firstNotNullOfOrNull { this[it]?.takeIf { e -> e !is JsonNull } }

fun unwrapObject(root: JsonElement?): JsonObject? {
    val obj = root.asObj() ?: return null
    val data = obj["data"].asObj() ?: obj["result"].asObj()
    return data ?: obj
}

fun unwrapArray(root: JsonElement?): List<JsonObject> {
    val arr = root.asArr()
    if (arr != null) return arr.mapNotNull { it.asObj() }
    val obj = root.asObj() ?: return emptyList()
    for (key in listOf("data", "result", "content", "items", "banners", "sections", "watchlist", "contents")) {
        val v = obj[key]
        val a = v.asArr()
        if (a != null) return a.mapNotNull { it.asObj() }
        val innerObj = v.asObj()
        if (innerObj != null) {
            for (k2 in listOf("data", "result", "content", "items", "banners", "sections")) {
                val a2 = innerObj[k2].asArr()
                if (a2 != null) return a2.mapNotNull { it.asObj() }
            }
        }
    }
    return emptyList()
}

fun normalizeMediaUrl(raw: String?): String? {
    val value = raw?.trim()?.takeIf { it.isNotEmpty() } ?: return null
    if (value.startsWith("data:") || value.startsWith("blob:") || value.startsWith("file:")) return value
    val origin = runCatching { java.net.URI(BuildConfig.API_BASE_URL).let { "${it.scheme}://${it.host}" } }.getOrDefault("https://api.maxxpixels.com")
    val finalUrl = when {
        value.startsWith("//") -> "https:$value"
        Regex("^https?://", RegexOption.IGNORE_CASE).containsMatchIn(value) -> value
        else -> {
            val clean = value.trimStart('/')
            when {
                Regex("^(api/(?:v1/)?(?:uploads|bunny|storage|posters|banners|branding)/)", RegexOption.IGNORE_CASE).containsMatchIn(clean) -> "$origin/$clean"
                clean.startsWith("uploads/") || clean.startsWith("storage/") -> "$origin/api/v1/uploads/${clean.removePrefix("uploads/").removePrefix("storage/")}"
                Regex("^(posters|banners|branding|content|avatars|media|thumbnails|images|videos|notification|user)/", RegexOption.IGNORE_CASE).containsMatchIn(clean) || Regex("\\.(png|jpe?g|webp|gif|svg|mp4|m3u8|mp3)$", RegexOption.IGNORE_CASE).containsMatchIn(clean) -> "$origin/api/v1/uploads/${clean.removePrefix("uploads/")}"
                else -> "$origin/$clean"
            }
        }
    }
    // Route Bunny storage CDN through backend proxy when not stream URL
    val isStream = Regex("(?:^|//)vz-[^/]*\\.b-cdn\\.net", RegexOption.IGNORE_CASE).containsMatchIn(finalUrl) || finalUrl.contains(".m3u8")
    if (!isStream) {
        val m = Regex("^https?://(?:maxxpixels-images\\.b-cdn\\.net|cdn\\.maxxpixels\\.com)(?::\\d+)?/(.*)$", RegexOption.IGNORE_CASE).find(finalUrl)
        if (m != null) {
            val rel = m.groupValues[1].trimStart('/').replace(Regex("^api/v1/uploads/", RegexOption.IGNORE_CASE), "").replace(Regex("^uploads/", RegexOption.IGNORE_CASE), "")
            return "$origin/api/v1/uploads/$rel"
        }
    }
    val internal = Regex("^https?://(?:localhost|127\\.0\\.0\\.1|backend(?:-web)?|maxxpixels-production-backend-web-1|admin\\.maxxpixels\\.com)(?::\\d+)?/(?:api/v1/)?(?:uploads/|storage/)?(.*)$", RegexOption.IGNORE_CASE).find(finalUrl)
    if (internal != null) return "$origin/api/v1/uploads/${internal.groupValues[1].trimStart('/').removePrefix("uploads/") }"
    return finalUrl
}

fun parseUser(obj: JsonObject?): User {
    val o = obj ?: return User()
    val sub = o["subscription"].asObj()
    val status = sub?.pick("status")?.str()?.uppercase()
    val isSub = o.pick("isSubscribed","is_subscribed")?.bool()
        ?: o.pick("isBuy","is_buy")?.int()?.let { it == 1 }
        ?: (status in setOf("ACTIVE","TRIALING","AUTHENTICATED"))
    return User(
        id = o.pick("id")?.long() ?: 0L,
        fullName = o.pick("full_name","fullName","name")?.str().orEmpty(),
        email = o.pick("email")?.str(),
        phoneNumber = o.pick("phoneNumber","phone_number","mobile_number","mobile","phone")?.str(),
        image = normalizeMediaUrl(o.pick("image","avatarUrl","avatar_url")?.str()),
        isSubscribed = isSub,
        packageName = o.pick("package_name","packageName","planName","plan_name")?.str() ?: sub?.pick("planName","plan_name")?.str() ?: sub?.get("plan").asObj()?.pick("name")?.str(),
        expiryDate = o.pick("expiryDate","expiry_date","expire_date","endDate","end_date")?.str() ?: sub?.pick("endDate","end_date")?.str(),
    )
}

fun parseAuthSession(root: JsonElement?, fallbackUser: User? = null): AuthSession {
    val obj = unwrapObject(root) ?: root.asObj() ?: error("Empty auth response")
    val userObj = obj["user"].asObj() ?: obj
    val access = obj.pick("accessToken","access_token","token","auth_token")?.str()
        ?: userObj.pick("authToken","auth_token","token")?.str()
        ?: error("Missing access token")
    val refresh = obj.pick("refreshToken","refresh_token")?.str()
    val user = parseUser(userObj).let { if (it.id == 0L && fallbackUser != null) fallbackUser else it }
    return AuthSession(accessToken = access, refreshToken = refresh, user = user)
}

fun parseCatalogItem(o: JsonObject): CatalogItem {
    val id = o.pick("id","contentId","content_id","videoId","video_id")?.long() ?: 0L
    val name = o.pick("name","title")?.str().orEmpty()
    val typeId = o.pick("typeId","type_id","contentTypeId","content_type_id")?.int() ?: 0
    val videoType = o.pick("videoType","video_type")?.int() ?: 0
    val contentType = o.pick("contentType","content_type","type")?.str()
    val seasonsArr = (o["seasons"].asArr() ?: o["season"].asArr())?.mapNotNull { it.asObj() }.orEmpty()
    val normalizedType = (contentType ?: "").uppercase().replace(Regex("[\\s_-]+"), "")
    val isSeries = normalizedType in setOf("SERIES","WEBSERIES","TVSERIES","SHOW","SHOWS","TVSHOW","TVSHOWS","WEBSHOW","WEBSHOWS")
            || o.pick("isSeries","is_series","catalogIsSeries","catalog_is_series")?.bool() == true || seasonsArr.isNotEmpty() || typeId == 6
    val isPremium = o.pick("isPremium","is_premium")?.bool() ?: (o.pick("isPremium","is_premium")?.int() == 1)
    val isRent = o.pick("isRent","is_rent")?.bool() ?: (o.pick("isRent","is_rent")?.int() == 1)
    val isRented = o.pick("isRented","is_rented")?.bool() ?: (o.pick("isRented","is_rented")?.int() == 1)
    val thumb = normalizeMediaUrl(o.pick("thumbnail","posterUrl","poster_url","image","imageUrl","image_url")?.str())
    val land = normalizeMediaUrl(o.pick("landscape","backdropUrl","backdrop_url","landscapeImageUrl","landscape_image_url","bannerUrl","banner_url","banner")?.str())
    val genres = o["genres"].asArr()?.mapNotNull { it.str() } ?: o.pick("genre")?.str()?.split(",")?.map { it.trim() }?.filter { it.isNotEmpty() } ?: emptyList()
    val cast = o["cast"].asArr()?.mapNotNull { it.asObj() }?.map {
        CastMember(id = it.pick("id")?.long(), name = it.pick("name")?.str().orEmpty(), image = normalizeMediaUrl(it.pick("image","imageUrl","image_url")?.str()), type = it.pick("type")?.str())
    } ?: emptyList()
    val seasons = seasonsArr.mapNotNull { s ->
        val sid = s.pick("id")?.long() ?: return@mapNotNull null
        Season(
            id = sid,
            title = s.pick("title","name")?.str() ?: "Season",
            seasonNumber = s.pick("seasonNumber","season_number")?.int() ?: 1,
            episodes = s["episodes"].asArr()?.mapNotNull { it.asObj() }?.mapNotNull { parseEpisode(it) }.orEmpty()
        )
    }
    return CatalogItem(
        id = id,
        slug = o.pick("slug")?.str(),
        name = name,
        description = o.pick("description","synopsis")?.str(),
        thumbnail = thumb,
        landscape = land ?: thumb,
        backdrop = land ?: thumb,
        typeId = typeId,
        videoType = videoType,
        contentType = contentType,
        isSeries = isSeries,
        isPremium = isPremium,
        isRent = isRent,
        isRented = isRented,
        rentPrice = o.pick("rentPrice","rent_price")?.double(),
        rentCurrency = o.pick("rentCurrency","rent_currency")?.str() ?: "INR",
        durationSeconds = o.pick("durationSeconds","duration_seconds","videoDuration")?.int(),
        releaseYear = o.pick("releaseDate","release_date")?.str()?.take(4),
        maturityRating = o.pick("maturityRating","maturity_rating")?.str(),
        languageName = o.pick("languageName","language_name")?.str(),
        genres = genres,
        cast = cast,
        seasons = seasons,
        stopTime = o.pick("positionSeconds","position_seconds","progressSeconds","progress_seconds","stopTime","stop_time")?.int(),
        resumeEpisodeId = o.pick("episodeId","episode_id")?.long()?.takeIf { it > 0 },
        percentage = o.pick("percentage","progressPercentage","progress_percentage")?.double()?.toInt(),
        trailerUrl = o.pick("trailerUrl","trailer_url")?.str(),
    )
}

fun parseEpisode(o: JsonObject): Episode? {
    val id = o.pick("id")?.long() ?: return null
    return Episode(
        id = id,
        title = o.pick("title","name")?.str().orEmpty(),
        episodeNumber = o.pick("episodeNumber","episode_number")?.int() ?: 1,
        thumbnailUrl = normalizeMediaUrl(o.pick("thumbnailUrl","thumbnail_url","stillImageUrl","still_image_url","landscape","image")?.str()),
        description = o.pick("description","synopsis")?.str(),
        durationSeconds = o.pick("durationSeconds","duration_seconds")?.int(),
        rentPrice = o.pick("rentPrice","rent_price")?.double(),
        isRent = o.pick("isRent","is_rent")?.bool() ?: (o.pick("isRent","is_rent")?.int() == 1),
    )
}

fun parseBanner(o: JsonObject): Banner? {
    val id = o.pick("id","contentId","content_id")?.str() ?: return null
    val title = o.pick("title","name")?.str().orEmpty()
    val image = normalizeMediaUrl(o.pick("tvImageUrl","tv_image_url","landscapeImageUrl","landscape_image_url","desktopImageUrl","desktop_image_url","bannerUrl","banner_url","imageUrl","image_url","mobileImageUrl","mobile_image_url","posterUrl","poster_url","thumbnail")?.str())
    return Banner(
        id = id,
        title = title,
        description = o.pick("description","synopsis")?.str(),
        imageUrl = image,
        contentId = o.pick("contentId","content_id","videoId","video_id")?.str(),
        pageSlug = o.pick("pageSlug","page_slug")?.str(),
    )
}

fun parsePlayback(root: JsonElement?): PlaybackData {
    val o = unwrapObject(root) ?: root.asObj() ?: return PlaybackData()
    val manifest = o.pick("manifestUrl","manifest_url","masterPlaylistUrl","master_playlist_url","hlsUrl","hls_url")?.str()
    val stream = o.pick("streamUrl","stream_url","videoUrl","video_url","dashUrl","dash_url")?.str() ?: manifest
    return PlaybackData(
        manifestUrl = manifest,
        streamUrl = stream,
        licenseUrl = o.pick("licenseUrl","license_url")?.str(),
        drmType = o.pick("drmType","drm_type")?.str(),
        title = o.pick("title","name")?.str(),
        thumbnailUrl = normalizeMediaUrl(o.pick("thumbnailUrl","thumbnail_url","posterUrl","poster_url")?.str()),
        durationSeconds = o.pick("durationSeconds","duration_seconds")?.int(),
        resumePositionSeconds = o.pick("resumePositionSeconds","resume_position_seconds","positionSeconds","position_seconds")?.int(),
        episodeId = o.pick("episodeId","episode_id")?.long(),
        contentId = o.pick("contentId","content_id","videoId","video_id")?.long(),
        sessionId = o.pick("sessionToken","session_token","sessionId","session_id","playbackSessionId")?.str(),
        adBreaks = com.maxxpixels.shared.ads.parseAdBreaks(o),
    )
}
