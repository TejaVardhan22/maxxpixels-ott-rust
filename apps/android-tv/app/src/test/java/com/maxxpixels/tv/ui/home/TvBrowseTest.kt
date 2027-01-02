package com.maxxpixels.tv.ui.home

import com.maxxpixels.tv.domain.model.*
import com.maxxpixels.tv.data.repository.unifiedHomeCatalog
import org.junit.Assert.*
import org.junit.Test

class TvBrowseTest {
    @Test fun categoriesKeepOnlyRealCmsItemsAndHideEmptyRails() {
        val series = CatalogItem(2, name = "Series", typeId = 1, isSeries = true)
        val movie = CatalogItem(1, name = "Movie", contentType = "MOVIE")
        val catalog = HomeCatalog(sections = listOf(
            HomeSection(1, "Featured", items = listOf(movie, series, series)),
            HomeSection(2, "Empty"),
            HomeSection(3, "Movies", items = listOf(movie))
        ))
        assertEquals(listOf(2L), catalog.visibleSections(TvBrowse.SERIES).single().items.map { it.id })
        assertEquals(listOf(1L, 3L), catalog.visibleSections(TvBrowse.MOVIES).map { it.id })
        assertEquals(listOf(1L, 3L), catalog.visibleSections(TvBrowse.HOME).map { it.id })
    }

    @Test fun categoryHeroUsesMatchingContentOrActualCatalogArtwork() {
        val series = CatalogItem(2, name = "Series", isSeries = true, landscape = "series.jpg")
        val catalog = HomeCatalog(
            banners = listOf(Banner("1", "Movie", imageUrl = "movie.jpg", contentId = "1")),
            sections = listOf(HomeSection(5, "Shows", items = listOf(series)))
        )
        val result = catalog.visibleBanners(TvBrowse.SERIES, catalog.visibleSections(TvBrowse.SERIES))
        assertEquals("2", result.single().contentId)
        assertEquals("series.jpg", result.single().imageUrl)
        assertTrue(catalog.visibleBanners(TvBrowse.SHORTS, emptyList()).isEmpty())
    }
    @Test fun unifiedHomeKeepsBothLanguagesAndOneCmsHistoryRail() {
        val kannada = CatalogItem(1, name = "Kannada", languageName = "Kannada", contentType = "MOVIE", landscape = "kn.jpg")
        val hindi = CatalogItem(2, name = "Hindi", languageName = "Hindi", isSeries = true, landscape = "hi.jpg")
        val sections = listOf(
            HomeSection(1, "Kannada Picks", items = listOf(kannada)),
            HomeSection(2, "All Indian Picks", items = listOf(hindi)),
            HomeSection(3, "Kannada History", "CONTINUE_WATCHING"),
            HomeSection(4, "Indian History", "CONTINUE_WATCHING"),
            HomeSection(5, "Featured", "HERO_BANNER", items = listOf(hindi))
        )
        val catalog = unifiedHomeCatalog(emptyList(), sections, listOf(kannada, hindi, hindi))
        assertEquals(listOf(1L, 2L, 3L), catalog.visibleSections(TvBrowse.HOME).map { it.id })
        assertEquals(listOf(1L, 2L), catalog.sections.last().items.map { it.id })
        assertEquals("Continue Watching", catalog.sections.last().title)
        assertEquals("2", catalog.visibleBanners(TvBrowse.HOME, catalog.sections).first().contentId)
        assertEquals(listOf(2L), catalog.visibleSections(TvBrowse.SERIES).flatMap { it.items }.map { it.id }.distinct())
        assertTrue(unifiedHomeCatalog(emptyList(), sections.take(2), listOf(kannada)).sections.none { it.sectionType == "CONTINUE_WATCHING" })
    }
}
