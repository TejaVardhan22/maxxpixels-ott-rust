package api

import (
	"strings"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/maxxpixels/go-monolith/internal/models"
)

// AdminListMoviesHandler responds to GET /admin/movies
func AdminListMoviesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	offset := (page - 1) * size

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var total int64
	sqlDB.QueryRow("SELECT COUNT(*) FROM contents").Scan(&total)

	rows, err := sqlDB.Query(
		"SELECT id, title, slug, content_type, status, poster_url, landscape_image_url, created_at FROM contents ORDER BY created_at DESC LIMIT $1 OFFSET $2",
		size, offset,
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var items []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, slug, contentType, status, posterURL, landscapeImage string
		var createdAt sql.NullTime
		if err := rows.Scan(&id, &title, &slug, &contentType, &status, &posterURL, &landscapeImage, &createdAt); err != nil {
			continue
		}
		items = append(items, map[string]interface{}{
			"id":             id,
			"title":          title,
			"slug":           slug,
			"content_type":   contentType,
			"status":         status,
			"poster_url":     posterURL,
			"landscape_image": landscapeImage,
			"created_at":     createdAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content":        items,
		"page":           page,
		"size":           size,
		"total_elements": total,
		"total_pages":    (total + int64(size) - 1) / int64(size),
		"last":           int64(offset+len(items)) >= total,
	})
}

// AdminCreateMovieHandler responds to POST /admin/movies
func AdminCreateMovieHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var newID int64
	err = sqlDB.QueryRow(
		`INSERT INTO contents (title, slug, content_type, type, status, poster_url, landscape_image_url, banner_image_url, trailer_url, description, age_rating, duration_seconds, release_year, is_premium, is_featured, is_trending, is_original, original_language_code, production_name, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, NOW(), NOW())
		 RETURNING id`,
		body["title"], body["slug"], body["content_type"], body["type"],
		body["status"], body["poster_url"], body["landscape_image_url"],
		body["banner_image_url"], body["trailer_url"], body["description"],
		body["age_rating"], body["duration_seconds"], body["release_year"],
		body["is_premium"], body["is_featured"], body["is_trending"],
		body["is_original"], body["language"], body["genres"],
		body["production_house"],
	).Scan(&newID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create movie: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    newID,
		"status": "created",
	})
}

// AdminUpdateMovieHandler responds to PUT /admin/movies/:id
func AdminUpdateMovieHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", 405)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path,"/"), "/")
	idStr := parts[len(parts)-1]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid movie id", 400)
		return
	}

	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	fields := []string{}
	args := []interface{}{}
	argIdx := 1

	for k, v := range body {
		if k == "id" || k == "created_at" {
			continue
		}
		fields = append(fields, fmt.Sprintf("%s = $%d", k, argIdx))
		args = append(args, v)
		argIdx++
	}

	if len(fields) == 0 {
		http.Error(w, "no fields to update", 400)
		return
	}

	fields = append(fields, "updated_at = NOW()")
	args = append(args, id)

	setClause := ""
	for i, f := range fields {
		if i > 0 {
			setClause += ", "
		}
		setClause += f
	}

	query := fmt.Sprintf("UPDATE contents SET %s WHERE id = $%d", setClause, argIdx)

	_, err = sqlDB.Exec(query, args...)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to update movie: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "updated",
	})
}

// AdminUpdateMovieStatusHandler responds to POST /admin/movies/:id/status
func AdminUpdateMovieStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Path[len("/admin/movies/"):]
	if idStr == "" {
		http.Error(w, "movie id required", 400)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid movie id", 400)
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	_, err = sqlDB.Exec(
		"UPDATE contents SET status = $1, updated_at = NOW() WHERE id = $2",
		body.Status, id,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to update status: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": body.Status,
	})
}

