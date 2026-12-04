package routes

import (
	"net/http"

	h "github.com/maxxpixels/go-monolith/internal/handler"
	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/internal/wire"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

func registerAdminRoutes(r *http.ServeMux, c *wire.Container) {
	ops := c.AdminOpsController
	cat := c.CatalogController
	ana := c.AnalyticsController
	set := c.SettingsController
	ads := c.AdsController
	bh := c.BannerHandler
	avh := c.AnalyticsV2Handler
	mvh := c.MarketingV2Handler
	ssh := c.SystemSettingHandler
	adh := c.AdHandler

	// Health & Observability
	for _, p := range []string{"/health", "/api/health", "/api/v1/health", "/ping", "/api/ping", "/api/v1/ping"} {
		r.HandleFunc(p, h.HealthHandler)
	}

	// Settings (Public & Admin & v2)
	for _, p := range []string{"/settings", "/api/settings", "/api/v1/settings", "/settings/public", "/api/settings/public", "/api/v1/settings/public"} {
		r.HandleFunc(p, set.PublicSettings)
	}
	for _, pfx := range []string{"/admin/settings", "/api/admin/settings", "/api/v1/admin/settings"} {
		r.HandleFunc(pfx, set.AdminSettings)
		r.HandleFunc(pfx+"/", set.AdminSettings)
	}
	r.HandleFunc("/api/v1/system-settings", ssh.List)
	r.HandleFunc("/api/system-settings", ssh.List)
	r.HandleFunc("/system-settings", ssh.List)
	r.HandleFunc("/api/v1/system-settings/get", ssh.Get)
	r.HandleFunc("/api/system-settings/get", ssh.Get)
	r.HandleFunc("/system-settings/get", ssh.Get)
	r.HandleFunc("/api/v1/system-settings/set", ssh.Set)
	r.HandleFunc("/api/system-settings/set", ssh.Set)
	r.HandleFunc("/system-settings/set", ssh.Set)
	r.HandleFunc("/api/v1/general_setting", h.GeneralSetting)
	r.HandleFunc("/api/general_setting", h.GeneralSetting)

	// Admin Movies & Series & Live
	r.HandleFunc("/admin/movies", cat.AdminMoviesList)
	r.HandleFunc("/admin/movies/", cat.AdminMoviesItem)
	r.HandleFunc("/api/admin/movies", cat.AdminMoviesList)
	r.HandleFunc("/api/admin/movies/", cat.AdminMoviesItem)
	r.HandleFunc("/api/v1/admin/movies", cat.AdminMoviesList)
	r.HandleFunc("/api/v1/admin/movies/", cat.AdminMoviesItem)

	for _, pfx := range []string{"/admin/series", "/api/admin/series", "/api/v1/admin/series"} {
		r.HandleFunc(pfx, cat.AdminSeries)
		r.HandleFunc(pfx+"/", cat.AdminSeries)
	}
	for _, pfx := range []string{"/admin/live/channels", "/api/admin/live/channels", "/api/v1/admin/live/channels"} {
		r.HandleFunc(pfx, cat.AdminLiveChannels)
		r.HandleFunc(pfx+"/", cat.AdminLiveChannels)
	}
	for _, pfx := range []string{"/admin/live/events", "/api/admin/live/events", "/api/v1/admin/live/events"} {
		r.HandleFunc(pfx, cat.AdminLiveEvents)
		r.HandleFunc(pfx+"/", cat.AdminLiveEvents)
	}

	// Admin Operations, Platform, Security, Analytics, Users
	r.HandleFunc("GET /api/v1/admin/session", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]bool{"allowed": true})
	})
	for _, pfx := range []string{"/admin", "/api/admin", "/api/v1/admin"} {
		r.HandleFunc(pfx+"/platform/admins", ops.AdminPlatformAdmins)
		r.HandleFunc(pfx+"/platform/admins/", ops.AdminPlatformAdmins)
		r.HandleFunc(pfx+"/platform/overview", ops.AdminPlatformOverview)
		r.HandleFunc(pfx+"/platform/maintenance", ops.AdminPlatformMaintenance)
		r.HandleFunc(pfx+"/outbox", ops.AdminOutbox)
		r.HandleFunc(pfx+"/outbox/", ops.AdminOutbox)
		r.HandleFunc(pfx+"/drm/rules", ops.AdminDRMRules)
		r.HandleFunc(pfx+"/drm/rules/", ops.AdminDRMRules)
		r.HandleFunc(pfx+"/logs", ops.AdminServiceLogs)
		r.HandleFunc(pfx+"/error-logs", ops.AdminAppErrorLogs)
		r.HandleFunc(pfx+"/audit-logs", ops.AdminSecurityAuditLogs)
		r.HandleFunc(pfx+"/security/audit-logs", ops.AdminSecurityAuditLogs)
		r.HandleFunc(pfx+"/security/roles", ops.AdminSecurityRoles)
		r.HandleFunc(pfx+"/security/roles/", ops.AdminSecurityRoles)
		r.HandleFunc(pfx+"/security/matrix", ops.AdminSecurityMatrix)
		r.HandleFunc(pfx+"/security/settings", ops.AdminSecuritySettings)
		r.HandleFunc(pfx+"/producers/mfa-policy", ops.AdminProducerMFA)
		r.HandleFunc(pfx+"/producers/accounts/{userID}/mfa-policy", ops.AdminProducerAccountMFA)
		r.HandleFunc(pfx+"/analytics/dashboard", ana.AdminDashboard)
		r.HandleFunc(pfx+"/analytics/dashboard-live", ana.AdminDashboardLive)
		r.HandleFunc(pfx+"/analytics/live", ana.AdminAnalyticsLive)
		r.HandleFunc(pfx+"/analytics/realtime", ana.AdminAnalyticsLive)
		r.HandleFunc(pfx+"/analytics", ana.AdminAnalytics)
		r.HandleFunc(pfx+"/dashboard/ops-chat", ops.AdminOpsChat)
		r.HandleFunc(pfx+"/devices", ops.AdminDevices)
		r.HandleFunc(pfx+"/devices/", ops.AdminDevices)
		r.HandleFunc(pfx+"/notifications/devices", h.AdminNotificationDevices)
		r.HandleFunc(pfx+"/users", ops.AdminUsers)
		r.HandleFunc(pfx+"/users/", ops.AdminUsers)

		// Admin CMS
		r.HandleFunc(pfx+"/cms/banners", cat.AdminSimpleCRUD("banners", service.BannerCols))
		r.HandleFunc(pfx+"/cms/banners/", cat.AdminSimpleCRUD("banners", service.BannerCols))
		r.HandleFunc(pfx+"/portal-banners", cat.AdminSimpleCRUD("portal_banners", service.PortalBannerCols))
		r.HandleFunc(pfx+"/portal-banners/", cat.AdminSimpleCRUD("portal_banners", service.PortalBannerCols))
		r.HandleFunc(pfx+"/cms/sections", cat.AdminSections)
		r.HandleFunc(pfx+"/cms/sections/", cat.AdminSections)
		r.HandleFunc(pfx+"/intro-video", cat.AdminIntroVideo)
		r.HandleFunc(pfx+"/intro-video/", cat.AdminIntroVideo)
		r.HandleFunc(pfx+"/legal", cat.AdminLegal)
		r.HandleFunc(pfx+"/legal/", cat.AdminLegal)

		// Admin Taxonomies & Cast
		r.HandleFunc(pfx+"/categories", cat.AdminTaxonomy("categories"))
		r.HandleFunc(pfx+"/categories/", cat.AdminTaxonomyItem("categories", "id"))
		r.HandleFunc(pfx+"/genres", cat.AdminTaxonomy("genres"))
		r.HandleFunc(pfx+"/genres/", cat.AdminTaxonomyItem("genres", "id"))
		r.HandleFunc(pfx+"/languages", cat.AdminTaxonomy("languages"))
		r.HandleFunc(pfx+"/languages/", cat.AdminTaxonomyItem("languages", "id"))
		r.HandleFunc(pfx+"/content-types", cat.AdminTaxonomy("content_types"))
		r.HandleFunc(pfx+"/content-types/", cat.AdminTaxonomyItem("content_types", "id"))
		r.HandleFunc(pfx+"/cast", cat.AdminCast)
		r.HandleFunc(pfx+"/cast/", cat.AdminCastItem)
	}

	r.HandleFunc("/admin/banners", bh.CreateBanner)
	r.HandleFunc("/admin/banners/", h.BannerItemHandler)
	r.HandleFunc("/api/admin/banners", bh.CreateBanner)
	r.HandleFunc("/api/admin/banners/", h.BannerItemHandler)
	r.HandleFunc("/api/v1/admin/banners", bh.CreateBanner)
	r.HandleFunc("/api/v1/admin/banners/", h.BannerItemHandler)

	// Notifications, Activity Logs & Backups
	for _, pfx := range []string{"/admin/notifications", "/api/admin/notifications", "/api/v1/admin/notifications"} {
		r.HandleFunc(pfx, ops.AdminNotifications)
		r.HandleFunc(pfx+"/", ops.AdminNotifications)
	}
	for _, pfx := range []string{"/admin/activity-logs", "/api/admin/activity-logs", "/api/v1/admin/activity-logs"} {
		r.HandleFunc(pfx, ops.AdminActivityLogs)
	}
	for _, pfx := range []string{"/logs/client-error", "/api/logs/client-error", "/api/v1/logs/client-error"} {
		r.HandleFunc(pfx, ops.RecordClientErrorLog)
	}
	for _, pfx := range []string{"/admin/backup", "/api/admin/backup", "/api/v1/admin/backup"} {
		r.HandleFunc(pfx, ops.AdminBackup)
		r.HandleFunc(pfx+"/", ops.AdminBackup)
	}
	r.HandleFunc("/api/v1/notifications", ops.UserNotifications)
	r.HandleFunc("/api/v1/notifications/unread-count", ops.UserNotifications)
	r.HandleFunc("/api/v1/notifications/read-all", ops.UserNotifications)
	r.HandleFunc("/api/v1/notifications/mark-all-read", ops.UserNotifications)
	r.HandleFunc("/api/v1/notifications/", ops.UserNotifications)
	r.HandleFunc("/api/v1/notifications/read/", ops.UserNotifications)
	r.HandleFunc("/api/notifications", ops.UserNotifications)
	r.HandleFunc("/api/notifications/unread-count", ops.UserNotifications)
	r.HandleFunc("/api/notifications/read-all", ops.UserNotifications)
	r.HandleFunc("/api/notifications/mark-all-read", ops.UserNotifications)
	r.HandleFunc("/api/notifications/", ops.UserNotifications)
	r.HandleFunc("/api/notifications/read/", ops.UserNotifications)
	r.HandleFunc("/notifications", ops.UserNotifications)
	r.HandleFunc("/notifications/", ops.UserNotifications)

	// Analytics (public aliases & admin & v2)
	for _, p := range []string{"/api/v1/analytics/event", "/api/analytics/event"} {
		r.HandleFunc(p, ana.RecordAnalyticsEvent)
	}
	for _, p := range []string{"/api/v1/investor/dashboard", "/api/investor/dashboard", "/investor/dashboard"} {
		r.HandleFunc(p, ana.InvestorDashboard)
	}
	for _, p := range []string{"/api/v1/analytics/overview", "/api/v1/analytics/revenue", "/api/v1/analytics/content", "/api/v1/analytics/users", "/api/analytics/overview", "/api/analytics/revenue", "/api/analytics/content", "/api/analytics/users"} {
		r.HandleFunc(p, ana.AdminAnalytics)
	}
	r.HandleFunc("/api/v1/analytics/record-view", avh.RecordView)
	r.HandleFunc("/api/analytics/record-view", avh.RecordView)
	r.HandleFunc("/analytics/record-view", avh.RecordView)
	r.HandleFunc("/api/v1/analytics/aggregate", avh.Aggregate)
	r.HandleFunc("/api/analytics/aggregate", avh.Aggregate)
	r.HandleFunc("/analytics/aggregate", avh.Aggregate)

	// Marketing
	for _, pfx := range []string{"/admin/marketing", "/api/admin/marketing", "/api/v1/admin/marketing"} {
		r.HandleFunc(pfx+"/agents", ops.AdminMarketing)
		r.HandleFunc(pfx+"/agents/", ops.AdminMarketing)
		r.HandleFunc(pfx+"/", ops.AdminMarketing)
	}
	r.HandleFunc("/api/v1/marketing/agents", h.MarketingAgents)
	r.HandleFunc("/api/v1/marketing/agents/", h.MarketingCreateAgent)
	r.HandleFunc("/api/v1/marketing/members", h.MarketingMembers)
	r.HandleFunc("/api/v1/marketing/validate", h.MarketingValidate)
	r.HandleFunc("/api/marketing/agents", h.MarketingAgents)
	r.HandleFunc("/api/marketing/agents/", h.MarketingCreateAgent)
	r.HandleFunc("/api/marketing/members", h.MarketingMembers)
	r.HandleFunc("/api/marketing/validate", h.MarketingValidate)
	r.HandleFunc("/api/v1/marketing/v2/agents", mvh.Create)
	r.HandleFunc("/api/marketing/v2/agents", mvh.Create)
	r.HandleFunc("/marketing/v2/agents", mvh.Create)
	r.HandleFunc("/api/v1/marketing/v2/validate", mvh.Validate)
	r.HandleFunc("/api/marketing/v2/validate", mvh.Validate)
	r.HandleFunc("/marketing/v2/validate", mvh.Validate)

	// Ads (Admin + Public Queue + v2 + ads.txt)
	for _, pfx := range []string{"/admin/ads", "/api/admin/ads", "/api/v1/admin/ads"} {
		r.HandleFunc(pfx, ads.AdminAdsRouter)
		r.HandleFunc(pfx+"/", ads.AdminAdsRouter)
	}
	for _, p := range []string{"/ads/queue", "/api/ads/queue", "/api/v1/ads/queue"} {
		r.HandleFunc(p, ads.PublicAdQueue)
	}
	for _, p := range []string{
		"/ads/events", "/api/ads/events", "/api/v1/ads/events",
		"/ads/track", "/api/ads/track", "/api/v1/ads/track",
		"/record_ad_click", "/api/record_ad_click", "/api/v1/record_ad_click",
	} {
		r.HandleFunc(p, ads.TrackAdEvent)
	}
	r.HandleFunc("/ads.txt", h.AdsTxt)
	r.HandleFunc("/app-ads.txt", h.AppAdsTxt)
	r.HandleFunc("/api/ads.txt", h.AdsTxt)
	r.HandleFunc("/api/app-ads.txt", h.AppAdsTxt)
	r.HandleFunc("/api/v1/ads.txt", h.AdsTxt)
	r.HandleFunc("/api/v1/app-ads.txt", h.AppAdsTxt)
	r.HandleFunc("/api/v1/ads/config", adh.Config)
	r.HandleFunc("/api/ads/config", adh.Config)
	r.HandleFunc("/ads/config", adh.Config)
	r.HandleFunc("/api/v1/ads/event", adh.RecordEvent)
	r.HandleFunc("/api/ads/event", adh.RecordEvent)
	r.HandleFunc("/ads/event", adh.RecordEvent)

	// Admin Content Submissions & GraphQL compat
	pc := c.ProducerController
	r.HandleFunc("/api/v1/admin/content/submissions", pc.AdminContentSubmissions)
	r.HandleFunc("/api/v1/admin/content/submissions/", pc.AdminContentSubmissions)
	r.HandleFunc("/api/admin/content/submissions", pc.AdminContentSubmissions)
	r.HandleFunc("/api/admin/content/submissions/", pc.AdminContentSubmissions)
	r.HandleFunc("/admin/content/submissions", pc.AdminContentSubmissions)
	r.HandleFunc("/admin/content/submissions/", pc.AdminContentSubmissions)
	r.HandleFunc("/api/v1/graphql", h.GraphqlHandler)
	r.HandleFunc("/api/v1/graphql/playground", h.GraphqlPlayground)
	r.HandleFunc("/api/graphql", h.GraphqlHandler)
	r.HandleFunc("/api/graphql/playground", h.GraphqlPlayground)
	r.HandleFunc("/graphql", h.GraphqlHandler)
	r.HandleFunc("/graphql/playground", h.GraphqlPlayground)
}
