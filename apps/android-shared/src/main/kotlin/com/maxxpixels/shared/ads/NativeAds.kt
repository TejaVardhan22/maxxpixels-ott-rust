package com.maxxpixels.shared.ads

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.*
import kotlinx.coroutines.*
import okhttp3.OkHttpClient
import okhttp3.Request
import org.w3c.dom.Element
import java.io.ByteArrayInputStream
import java.util.concurrent.TimeUnit
import javax.xml.parsers.DocumentBuilderFactory

@Serializable
data class AdBreak(
    val key: String, val placement: String, val at: Long,
    val media: String? = null, val tags: List<String> = emptyList(),
    val campaignId: Long? = null, val skipAfter: Int? = null, val clickUrl: String? = null
)

private fun JsonObject.value(vararg keys: String) = keys.firstNotNullOfOrNull { this[it]?.takeUnless { v -> v is JsonNull } }
private fun JsonElement?.string() = (this as? JsonPrimitive)?.contentOrNull
private fun JsonObject.text(vararg keys: String) = value(*keys).string()?.trim()?.takeIf { it.isNotEmpty() }
private fun String?.https(): String? = this?.takeIf { it.startsWith("https://", true) }
private fun JsonElement?.strings() = (this as? JsonArray)?.mapNotNull { it.string().https() }.orEmpty()

/** The authorization response, not the public catalog, determines ad entitlement. */
fun parseAdBreaks(obj: JsonObject): List<AdBreak> {
    if (obj.text("showAds", "show_ads") !in listOf("true", "1") ||
        obj.text("server_side_ads", "serverSideAds") in listOf("true", "1")) return emptyList()
    val queue = (obj.value("adQueue", "ad_queue") as? JsonObject)
        ?: ((obj["ads"] as? JsonObject)?.get("queue") as? JsonObject)
    val globalTags = (obj.value("vastTagUrls", "vast_tag_urls").strings() +
        listOfNotNull(obj.text("vastTagUrl", "vast_tag_url").https())).distinct()
    val result = mutableListOf<AdBreak>()
    listOf("pre_roll" to "pre", "mid_roll" to "mid", "post_roll" to "post").forEach { (field, placement) ->
        val rows = queue?.get(field) as? JsonArray ?: return@forEach
        rows.forEachIndexed { index, node ->
            val ad = node as? JsonObject ?: return@forEachIndexed
            val tags = (ad.value("vast_tag_urls", "vastTagUrls").strings() +
                listOfNotNull(ad.text("tag_url", "tagUrl", "vast_tag_url", "vastTagUrl").https())).distinct()
            val media = ad.text("video_url", "videoUrl", "stream_url", "streamUrl", "media_url").https()
            if (media == null && tags.isEmpty()) return@forEachIndexed
            val markers = when (placement) {
                "mid" -> (ad.value("time_markers", "timeMarkers") as? JsonArray)?.mapNotNull { it.string()?.toLongOrNull()?.takeIf { n -> n > 0 } }
                    ?: listOf(120L,300L,600L,900L)
                "post" -> listOf(Long.MAX_VALUE)
                else -> listOf(0L)
            }
            markers.distinct().forEach { at ->
                result += AdBreak("$placement-$index-$at", placement, at, media, tags,
                    ad.text("campaign_id", "ad_id", "id")?.toLongOrNull()?.takeIf { it > 0 },
                    ad.text("skip_after", "skipAfter")?.toIntOrNull()?.takeIf { it >= 0 },
                    ad.text("click_url", "clickUrl").https())
            }
        }
    }
    if (result.isEmpty() && globalTags.isNotEmpty()) result += AdBreak("pre-0", "pre", 0, tags = globalTags)
    return result.sortedBy { it.at }
}

data class AdCreative(
    val media: String, val provider: String, val skipAfter: Int? = null,
    val clickUrl: String? = null, val impressions: List<String> = emptyList(),
    val tracking: Map<String, List<String>> = emptyMap(), val clickTracking: List<String> = emptyList()
)

object NativeVast {
    private val http = OkHttpClient.Builder().connectTimeout(4, TimeUnit.SECONDS)
        .readTimeout(5, TimeUnit.SECONDS).callTimeout(7, TimeUnit.SECONDS).followSslRedirects(false).build()
    private val tracker = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private fun Element.elements(tag: String): List<Element> {
        val nodes = getElementsByTagName(tag)
        return (0 until nodes.length).mapNotNull { nodes.item(it) as? Element }
    }
    private fun Element.urls(tag: String) = elements(tag).mapNotNull { it.textContent.trim().https() }
    private fun seconds(raw: String?): Int? {
        val parts = raw?.split(":") ?: return null
        if (parts.size != 3) return raw.toIntOrNull()?.takeIf { it >= 0 }
        return ((parts[0].toIntOrNull() ?: return null) * 3600 + (parts[1].toIntOrNull() ?: return null) * 60 + (parts[2].toDoubleOrNull() ?: return null).toInt()).takeIf { it >= 0 }
    }
    private fun provider(url: String) = when {
        url.contains("inmobi.com", true) -> "inmobi"
        url.contains("doubleclick.net", true) || url.contains("googlesyndication.com", true) -> "google"
        else -> "vast"
    }