// AdminListSeriesHandler responds to GET /admin/series
func AdminListSeriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	offset := (page - 1) * size

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var total int64
	sqlDB.QueryRow("SELECT COUNT(*) FROM series").Scan(&total)

	rows, err := sqlDB.Query(`
		SELECT s.id, COALESCE(s.content_id,0), COALESCE(s.total_seasons,0), COALESCE(s.total_episodes,0), COALESCE(s.is_ongoing,false),
		       COALESCE(c.title,''), COALESCE(c.slug,''), COALESCE(c.status,''), COALESCE(c.poster_url,''), COALESCE(c.landscape_image_url,''), COALESCE(c.banner_image_url,''), c.created_at
		FROM series s LEFT JOIN contents c ON c.id = s.content_id
		ORDER BY s.id DESC LIMIT $1 OFFSET $2`, size, offset)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	items := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, contentID int64
		var totalSeasons, totalEpisodes int
		var isOngoing bool
		var title, slug, status, posterURL, landscapeImage, bannerImage string
		var createdAt sql.NullTime
		if err := rows.Scan(&id, &contentID, &totalSeasons, &totalEpisodes, &isOngoing, &title, &slug, &status, &posterURL, &landscapeImage, &bannerImage, &createdAt); err != nil {
			continue
		}
		items = append(items, map[string]interface{}{
			"id": id, "content_id": contentID, "total_seasons": totalSeasons, "total_episodes": totalEpisodes, "is_ongoing": isOngoing,
			"title": title, "slug": slug, "content_type": "SERIES", "status": status,
			"poster_url": posterURL, "landscape_image": landscapeImage, "banner_image": bannerImage,
			"created_at": createdAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content":        items,
		"page":           page,
		"size":           size,
		"total_elements": total,
		"total_pages":    (total + int64(size) - 1) / int64(size),
		"last":           int64(offset+len(items)) >= total,
	})
}

// AdminCreateSeriesHandler responds to POST /admin/series
func AdminCreateSeriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var newID int64
	err = sqlDB.QueryRow(
		`INSERT INTO series (title, slug, content_type, status, poster_url, landscape_image_url, banner_image_url, description, age_rating, is_premium, is_featured, is_trending, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), NOW())
		 RETURNING id`,
		body["title"], body["slug"], body["content_type"], body["status"],
		body["poster_url"], body["landscape_image_url"], body["banner_image_url"],
		body["description"], body["age_rating"], body["is_premium"],
		body["is_featured"], body["is_trending"],
	).Scan(&newID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create series: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    newID,
		"status": "created",
	})
}

// AdminListBannersHandler responds to GET /admin/banners
func AdminListBannersHandler(w http.ResponseWriter, r *http.Request) {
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
		"SELECT id, image_url, mobile_image_url, title, subtitle, target_url, placement, display_order, is_active, created_at FROM banners ORDER BY display_order",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var banners []models.Banner
	for rows.Next() {
		var b models.Banner
		var displayOrder int
		var createdAt sql.NullTime
		if err := rows.Scan(&b.ID, &b.ImageURL, &b.MobileURL, &b.Title, &b.Subtitle, &b.TargetURL, &b.Placement, &displayOrder, &b.IsActive, &createdAt); err != nil {
			continue
		}
		b.DisplayOrder = displayOrder
		if createdAt.Valid {
			b.CreatedAt = createdAt.Time
		}
		b.ImageURL = normalizeMediaURL(b.ImageURL)
		if b.MobileURL != "" { b.MobileURL = normalizeMediaURL(b.MobileURL) }
		banners = append(banners, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"banners": banners,
	})
}

// AdminCreateBannerHandler responds to POST /admin/banners
func AdminCreateBannerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var newID int64
	err = sqlDB.QueryRow(
		`INSERT INTO banners (image_url, mobile_image_url, title, subtitle, target_url, placement, display_order, is_active, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		 RETURNING id`,
		body["image_url"], body["mobile_image_url"], body["title"],
		body["subtitle"], body["target_url"], body["placement"],
		body["display_order"], body["is_active"],
	).Scan(&newID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create banner: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    newID,
		"status": "created",
	})
}

// AdminListCategoriesHandler responds to GET /admin/categories
func AdminListCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, name, image_url FROM categories ORDER BY name")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	categories := make([]models.CategoryResponse, 0)
	for rows.Next() {
		var c models.CategoryResponse
		var image sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &image); err != nil {
			continue
		}
		if image.Valid {
			c.Image = &image.String
		}
		categories = append(categories, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"categories": categories,
	})
}

// AdminListGenresHandler responds to GET /admin/genres
func AdminListGenresHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, name FROM genres ORDER BY name")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	genres := make([]models.GenreResponse, 0)
	for rows.Next() {
		var g models.GenreResponse
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			continue
		}
		genres = append(genres, g)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"genres": genres,
	})
}

