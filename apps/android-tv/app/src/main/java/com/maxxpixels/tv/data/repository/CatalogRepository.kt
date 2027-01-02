package com.maxxpixels.tv.data.repository

import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.remote.*
import com.maxxpixels.tv.data.remote.api.MaxxApi
import com.maxxpixels.tv.domain.model.*
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class CatalogRepository @Inject constructor(private val api: MaxxApi) {

    suspend fun getHome(): AppResult<HomeCatalog> = runCatching {
        // Match the native mobile OTT portal: no language filter, and one CMS feed.
        val (bannersRes, sectionsRes, cwRes) = coroutineScope {
            val banners = async { runCatching { api.banners(platform = "TV", language = null) }.getOrNull() }
            val sections = async { runCatching { api.sections(language = null, compact = "1") }.getOrNull() }
            val history = async { runCatching { api.continueWatching() }.getOrNull() }
            Triple(banners.await(), sections.await(), history.await())
        }

        if (bannersRes?.isSuccessful != true && sectionsRes?.isSuccessful != true) {
            return AppResult.Error("Unable to load your home screen. Check your connection and retry.")
        }

        val banners = unwrapArray(bannersRes?.takeIf { it.isSuccessful }?.body())
            .mapNotNull { parseBanner(it) }
            .filter { !it.imageUrl.isNullOrBlank() }
            .take(10)

        val sections = unwrapArray(sectionsRes?.body()).mapNotNull { s ->
            val title = s.pick("title", "name")?.str()?.trim().orEmpty()
            if (title.isBlank() || s.pick("isActive", "is_active", "active")?.bool() == false) return@mapNotNull null
            val type = s.pick("sectionType", "section_type", "type")?.str()?.uppercase().orEmpty()
            val layout = s.pick("layout", "screenLayout", "screen_layout")?.str()?.uppercase().orEmpty()
            val items = unwrapArray(s["items"] ?: s["data"] ?: s["contents"]).map { parseCatalogItem(it) }.filter { it.id > 0 && it.name.isNotBlank() }
            if (type == "LIVE_TV" || (items.isEmpty() && type != "CONTINUE_WATCHING")) return@mapNotNull null
            HomeSection(
                id = s.pick("id")?.long() ?: title.hashCode().toLong(),
                title = title,
                sectionType = type,
                landscape = layout in setOf("HORIZONTAL", "LANDSCAPE", "BANNER", "16:9"),
                items = items
            )
        }

        val continueWatching = unwrapArray(cwRes?.body()).map { parseCatalogItem(it) }.filter { it.id > 0 }.distinctBy { it.id }

        AppResult.Success(unifiedHomeCatalog(banners, sections, continueWatching))
    }.getOrElse { AppResult.Error(it.message ?: "Failed to load home", cause = it) }

    suspend fun getDetail(id: String): AppResult<CatalogItem> = runCatching {
        val res = api.catalogDetail(id)
        if (!res.isSuccessful) return AppResult.Error("Content not found", res.code())
        val obj = unwrapObject(res.body()) ?: res.body().asObj() ?: return AppResult.Error("Invalid content response")
        val item = parseCatalogItem(obj)
        val seasons = if (item.isSeries && item.seasons.isNotEmpty()) {
            item.seasons.map { season ->
                if (season.episodes.isNotEmpty()) season
                else {
                    val epsRes = runCatching { api.seasonEpisodes(season.id) }.getOrNull()
                    val eps = unwrapArray(epsRes?.body()).mapNotNull { parseEpisode(it) }
                    season.copy(episodes = eps)
                }
            }
        } else item.seasons
        AppResult.Success(item.copy(seasons = seasons))
    }.getOrElse { AppResult.Error(it.message ?: "Failed to load details", cause = it) }

    suspend fun search(query: String): AppResult<List<CatalogItem>> = runCatching {
        val res = api.search(query)
        if (!res.isSuccessful) return AppResult.Error("Search failed", res.code())
        AppResult.Success(unwrapArray(res.body()).map { parseCatalogItem(it) }.filter { it.id > 0 && it.name.isNotBlank() })
    }.getOrElse { AppResult.Error(it.message ?: "Search failed", cause = it) }

    suspend fun trending(): AppResult<List<CatalogItem>> = runCatching {
        val res = api.trending(20)
        val items = unwrapArray(res?.body()).map { parseCatalogItem(it) }.filter { it.id > 0 }
        if (items.isNotEmpty()) return AppResult.Success(items)
        val popular = api.contents(20, "popular")
        AppResult.Success(unwrapArray(popular.body()).map { parseCatalogItem(it) }.filter { it.id > 0 })
    }.getOrElse { AppResult.Error(it.message ?: "Failed to load trending", cause = it) }
}


/** Build the same language-neutral OTT feed as native mobile, preserving CMS rail order. */
internal fun unifiedHomeCatalog(
    banners: List<Banner>,
    sections: List<HomeSection>,
    history: List<CatalogItem>,
): HomeCatalog {
    val resume = history.distinctBy { it.id }
    var emittedHistory = false
    val hero = sections.filter { it.sectionType == "HERO_BANNER" }.flatMap { it.items }.distinctBy { it.id }
    val rails = sections.mapNotNull { section ->
        when (section.sectionType) {
            "HERO_BANNER" -> null
            "CONTINUE_WATCHING" -> {
                if (emittedHistory || resume.isEmpty()) null
                else {
                    emittedHistory = true
                    section.copy(title = "Continue Watching", items = resume)
                }
            }
            else -> section.copy(items = section.items.distinctBy { it.id }).takeIf { it.items.isNotEmpty() }
        }
    }
    return HomeCatalog(banners, rails, resume, hero)
}
