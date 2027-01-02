package com.maxxpixels.tv.ui.home

import com.maxxpixels.tv.domain.model.Banner
import com.maxxpixels.tv.domain.model.CatalogItem
import com.maxxpixels.tv.domain.model.HomeCatalog
import com.maxxpixels.tv.domain.model.HomeSection

enum class TvBrowse(val label: String, val types: Set<Int>) {
    HOME("Home", emptySet()),
    MOVIES("Movies", setOf(1)),
    SERIES("Web Series", setOf(6)),
    SHORTS("Short Films", setOf(3, 4)),
    MORE("More", setOf(2, 5, 7, 8, 9))
}

internal fun CatalogItem.browseType(): Int {
    if (isSeries) return 6
    val explicit = contentType.orEmpty().uppercase().replace(Regex("[\\s_-]+"), "")
    return when (explicit) {
        "MOVIE", "MOVIES", "FILM" -> 1
        "SONG", "SONGS", "MUSIC", "ALBUM" -> 2
        "SHORTFILM", "SHORT", "SHORTS" -> 3
        "MICRODRAMA" -> 4
        "PODCAST", "PODCASTS" -> 5
        "SERIES", "WEBSERIES", "TVSERIES", "SHOW", "SHOWS", "TVSHOW" -> 6
        "AICINEMA", "AIMOVIE", "AI" -> 7
        "STAGEDRAMA" -> 8
        "DOCUMENTARY", "DOCUMENTARIES" -> 9
        else -> typeId.takeIf { it > 0 } ?: videoType.takeIf { it > 0 } ?: 0
    }
}

internal fun HomeCatalog.visibleSections(browse: TvBrowse): List<HomeSection> =
    sections.mapNotNull { section ->
        val items = section.items.filter { browse == TvBrowse.HOME || it.browseType() in browse.types }
            .distinctBy { it.id }
        section.copy(items = items).takeIf { items.isNotEmpty() }
    }

internal fun HomeCatalog.visibleBanners(browse: TvBrowse, rails: List<HomeSection>): List<Banner> {
    val hero = heroItems.filter { browse == TvBrowse.HOME || it.browseType() in browse.types }
    val items = (hero + rails.flatMap { it.items }).distinctBy { it.id }
    val ids = items.map { it.id }.toSet()
    val configured = banners.filter { banner ->
        val contentId = banner.contentId?.toLongOrNull()?.takeIf { it > 0 }
        browse == TvBrowse.HOME || contentId in ids
    }
    if (configured.isNotEmpty()) return configured
    // Use real CMS catalog artwork when there is no featured banner for this category.
    return items.filter { !it.landscape.isNullOrBlank() || !it.backdrop.isNullOrBlank() || !it.thumbnail.isNullOrBlank() }
        .take(5).map { Banner("content-${it.id}", it.name, it.description, it.landscape ?: it.backdrop ?: it.thumbnail, it.id.toString()) }
}