// AdminListPlansHandler responds to GET /admin/plans
func AdminListPlansHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(`SELECT id, code, name, COALESCE(description,''), billing_period, COALESCE(duration_days,30), price, COALESCE(currency,'INR'),
		COALESCE(max_concurrent_streams,2), COALESCE(max_devices,4), COALESCE(max_resolution,'FHD_1080P'), COALESCE(max_video_quality,'FHD_1080P'),
		COALESCE(ads_enabled,false), COALESCE(downloads_enabled,true), COALESCE(is_active,true), COALESCE(is_popular,false),
		COALESCE(is_autopay_eligible,false), COALESCE(razorpay_plan_id,''), created_at, updated_at
		FROM plans ORDER BY id`)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	plans := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var code, name, description, billingPeriod, currency, maxResolution, maxVideoQuality, razorpayPlanID string
		var durationDays, maxStreams, maxDevices int
		var price float64
		var adsEnabled, downloadsEnabled, isActive, isPopular, isAutopayEligible bool
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(&id, &code, &name, &description, &billingPeriod, &durationDays, &price, &currency,
			&maxStreams, &maxDevices, &maxResolution, &maxVideoQuality,
			&adsEnabled, &downloadsEnabled, &isActive, &isPopular,
			&isAutopayEligible, &razorpayPlanID, &createdAt, &updatedAt); err != nil {
			continue
		}
		plans = append(plans, map[string]interface{}{
			"id": id, "code": code, "name": name, "description": description,
			"billing_period": billingPeriod, "duration_days": durationDays, "price": price, "currency": currency,
			"max_concurrent_streams": maxStreams, "max_devices": maxDevices, "max_resolution": maxResolution, "max_video_quality": maxVideoQuality,
			"ads_enabled": adsEnabled, "downloads_enabled": downloadsEnabled, "is_active": isActive, "is_popular": isPopular,
			"is_autopay_eligible": isAutopayEligible, "razorpay_plan_id": razorpayPlanID,
			"created_at": createdAt.Time, "updated_at": updatedAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"plans": plans,
	})
}

// AdminListCouponsHandler responds to GET /admin/coupons
func AdminListCouponsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(`SELECT id, code, COALESCE(discount_type,''), COALESCE(discount_value,0), COALESCE(discount_percent,0),
		COALESCE(minimum_amount, min_order_amount, 0), COALESCE(max_discount_amount, max_discount, 0),
		usage_limit, COALESCE(used_count, current_uses, 0), valid_until, COALESCE(is_active,true), created_at
		FROM coupons ORDER BY created_at DESC`)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	coupons := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var code, discountType string
		var discountValue, discountPercent, minAmount, maxDiscount float64
		var usageLimit *int
		var usageCount int
		var validUntil, createdAt sql.NullTime
		var isActive bool
		if err := rows.Scan(&id, &code, &discountType, &discountValue, &discountPercent, &minAmount, &maxDiscount, &usageLimit, &usageCount, &validUntil, &isActive, &createdAt); err != nil {
			continue
		}
		coupons = append(coupons, map[string]interface{}{
			"id": id, "code": code, "discount_type": discountType, "discount_value": discountValue, "discount_percent": discountPercent,
			"minimum_amount": minAmount, "max_discount": maxDiscount, "usage_limit": usageLimit, "usage_count": usageCount,
			"valid_until": validUntil.Time, "is_active": isActive, "created_at": createdAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"coupons": coupons,
	})
}

// AdminListProducerProfilesHandler responds to GET /admin/producers
func AdminListProducerProfilesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(`SELECT id, user_id, COALESCE(email,''), COALESCE(phone,''), COALESCE(company_name,''), COALESCE(agreement_url,''), COALESCE(agreement_status,''), COALESCE(status,''), created_at, updated_at
		FROM producer_profiles ORDER BY created_at DESC`)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	producers := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, userID int64
		var email, phone, companyName, agreementURL, agreementStatus, status string
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(&id, &userID, &email, &phone, &companyName, &agreementURL, &agreementStatus, &status, &createdAt, &updatedAt); err != nil {
			continue
		}
		producers = append(producers, map[string]interface{}{
			"id": id, "user_id": userID, "email": email, "phone": phone,
			"company_name": companyName, "production_name": companyName,
			"agreement_url": agreementURL, "agreement_status": agreementStatus, "status": status,
			"created_at": createdAt.Time, "updated_at": updatedAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"producers": producers,
	})
}

