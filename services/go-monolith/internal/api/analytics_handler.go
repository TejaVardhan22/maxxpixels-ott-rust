package api

import (
	"encoding/json"
	"net/http"
)

// AnalyticsOverviewHandler responds to GET /api/v1/analytics/overview
func AnalyticsOverviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var totalUsers, totalContent, totalViews, totalRevenue int64
	sqlDB.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	sqlDB.QueryRow("SELECT COUNT(*) FROM contents WHERE status = 'PUBLISHED'").Scan(&totalContent)
	sqlDB.QueryRow("SELECT COALESCE(SUM(view_count), 0) FROM contents").Scan(&totalViews)
	sqlDB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payment_orders WHERE status = 'COMPLETED'").Scan(&totalRevenue)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_users":     totalUsers,
		"total_content":   totalContent,
		"total_views":     totalViews,
		"total_revenue":   totalRevenue,
		"currency":        "INR",
	})
}

// AnalyticsRevenueHandler responds to GET /api/v1/analytics/revenue
func AnalyticsRevenueHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT DATE(created_at) as date, SUM(amount) as revenue FROM payment_orders WHERE status = 'COMPLETED' GROUP BY DATE(created_at) ORDER BY date DESC LIMIT 30",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var revenue []map[string]interface{}
	for rows.Next() {
		var date, revenueStr string
		if err := rows.Scan(&date, &revenueStr); err != nil {
			continue
		}
		revenue = append(revenue, map[string]interface{}{
			"date":    date,
			"revenue": revenueStr,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"revenue": revenue,
	})
}

// AnalyticsContentHandler responds to GET /api/v1/analytics/content
func AnalyticsContentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT title, view_count FROM contents ORDER BY view_count DESC LIMIT 10",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var topContent []map[string]interface{}
	for rows.Next() {
		var title string
		var viewCount int64
		if err := rows.Scan(&title, &viewCount); err != nil {
			continue
		}
		topContent = append(topContent, map[string]interface{}{
			"title":      title,
			"view_count": viewCount,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"top_content": topContent,
	})
}

// AnalyticsUsersHandler responds to GET /api/v1/analytics/users
func AnalyticsUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var totalUsers, activeUsers, newUsers int64
	sqlDB.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	sqlDB.QueryRow("SELECT COUNT(*) FROM users WHERE created_at > NOW() - INTERVAL '30 days'").Scan(&newUsers)
	sqlDB.QueryRow("SELECT COUNT(DISTINCT user_id) FROM watch_history WHERE created_at > NOW() - INTERVAL '30 days'").Scan(&activeUsers)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_users":   totalUsers,
		"active_users":  activeUsers,
		"new_users_30d": newUsers,
	})
}
