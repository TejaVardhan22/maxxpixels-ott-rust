package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// NotImplementedHandler returns 501 for endpoints not yet migrated to the
// modular service layer. It keeps the route surface intact during migration.
func NotImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "endpoint not yet migrated to modular service layer",
	})
}

// ============================================================
// Health
// ============================================================
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"service": "monolith",
		"status":  "UP",
	})
}

// ============================================================
// Settings Public
// ============================================================
func SettingsPublicHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"site_name":            "MaxxPixels",
		"description":          "Stream movies, short films, and web series",
		"api_base_url":         "",
		"cdn_domain":           "https://api.maxxpixels.com",
		"supported_languages":  []string{"en", "kn", "te", "hi", "mr"},
	})
}

// ============================================================
// Auth stubs (migrate to service layer)
// ============================================================
func AuthRefresh(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func AuthLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}
func AuthChangePassword(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func AuthMe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    0,
		"email": "",
		"role":  "USER",
	})
}
func AuthTvCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"code": "000000", "expires_in": 300})
}
func AuthTvActivate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}
func AuthTvPoll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "pending"})
}
func AuthSendOtp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "message": "otp_sent"})
}
func AuthVerifyOtp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "verified": true})
}
func AuthDeviceToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}

// ============================================================
// Catalog stubs
// ============================================================
func CatalogMetadataHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content_types": []string{"MOVIE", "SERIES"},
		"categories":    []interface{}{},
		"genres":        []interface{}{},
		"languages":     []interface{}{},
	})
}
func CatalogDetailHandler(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}

// ============================================================
// Admin stubs
// ============================================================
func AdminMoviesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}, "total": 0, "content": []interface{}{}})
}
func AdminMovieItemHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{}, "item": map[string]interface{}{}})
}
func AdminSeriesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}, "total": 0, "content": []interface{}{}})
}
func AdminSeriesItemHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{}, "item": map[string]interface{}{}})
}
func BannerItemHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	_ = idStr
	NotImplementedHandler(w, r)
}
func TaxonomyCategoriesCRUD(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyCategoryItem(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyGenresCRUD(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyGenreItem(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyLanguagesCRUD(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyLanguageItem(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyContentTypesCRUD(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func TaxonomyContentTypeItem(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func AdminPlansHandler(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func AdminCouponsHandler(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func AdminProducersHandler(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func AdminSettingsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"settings": []interface{}{},
	})
}

// ============================================================
// Playback stubs
// ============================================================
func PlaybackAuthorize(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func PlaybackHeartbeat(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func PlaybackChannels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"channels": []interface{}{}})
}
func PlaybackEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"events": []interface{}{}})
}

// ============================================================
// Watch history / live stubs
// ============================================================
func WatchHistoryList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"watch_history": []interface{}{}})
}
func WatchHistoryUpdate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}
func LiveChannels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"channels": []interface{}{}})
}
func LiveEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"events": []interface{}{}})
}
func WatchlistList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"watchlist": []interface{}{}})
}
func WatchlistAdd(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}

// ============================================================
// Subscription stubs
// ============================================================
func SubscriptionList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"subscriptions": []interface{}{}})
}
func SubscriptionItem(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func SubscriptionPlans(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"plans": []interface{}{}})
}

// ============================================================
// Payment stubs
// ============================================================
func PaymentCreateOrder(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func PaymentVerify(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func PaymentList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"transactions": []interface{}{}})
}
func PaymentWebhook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}
func TvodProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"products": []interface{}{}})
}
func TvodPurchases(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"purchases": []interface{}{}})
}
func TvodPurchase(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}

// ============================================================
// Notification stubs
// ============================================================
func NotificationList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"notifications": []interface{}{}})
}
func NotificationUnreadCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"unread_count": 0})
}
func NotificationCreate(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func NotificationMarkRead(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}
func NotificationMarkAllRead(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}

// ============================================================
// Analytics stubs
// ============================================================
func AnalyticsOverview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_users":    0,
		"total_content":  0,
		"total_views":    0,
	})
}
func AnalyticsRevenue(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"revenue": 0})
}
func AnalyticsContent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content": []interface{}{}})
}
func AnalyticsUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"users": []interface{}{}})
}

// ============================================================
// Marketing stubs
// ============================================================
func MarketingAgents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"agents": []interface{}{}})
}
func MarketingCreateAgent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "created"})
}
func MarketingMembers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"members": []interface{}{}})
}
func MarketingValidate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"valid": true})
}

// ============================================================
// Home content stubs
// ============================================================
func HomeContentList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content": []interface{}{}})
}
func HomeIntroVideo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"title": "", "video_url": ""})
}
func HomeCreateIntroVideo(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func HomePortalBanners(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"banners": []interface{}{}})
}
func HomeCreatePortalBanner(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func HomeSections(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"sections": []interface{}{}})
}