    suspend fun resolve(breakItem: AdBreak): AdCreative? = withContext(Dispatchers.IO) {
        breakItem.media?.let { return@withContext AdCreative(it, "direct", breakItem.skipAfter, breakItem.clickUrl) }
        val overallDeadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(15)
        for (tag in breakItem.tags.distinct().take(4)) {
            val deadline = minOf(overallDeadline, System.nanoTime() + TimeUnit.SECONDS.toNanos(8))
            if (System.nanoTime() >= deadline) break
            val ad = try { fetch(tag, 0, mutableSetOf(), deadline) } catch (e: CancellationException) { throw e } catch (_: Exception) { null }
            if (ad != null) return@withContext ad.copy(provider = provider(tag))
        }
        null
    }

    private fun fetch(tag: String, depth: Int, visited: MutableSet<String>, deadline: Long): AdCreative? {
        if (depth > 5 || tag.https() == null || !visited.add(tag)) return null
        val request = Request.Builder().url(tag.replace("[CACHEBUSTING]", System.currentTimeMillis().toString())).build()
        val remaining = TimeUnit.NANOSECONDS.toMillis(deadline - System.nanoTime())
        if (remaining <= 0) return null
        val call = http.newCall(request)
        call.timeout().timeout(remaining, TimeUnit.MILLISECONDS)
        val xml = call.execute().use { response ->
            if (!response.isSuccessful) return null
            val source = response.body?.source() ?: return null
            if (source.request(512_001)) return null
            source.readUtf8()
        }
        if (xml.contains("<!DOCTYPE", true) || xml.contains("<!ENTITY", true)) return null
        val doc = DocumentBuilderFactory.newInstance().apply {
            isExpandEntityReferences = false
            runCatching { setFeature("http://apache.org/xml/features/disallow-doctype-decl", true) }
        }.newDocumentBuilder().parse(ByteArrayInputStream(xml.toByteArray())).documentElement
        for (ad in doc.elements("Ad")) {
            val linear = ad.elements("Linear").firstOrNull() ?: continue
            val tracking = (linear.elements("Tracking").mapNotNull { node ->
                node.textContent.trim().https()?.let { node.getAttribute("event") to it }
            } + ad.urls("Error").map { "error" to it.replace("[ERRORCODE]", "405") }).groupBy({ it.first }, { it.second })
            val wrapper = ad.elements("Wrapper").firstOrNull()
            if (wrapper != null) {
                val childTag = wrapper.urls("VASTAdTagURI").firstOrNull() ?: continue
                val child = fetch(childTag, depth + 1, visited, deadline) ?: continue
                return child.copy(impressions = (ad.urls("Impression") + child.impressions).distinct(),
                    tracking = (tracking.keys + child.tracking.keys).associateWith { (tracking[it].orEmpty() + child.tracking[it].orEmpty()).distinct() },
                    clickTracking = (linear.urls("ClickTracking") + child.clickTracking).distinct())
            }
            val media = linear.elements("MediaFile").firstNotNullOfOrNull {
                val url = it.textContent.trim().https()
                val type = it.getAttribute("type").lowercase()
                if (url != null && (type == "video/mp4" || type.contains("mpegurl") || url.substringBefore('?').endsWith(".mp4", true) || url.substringBefore('?').endsWith(".m3u8", true))) url else null
            } ?: continue
            val skip = linear.getAttribute("skipoffset").takeIf { it.isNotBlank() }?.let {
                if (it.endsWith("%")) {
                    val dur = seconds(linear.elements("Duration").firstOrNull()?.textContent)
                    val pct = it.removeSuffix("%").toDoubleOrNull()
                    if (dur != null && pct != null && pct in 0.0..100.0) kotlin.math.ceil(dur * pct / 100).toInt() else null
                } else seconds(it)
            }
            return AdCreative(media, provider(tag), skip, linear.urls("ClickThrough").firstOrNull(),
                ad.urls("Impression"), tracking, linear.urls("ClickTracking"))
        }
        return null
    }

    fun beacons(urls: List<String>) {
        urls.distinct().forEach { url ->
            tracker.launch { runCatching { http.newCall(Request.Builder().url(url.replace("[CACHEBUSTING]", System.currentTimeMillis().toString())).build()).execute().close() } }
        }
    }
}
