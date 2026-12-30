package com.maxxpixels.tv.data.repository

import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.remote.*
import com.maxxpixels.tv.data.remote.api.MaxxApi
import com.maxxpixels.tv.domain.model.*
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class CatalogRepository @Inject constructor(private val api: MaxxApi) {

    suspend fun getHome(): AppResult<HomeCatalog> = runCatching {
        val bannersRes = runCatching { api.banners(platform = "ALL") }.getOrNull()
        val sectionsRes = runCatching { api.sections(compact = "1") }.getOrNull()
        val cwRes = runCatching { api.continueWatching() }.getOrNull()

        val banners = unwrapArray(bannersRes?.body())
            .mapNotNull { parseBanner(it) }
            .filter { !it.imageUrl.isNullOrBlank() }
            .take(10)

        val sections = unwrapArray(sectionsRes?.body()).mapNotNull { s ->
            val title = s.pick("title", "name")?.str()?.trim().orEmpty()
            if (title.isBlank()) return@mapNotNull null
            val type = s.pick("sectionType", "section_type", "type")?.str()?.uppercase().orEmpty()
            val layout = s.pick("layout", "screenLayout", "screen_layout")?.str()?.uppercase().orEmpty()
            val items = unwrapArray(s["items"] ?: s["data"] ?: s["contents"]).map { parseCatalogItem(it) }.filter { it.id > 0 && it.name.isNotBlank() }
            if (items.isEmpty() && type != "CONTINUE_WATCHING") return@mapNotNull null
            HomeSection(
                id = s.pick("id")?.long() ?: title.hashCode().toLong(),
                title = title,
                sectionType = type,
                landscape = layout in setOf("HORIZONTAL", "LANDSCAPE", "BANNER"),
                items = items
            )
        }

        val continueWatching = unwrapArray(cwRes?.body()).map { parseCatalogItem(it) }.filter { it.id > 0 }

        // If no explicit continue-watching section, inject one when items exist.
        val finalSections = if (continueWatching.isNotEmpty() && sections.none { it.sectionType == "CONTINUE_WATCHING" }) {
            listOf(HomeSection(id = -1, title = "Continue Watching", sectionType = "CONTINUE_WATCHING", items = continueWatching)) + sections
        } else sections.map { if (it.sectionType == "CONTINUE_WATCHING" && it.items.isEmpty()) it.copy(items = continueWatching) else it }

        AppResult.Success(HomeCatalog(banners = banners, sections = finalSections, continueWatching = continueWatching))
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
