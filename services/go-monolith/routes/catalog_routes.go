package routes

import (
	"net/http"

	h "github.com/maxxpixels/go-monolith/internal/handler"
	"github.com/maxxpixels/go-monolith/internal/wire"
)

func registerCatalogRoutes(r *http.ServeMux, c *wire.Container) {
	ch := c.ContentHandler
	sh := c.SeriesHandler
	lch := c.LiveChannelHandler
	leh := c.LiveEventHandler
	ivh := c.IntroVideoHandler
	pbh := c.PortalBannerHandler
	cc := c.CatalogController

	// Public Catalog & Search
	r.HandleFunc("/catalog/movies", ch.ListContent)
	r.HandleFunc("/catalog/series", ch.ListContent)
	r.HandleFunc("/catalog/trending", ch.ListContent)
	r.HandleFunc("/catalog/featured", ch.ListContent)
	r.HandleFunc("/catalog/search", ch.ListContent)
	r.HandleFunc("/search", ch.ListContent)
	r.HandleFunc("/api/search", ch.ListContent)
	r.HandleFunc("/api/v1/search", ch.ListContent)

	// Language-filtered content
	nonKannada := cc.LanguageContent("non-kannada")
	r.HandleFunc("/api/v1/content/non-kannada", nonKannada)
	r.HandleFunc("/api/content/non-kannada", nonKannada)
	r.HandleFunc("/content/non-kannada", nonKannada)
	r.HandleFunc("/api/v1/content/by-language/", cc.ByLanguage)
	r.HandleFunc("/api/content/by-language/", cc.ByLanguage)
	r.HandleFunc("/content/by-language/", cc.ByLanguage)

	r.HandleFunc("/catalog/metadata", h.CatalogMetadataHandler)
	r.HandleFunc("/catalog/", cc.PublicCatalogRouter)
	r.HandleFunc("/api/catalog/movies", ch.ListContent)
	r.HandleFunc("/api/catalog/series", ch.ListContent)
	r.HandleFunc("/api/catalog/trending", ch.ListContent)
	r.HandleFunc("/api/v1/content/trending", ch.ListContent)
	r.HandleFunc("/api/content/trending", ch.ListContent)
	r.HandleFunc("/content/trending", ch.ListContent)
	r.HandleFunc("/api/v1/content/shorts", ch.ListContent)
	r.HandleFunc("/api/content/shorts", ch.ListContent)
	r.HandleFunc("/content/shorts", ch.ListContent)
	r.HandleFunc("/api/catalog/featured", ch.ListContent)
	r.HandleFunc("/api/catalog/search", ch.ListContent)
	r.HandleFunc("/api/catalog/metadata", h.CatalogMetadataHandler)
	r.HandleFunc("/api/catalog/", cc.PublicCatalogRouter)

	r.HandleFunc("/api/v1/catalog/movies", ch.ListContent)
	r.HandleFunc("/api/v1/catalog/series", ch.ListContent)
	r.HandleFunc("/api/v1/catalog/trending", ch.ListContent)
	r.HandleFunc("/api/v1/catalog/featured", ch.ListContent)
	r.HandleFunc("/api/v1/catalog/search", ch.ListContent)
	r.HandleFunc("/api/v1/catalog/metadata", h.CatalogMetadataHandler)
	r.HandleFunc("/api/v1/catalog/", cc.PublicCatalogRouter)

	r.HandleFunc("/contents", ch.ListContent)
	r.HandleFunc("/api/contents", ch.ListContent)
	r.HandleFunc("/api/v1/contents", ch.ListContent)

	r.HandleFunc("/content", ch.CreateContent)
	r.HandleFunc("/api/content", ch.CreateContent)
	r.HandleFunc("/api/v1/content", ch.CreateContent)
	r.HandleFunc("/content/", ch.GetContent)
	r.HandleFunc("/api/content/", ch.GetContent)
	r.HandleFunc("/api/v1/content/", ch.GetContent)

	// Series public
	r.HandleFunc("/api/v1/series/", sh.Get)
	r.HandleFunc("/api/series/", sh.Get)
	r.HandleFunc("/series/", sh.Get)
	r.HandleFunc("/api/v1/series/list", sh.List)
	r.HandleFunc("/api/series/list", sh.List)
	r.HandleFunc("/series/list", sh.List)

	// CMS Banners / Sections / Taxonomies / Cast (Public)
	r.HandleFunc("/banners", cc.PublicBanners)
	r.HandleFunc("/api/banners", cc.PublicBanners)
	r.HandleFunc("/api/v1/banners", cc.PublicBanners)
	r.HandleFunc("/cms/banners", cc.PublicBanners)
	r.HandleFunc("/cms/sections", cc.PublicSections)
	r.HandleFunc("/categories", cc.PublicCategories)
	r.HandleFunc("/categories/", cc.PublicCategoryContent)
	r.HandleFunc("/genres", cc.PublicGenres)
	r.HandleFunc("/genres/", h.GenreContentHandler)
	r.HandleFunc("/languages", cc.PublicLanguages)
	r.HandleFunc("/content-types", cc.PublicContentTypes)
	r.HandleFunc("/cast", cc.PublicCastList)

	r.HandleFunc("/api/cms/banners", cc.PublicBanners)
	r.HandleFunc("/api/cms/sections", cc.PublicSections)
	r.HandleFunc("/api/categories", cc.PublicCategories)
	r.HandleFunc("/api/categories/", cc.PublicCategoryContent)
	r.HandleFunc("/api/genres", cc.PublicGenres)
	r.HandleFunc("/api/genres/", h.GenreContentHandler)
	r.HandleFunc("/api/languages", cc.PublicLanguages)
	r.HandleFunc("/api/content-types", cc.PublicContentTypes)
	r.HandleFunc("/api/cast", cc.PublicCastList)

	r.HandleFunc("/api/v1/cms/banners", cc.PublicBanners)
	r.HandleFunc("/api/v1/cms/sections", cc.PublicSections)
	r.HandleFunc("/api/v1/categories", cc.PublicCategories)
	r.HandleFunc("/api/v1/categories/", cc.PublicCategoryContent)
	r.HandleFunc("/api/v1/genres", cc.PublicGenres)
	r.HandleFunc("/api/v1/genres/", h.GenreContentHandler)
	r.HandleFunc("/api/v1/languages", cc.PublicLanguages)
	r.HandleFunc("/api/v1/content-types", cc.PublicContentTypes)
	r.HandleFunc("/api/v1/cast", cc.PublicCastList)

	// Live Channels & Events (Public)
	r.HandleFunc("/api/v1/live/channels", lch.List)
	r.HandleFunc("GET /api/v1/live/channels/{id}/playback", lch.Playback)
	r.HandleFunc("GET /api/v1/live/channels/{id}/embed", func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("view", "embed")
		lch.Playback(w, r)
	})
	r.HandleFunc("/api/live/channels", lch.List)
	r.HandleFunc("/live/channels", lch.List)
	r.HandleFunc("/api/v1/live/channels/create", lch.Create)
	r.HandleFunc("/api/live/channels/create", lch.Create)
	r.HandleFunc("/live/channels/create", lch.Create)
	r.HandleFunc("/api/v1/live/events", leh.List)
	r.HandleFunc("/api/live/events", leh.List)
	r.HandleFunc("/live/events", leh.List)

	// Home Content / Intro Video / Portal Banners / Legal Pages (Public)
	r.HandleFunc("/api/v1/home", h.HomeContentList)
	r.HandleFunc("/api/v1/home/intro-video", cc.HomeIntroVideo)
	r.HandleFunc("/api/v1/home/intro-video/", h.HomeCreateIntroVideo)
	r.HandleFunc("/api/v1/home/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/api/v1/home/portal-banners/", h.HomeCreatePortalBanner)
	r.HandleFunc("/api/v1/home/sections", h.HomeSections)
	r.HandleFunc("/api/v1/home/content", h.HomeContentList)

	r.HandleFunc("/api/home", h.HomeContentList)
	r.HandleFunc("/api/home/intro-video", cc.HomeIntroVideo)
	r.HandleFunc("/api/home/intro-video/", h.HomeCreateIntroVideo)
	r.HandleFunc("/api/home/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/api/home/portal-banners/", h.HomeCreatePortalBanner)
	r.HandleFunc("/api/home/sections", h.HomeSections)
	r.HandleFunc("/api/home/content", h.HomeContentList)

	r.HandleFunc("/api/v1/cms/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/api/v1/cms/portal-banners/", h.HomeCreatePortalBanner)
	r.HandleFunc("/api/cms/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/api/cms/portal-banners/", h.HomeCreatePortalBanner)
	r.HandleFunc("/cms/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/cms/portal-banners/", h.HomeCreatePortalBanner)

	r.HandleFunc("/api/v1/legal", cc.PublicLegal)
	r.HandleFunc("/api/v1/legal/", cc.PublicLegal)
	r.HandleFunc("/api/legal", cc.PublicLegal)
	r.HandleFunc("/api/legal/", cc.PublicLegal)
	r.HandleFunc("/legal", cc.PublicLegal)
	r.HandleFunc("/legal/", cc.PublicLegal)

	r.HandleFunc("/api/v1/sections", cc.PublicSections)
	r.HandleFunc("/api/sections", cc.PublicSections)
	r.HandleFunc("/sections", cc.PublicSections)

	r.HandleFunc("/api/v1/intro-video/active", cc.HomeIntroVideo)
	r.HandleFunc("/api/v1/cms/intro-video/active", cc.HomeIntroVideo)
	r.HandleFunc("/api/cms/intro-video/active", cc.HomeIntroVideo)
	r.HandleFunc("/cms/intro-video/active", cc.HomeIntroVideo)
	r.HandleFunc("/api/intro-video/active", cc.HomeIntroVideo)
	r.HandleFunc("/intro-video/active", cc.HomeIntroVideo)
	r.HandleFunc("/api/v1/intro-video/create", ivh.Create)
	r.HandleFunc("/api/intro-video/create", ivh.Create)
	r.HandleFunc("/intro-video/create", ivh.Create)
	r.HandleFunc("/api/v1/intro-video/activate", ivh.Activate)
	r.HandleFunc("/api/intro-video/activate", ivh.Activate)
	r.HandleFunc("/intro-video/activate", ivh.Activate)

	r.HandleFunc("/api/v1/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/api/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/portal-banners", cc.HomePortalBanners)
	r.HandleFunc("/api/v1/portal-banners/create", pbh.Create)
	r.HandleFunc("/api/portal-banners/create", pbh.Create)
	r.HandleFunc("/portal-banners/create", pbh.Create)
	r.HandleFunc("/api/v1/portal-banners/toggle", pbh.ToggleStatus)
	r.HandleFunc("/api/portal-banners/toggle", pbh.ToggleStatus)
	r.HandleFunc("/portal-banners/toggle", pbh.ToggleStatus)
}