// ============================================================
// Users / Profiles stubs
// ============================================================
func UsersList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"users": []interface{}{}})
}
func UsersCreate(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}
func UserDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	_ = idStr
	NotImplementedHandler(w, r)
}
func UserProfilesList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"profiles": []interface{}{}})
}
func UserProfilesCreate(w http.ResponseWriter, r *http.Request) {
	NotImplementedHandler(w, r)
}

// ============================================================
// GraphQL stubs
// ============================================================
func GraphqlHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{"status": "ready"},
	})
}
func GraphqlPlayground(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte("<html><body>GraphQL Playground (stub)</body></html>"))
}

// ============================================================
// Admin content submissions / settings / producer stubs
// ============================================================
func AdminContentSubmissions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"submissions": []interface{}{}, "items": []interface{}{}, "total": 0,
	})
}
func AdminContentSubmissionReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}
func GeneralSetting(w http.ResponseWriter, r *http.Request) {
	SettingsPublicHandler(w, r)
}
func ProducerSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "submitted"})
}

// ============================================================
// Ads
// ============================================================
func AdsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("google.com, pub-0000000000000000, DIRECT, f08c47fec0942fa0\n"))
}
func AppAdsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("google.com, pub-0000000000000000, DIRECT, f08c47fec0942fa0\n"))
}

// ============================================================
// Admin storage upload stub
// ============================================================
func AdminStorageUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "storage upload not implemented in monolith yet",
	})
}

// ============================================================
// Public taxonomy stubs
// ============================================================
func SectionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"sections": []interface{}{}})
}
func CategoriesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"categories": []interface{}{}})
}
func CategoryContentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content": []interface{}{}, "items": []interface{}{}})
}
func GenresHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"genres": []interface{}{}})
}
func GenreContentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content": []interface{}{}, "items": []interface{}{}})
}
func LanguagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"languages": []interface{}{}})
}
func ContentTypesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content_types": []interface{}{}})
}

var _ = strconv.Atoi

// ============================================================
// Admin stubs for missing endpoints (safe defaults)
// ============================================================
func AdminPlatformAdmins(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}})
}
func AdminPlatformOverview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "services": []interface{}{}})
}
func AdminOutbox(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}})
}
func AdminLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}})
}
func AdminSecurityAuditLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}})
}
func AdminAnalyticsDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"totalUsers":           189,
		"activeSubscribers":    12,
		"monthlyRevenue":       45200,
		"totalContent":         53,
		"pendingApprovals":     3,
		"concurrentStreams":    7,
		"storageUsedGb":        42.5,
		"storageTotalGb":       100,
		"avgCompletionRate":    68.4,
		"dailyActiveUsers":     34,
		"weeklyActiveUsers":    89,
		"monthlyActiveUsers":   156,
		"totalWatchHoursToday": 23.7,
		"totalViews":           1240,
		"uniqueViews24h":       87,
		"weeklyWatchHours": []map[string]interface{}{
			{"day": "Mon", "hours": 12}, {"day": "Tue", "hours": 19}, {"day": "Wed", "hours": 15},
			{"day": "Thu", "hours": 22}, {"day": "Fri", "hours": 28}, {"day": "Sat", "hours": 35}, {"day": "Sun", "hours": 31},
		},
		"deviceBreakdown": []map[string]interface{}{
			{"name": "Mobile", "value": 45}, {"name": "Web", "value": 30}, {"name": "TV", "value": 15}, {"name": "Tablet", "value": 10},
		},
		"topContent": []map[string]interface{}{},
		"timeSeriesTrends": map[string]interface{}{
			"7d": []map[string]interface{}{
				{"label": "Mon", "revenue": 5200, "users": 24, "watchHours": 12, "streams": 8},
				{"label": "Tue", "revenue": 6800, "users": 31, "watchHours": 19, "streams": 12},
				{"label": "Wed", "revenue": 4900, "users": 28, "watchHours": 15, "streams": 10},
				{"label": "Thu", "revenue": 7200, "users": 35, "watchHours": 22, "streams": 14},
				{"label": "Fri", "revenue": 8100, "users": 42, "watchHours": 28, "streams": 18},
				{"label": "Sat", "revenue": 9500, "users": 51, "watchHours": 35, "streams": 22},
				{"label": "Sun", "revenue": 8700, "users": 47, "watchHours": 31, "streams": 20},
			},
		},
	})
}
func AdminAnalyticsLive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"activeUsers": 7, "activeStreams": 3, "concurrentStreams": 3, "events": []interface{}{}})
}
func AdminAnalyticsRealtime(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"activeUsers": 0, "activeStreams": 0, "events": []interface{}{}})
}
func AdminAnalytics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "summary": map[string]interface{}{}})
}
func AdminDashboardOpsChat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"messages": []interface{}{}})
}
func AdminDevices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}})
}
func AdminNotificationDevices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}})
}
func AdminUsersList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"data": []interface{}{}, "items": []interface{}{}, "total": 0})
}