// AdminListSettingsHandler responds to GET /admin/settings
func AdminListSettingsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT key, value FROM system_settings")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var settings []map[string]interface{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			continue
		}
		settings = append(settings, map[string]interface{}{
			"key":   key,
			"value": value,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"settings": settings,
	})
}

func AdminUpdateSettingsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB()
	if err != nil { http.Error(w, "database not available", 500); return }
	// accept {"key":"k","value":"v"} or {"settings":{...}} or flat map
	if k, ok := body["key"].(string); ok {
		v := fmt.Sprint(body["value"])
		_, err = sqlDB.Exec(`INSERT INTO system_settings (key, value) VALUES ($1,$2) ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value`, k, v)
		if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	} else {
		items, _ := body["settings"].(map[string]interface{})
		if items == nil { items = body }
		for k, v := range items {
			if k == "settings" { continue }
			_, _ = sqlDB.Exec(`INSERT INTO system_settings (key, value) VALUES ($1,$2) ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value`, k, fmt.Sprint(v))
		}
	}
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"updated"})
}

func AdminSettingsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet { AdminListSettingsHandler(w,r); return }
	AdminUpdateSettingsHandler(w,r)
}


func AdminUpdateBannerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	var b map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`UPDATE banners SET image_url=COALESCE($1,image_url), mobile_image_url=COALESCE($2,mobile_image_url), title=COALESCE($3,title), subtitle=COALESCE($4,subtitle), target_url=COALESCE($5,target_url), placement=COALESCE($6,placement), display_order=COALESCE($7,display_order), is_active=COALESCE($8,is_active) WHERE id=$9`,
		b["image_url"], b["mobile_image_url"], b["title"], b["subtitle"], b["target_url"], b["placement"], b["display_order"], b["is_active"], id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"updated"})
}
func AdminDeleteBannerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM banners WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}
func AdminBannersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { AdminCreateBannerHandler(w,r); return }
	AdminListBannersHandler(w,r)
}
func AdminBannerItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete { AdminDeleteBannerHandler(w,r); return }
	if r.Method == http.MethodPut || r.Method == http.MethodPatch { AdminUpdateBannerHandler(w,r); return }
	if r.Method == http.MethodPost { AdminCreateBannerHandler(w,r); return }
	http.Error(w, "method not allowed", 405)
}


func AdminDeleteMovieHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	parts := strings.Split(strings.Trim(r.URL.Path,"/"), "/")
	idStr := parts[len(parts)-1]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM contents WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}

func AdminMovieItemHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/status") { AdminUpdateMovieStatusHandler(w,r); return }
	if r.Method == http.MethodDelete { AdminDeleteMovieHandler(w,r); return }
	if r.Method == http.MethodPut || r.Method == http.MethodPatch { AdminUpdateMovieHandler(w,r); return }
	if r.Method == http.MethodPost { AdminCreateMovieHandler(w,r); return }
	AdminListMoviesHandler(w,r)
}


func AdminDeleteSeriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	parts := strings.Split(strings.Trim(r.URL.Path,"/"), "/")
	idStr := parts[len(parts)-1]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil { http.Error(w, "invalid id", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM series WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}

func AdminSeriesItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete { AdminDeleteSeriesHandler(w,r); return }
	if r.Method == http.MethodPost { AdminCreateSeriesHandler(w,r); return }
	AdminListSeriesHandler(w,r)
}


func AdminAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"audit_logs":[]interface{}{}, "items":[]interface{}{}, "total":0})
}


func AdminStorageUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(w).Encode(map[string]interface{}{"error":"storage upload not implemented in monolith yet"})
}


func AdminSettingsGroupHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"settings":[]interface{}{}})
}
func AdminSettingsHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"history":[]interface{}{}})
}
func AdminSettingsRollbackHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok"})
}
func AdminSettingsTestConnectionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok","message":"stub"})
}


func AdminContentSubmissionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"submissions":[]interface{}{}, "items":[]interface{}{}, "total":0})
}
func AdminContentSubmissionReviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok"})
}
func GeneralSettingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(getSettingsFromDB())
}
func ProducerSubmitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"submitted"})
}
