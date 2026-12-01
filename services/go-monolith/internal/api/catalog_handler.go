package api

import (
	"strings"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/maxxpixels/go-monolith/internal/models"
	"github.com/maxxpixels/go-monolith/pkg/database"
)

// getSQLDB returns the underlying *sql.DB from GORM
func getSQLDB() (*sql.DB, error) {
	if database.DB == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	return database.DB.DB()
}

// catalogBannersHandler responds to GET /cms/banners?platform=...
func CatalogBannersHandler(w http.ResponseWriter, r *http.Request) {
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
		"SELECT id, image_url, mobile_image_url, title, subtitle, target_url, placement, display_order, is_active, created_at FROM banners WHERE is_active = true ORDER BY display_order",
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

// CatalogSectionsHandler responds to GET /cms/sections
func CatalogSectionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, title, subtitle, layout FROM sections WHERE is_active = true")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var sections []map[string]interface{}
	for rows.Next() {
		var id int
		var title, subtitle, layout string
		if err := rows.Scan(&id, &title, &subtitle, &layout); err != nil {
			continue
		}
		sections = append(sections, map[string]interface{}{
			"id":       id,
			"title":    title,
			"subtitle": subtitle,
			"layout":   layout,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"sections": sections,
	})
}

// CatalogCategoriesHandler responds to GET /categories
func CatalogCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, name FROM categories WHERE is_active = true ORDER BY name")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	categories := make([]models.CategoryResponse, 0)
	for rows.Next() {
		var c models.CategoryResponse
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			continue
		}
		categories = append(categories, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"categories": categories,
	})
}

// CatalogGenresHandler responds to GET /genres
func CatalogGenresHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, name FROM genres WHERE is_active = true ORDER BY name")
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

// CatalogLanguagesHandler responds to GET /languages
func CatalogLanguagesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}
	rows, err := sqlDB.Query("SELECT id, name, COALESCE(code,'') FROM languages WHERE is_active = true ORDER BY name")
	if err != nil {
		// fallback to distinct from contents
		rows2, err2 := sqlDB.Query("SELECT DISTINCT COALESCE(original_language_code,'') FROM contents WHERE original_language_code IS NOT NULL AND original_language_code != '' ORDER BY 1")
		if err2 != nil {
			http.Error(w, "database query error", 500)
			return
		}
		defer rows2.Close()
		langs := make([]map[string]interface{}, 0)
		for rows2.Next() {
			var code string
			if err := rows2.Scan(&code); err != nil { continue }
			langs = append(langs, map[string]interface{}{"code": code, "name": code})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"languages": langs})
		return
	}
	defer rows.Close()
	langs := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var name, code string
		if err := rows.Scan(&id, &name, &code); err != nil { continue }
		langs = append(langs, map[string]interface{}{"id": id, "name": name, "code": code})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"languages": langs})
}

// CatalogMoviesHandler responds to GET /catalog/movies
func CatalogMoviesHandler(w http.ResponseWriter, r *http.Request) {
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

	// Count total
	var total int64
	sqlDB.QueryRow("SELECT COUNT(*) FROM contents WHERE content_type = 'MOVIE' AND status = 'PUBLISHED'").Scan(&total)

	// Fetch items
	rows, err := sqlDB.Query(
		"SELECT id, title, slug, content_type, type, status, COALESCE(poster_url, ''), COALESCE(landscape_image_url, ''), COALESCE(banner_image_url, ''), COALESCE(trailer_url, ''), COALESCE(description, ''), COALESCE(age_rating, ''), COALESCE(duration_seconds, 0), COALESCE(release_year, 0), COALESCE(is_premium, false), COALESCE(is_featured, false), COALESCE(is_trending, false), COALESCE(is_original, false), COALESCE(view_count, 0), COALESCE(rent_price, 0), COALESCE(validity_hours, 0), COALESCE(original_language_code, ''), COALESCE(production_name, ''), created_at, updated_at FROM contents WHERE content_type = 'MOVIE' AND status = 'PUBLISHED' ORDER BY created_at DESC LIMIT $1 OFFSET $2",
		size, offset,
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var items []models.MovieResponse
	for rows.Next() {
		var m models.Movie
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(
			&m.ID, &m.Title, &m.Slug, &m.ContentType, &m.Type, &m.Status,
			&m.PosterURL, &m.LandscapeImageURL, &m.BannerImageURL, &m.TrailerURL,
			&m.Description, &m.AgeRating, &m.DurationSeconds, &m.ReleaseYear,
			&m.IsPremium, &m.IsFeatured, &m.IsTrending, &m.IsOriginal,
			&m.ViewCount, &m.RentPrice, &m.ValidityHours, &m.Language,
			&m.ProductionHouse, &createdAt, &updatedAt,
		); err != nil {
			continue
		}
		if createdAt.Valid {
			m.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			m.UpdatedAt = updatedAt.Time
		}
		items = append(items, models.MovieResponse{
			ID:                   m.ID,
			Title:                m.Title,
			Slug:                 m.Slug,
			ContentType:          m.ContentType,
			Type:                 m.Type,
			Status:               m.Status,
			PosterURL:            m.PosterURL,
			LandscapeImageURL:    m.LandscapeImageURL,
			BannerImageURL:       m.BannerImageURL,
			TrailerURL:           m.TrailerURL,
			Description:          m.Description,
			AgeRating:            m.AgeRating,
			DurationSeconds:      m.DurationSeconds,
			ReleaseYear:          m.ReleaseYear,
			IsPremium:            m.IsPremium,
			IsFeatured:           m.IsFeatured,
			IsTrending:           m.IsTrending,
			IsOriginal:           m.IsOriginal,
			ViewCount:            m.ViewCount,
			RentPrice:            m.RentPrice,
			ValidityHours:        m.ValidityHours,
			Language:             m.Language,
			Genres:               m.Genres,
			ProductionHouse:      m.ProductionHouse,
			CreatedAt:            m.CreatedAt,
			UpdatedAt:            m.UpdatedAt,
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

// CatalogSeriesHandler responds to GET /catalog/series
func CatalogSeriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(`
		SELECT s.id, COALESCE(s.content_id,0), COALESCE(c.title,''), COALESCE(c.slug,''), COALESCE(c.status,''), COALESCE(c.poster_url,''), COALESCE(c.landscape_image_url,''), COALESCE(c.banner_image_url,''), COALESCE(c.description,''), COALESCE(c.age_rating,''), COALESCE(c.is_premium,false), COALESCE(c.is_featured,false), COALESCE(c.is_trending,false), c.created_at
		FROM series s LEFT JOIN contents c ON c.id = s.content_id
		WHERE c.status = 'PUBLISHED' OR c.status IS NULL
		ORDER BY s.id DESC LIMIT 20`)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	series := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, contentID int64
		var title, slug, status, posterURL, landscapeImage, bannerImage, description, ageRating string
		var isPremium, isFeatured, isTrending bool
		var createdAt sql.NullTime
		if err := rows.Scan(&id, &contentID, &title, &slug, &status, &posterURL, &landscapeImage, &bannerImage, &description, &ageRating, &isPremium, &isFeatured, &isTrending, &createdAt); err != nil {
			continue
		}
		series = append(series, map[string]interface{}{
			"id": id, "content_id": contentID, "title": title, "slug": slug, "content_type": "SERIES", "status": status,
			"poster_url": posterURL, "landscape_image": landscapeImage, "banner_image": bannerImage,
			"description": description, "age_rating": ageRating, "is_premium": isPremium, "is_featured": isFeatured, "is_trending": isTrending,
			"created_at": createdAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"series": series,
	})
}

// CatalogTrendingHandler responds to GET /catalog/trending
func CatalogTrendingHandler(w http.ResponseWriter, r *http.Request) {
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
		"SELECT id, title, slug, content_type, poster_url, landscape_image_url, banner_image_url, view_count, duration_seconds FROM contents WHERE is_trending = true AND status = 'PUBLISHED' ORDER BY view_count DESC LIMIT 20",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var trending []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, slug, contentType, posterURL, landscapeImage, bannerImage string
		var viewCount int64
		var durationSeconds int
		if err := rows.Scan(&id, &title, &slug, &contentType, &posterURL, &landscapeImage, &bannerImage, &viewCount, &durationSeconds); err != nil {
			continue
		}
		trending = append(trending, map[string]interface{}{
			"id":                id,
			"title":             title,
			"slug":              slug,
			"content_type":      contentType,
			"poster_url":        posterURL,
			"landscape_image":   landscapeImage,
			"banner_image":      bannerImage,
			"view_count":        viewCount,
			"duration_seconds":  durationSeconds,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"trending": trending,
	})
}

// CatalogFeaturedHandler responds to GET /catalog/featured
func CatalogFeaturedHandler(w http.ResponseWriter, r *http.Request) {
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
		"SELECT id, title, slug, content_type, poster_url, landscape_image_url FROM contents WHERE is_featured = true AND status = 'PUBLISHED' ORDER BY created_at DESC LIMIT 20",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var featured []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, slug, contentType, posterURL, landscapeImage string
		if err := rows.Scan(&id, &title, &slug, &contentType, &posterURL, &landscapeImage); err != nil {
			continue
		}
		featured = append(featured, map[string]interface{}{
			"id":                id,
			"title":             title,
			"slug":              slug,
			"content_type":      contentType,
			"poster_url":        posterURL,
			"landscape_image":   landscapeImage,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"featured": featured,
	})
}

// CatalogSearchHandler responds to GET /catalog/search?q=...
func CatalogSearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	q := r.URL.Query().Get("q")
	if q == "" {
		http.Error(w, "query parameter 'q' required", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT id, title, slug, content_type, poster_url, landscape_image_url FROM contents WHERE title ILIKE $1 AND status = 'PUBLISHED' LIMIT 20",
		"%"+q+"%",
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id int64
		var title, slug, contentType, posterURL, landscapeImage string
		if err := rows.Scan(&id, &title, &slug, &contentType, &posterURL, &landscapeImage); err != nil {
			continue
		}
		results = append(results, map[string]interface{}{
			"id":                id,
			"title":             title,
			"slug":              slug,
			"content_type":      contentType,
			"poster_url":        posterURL,
			"landscape_image":   landscapeImage,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"query":   q,
		"results": results,
	})
}

// CatalogMetadataHandler responds to GET /catalog/metadata
func CatalogMetadataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	// Get categories
	catRows, _ := sqlDB.Query("SELECT id, name FROM categories WHERE is_active = true ORDER BY name")
	var categories []map[string]interface{}
	if catRows != nil {
		defer catRows.Close()
		for catRows.Next() {
			var id int
			var name string
			catRows.Scan(&id, &name)
			categories = append(categories, map[string]interface{}{
				"id":   id,
				"name": name,
			})
		}
	}

	// Get genres
	genreRows, _ := sqlDB.Query("SELECT id, name FROM genres WHERE is_active = true ORDER BY name")
	var genres []map[string]interface{}
	if genreRows != nil {
		defer genreRows.Close()
		for genreRows.Next() {
			var id int
			var name string
			genreRows.Scan(&id, &name)
			genres = append(genres, map[string]interface{}{
				"id":   id,
				"name": name,
			})
		}
	}

	// Get languages
	langRows, _ := sqlDB.Query("SELECT DISTINCT original_language_code FROM contents WHERE original_language_code IS NOT NULL AND original_language_code != '' ORDER BY original_language_code")
	var languages []string
	if langRows != nil {
		defer langRows.Close()
		for langRows.Next() {
			var lang string
			langRows.Scan(&lang)
			languages = append(languages, lang)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"categories":   categories,
		"genres":       genres,
		"languages":    languages,
		"content_types": []string{"MOVIE", "SERIES", "SHORT_FILM", "ALBUM", "PODCAST", "MICRODRAMA"},
	})
}

// CatalogDetailHandler responds to GET /catalog/:id_or_slug
func CatalogDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	idOrSlug := r.URL.Path[len("/catalog/"):]
	if idOrSlug == "" {
		http.Error(w, "id or slug required", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var m models.Movie
	err = sqlDB.QueryRow(
		"SELECT id, title, slug, content_type, type, status, COALESCE(poster_url, ''), COALESCE(landscape_image_url, ''), COALESCE(banner_image_url, ''), COALESCE(trailer_url, ''), COALESCE(description, ''), COALESCE(age_rating, ''), COALESCE(duration_seconds, 0), COALESCE(release_year, 0), COALESCE(is_premium, false), COALESCE(is_featured, false), COALESCE(is_trending, false), COALESCE(is_original, false), COALESCE(view_count, 0), COALESCE(rent_price, 0), COALESCE(validity_hours, 0), COALESCE(original_language_code, ''), COALESCE(production_name, ''), created_at, updated_at FROM contents WHERE id = $1 OR slug = $2",
		idOrSlug, idOrSlug,
	).Scan(
		&m.ID, &m.Title, &m.Slug, &m.ContentType, &m.Type, &m.Status,
		&m.PosterURL, &m.LandscapeImageURL, &m.BannerImageURL, &m.TrailerURL,
		&m.Description, &m.AgeRating, &m.DurationSeconds, &m.ReleaseYear,
		&m.IsPremium, &m.IsFeatured, &m.IsTrending, &m.IsOriginal,
		&m.ViewCount, &m.RentPrice, &m.ValidityHours, &m.Language,
		&m.ProductionHouse, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		http.Error(w, "content not found", 404)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content": m,
	})
}

// CatalogByCategoryHandler responds to GET /categories/:id/content
func CatalogByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	path := r.URL.Path
	idx := strings.Index(path, "/categories/")
	if idx < 0 { http.Error(w, "category id required", 400); return }
	categoryID := path[idx+len("/categories/"):]
	categoryID = strings.TrimSuffix(categoryID, "/content")
	categoryID = strings.TrimSuffix(categoryID, "/movies")
	categoryID = strings.Trim(categoryID, "/")
	if categoryID == "" { http.Error(w, "category id required", 400); return }

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	q := `SELECT c.id, c.title, c.slug, c.content_type, c.poster_url, c.landscape_image_url
		FROM contents c
		JOIN content_categories cc ON cc.content_id = c.id
		JOIN categories cat ON cat.id = cc.category_id
		WHERE c.status = 'PUBLISHED' AND (cat.id::text = $1 OR cat.slug = $1)
		ORDER BY c.created_at DESC LIMIT 20`
	rows, err := sqlDB.Query(q, categoryID)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	items := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var title, slug, contentType, posterURL, landscapeImage string
		if err := rows.Scan(&id, &title, &slug, &contentType, &posterURL, &landscapeImage); err != nil {
			continue
		}
		items = append(items, map[string]interface{}{
			"id":                id,
			"title":             title,
			"slug":              slug,
			"content_type":      contentType,
			"poster_url":        posterURL,
			"landscape_image":   landscapeImage,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"category_id": categoryID,
		"content":     items,
	})
}


func CatalogContentTypesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	sqlDB, err := getSQLDB()
	if err != nil { http.Error(w, "database not available", 500); return }
	rows, err := sqlDB.Query(`SELECT id, COALESCE(name,''), COALESCE(title,''), slug FROM content_types WHERE is_active = true ORDER BY display_order, id`)
	if err != nil { w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"content_types":[]interface{}{}}); return }
	defer rows.Close()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64; var name, title, slug string
		if err := rows.Scan(&id,&name,&title,&slug); err != nil { continue }
		out = append(out, map[string]interface{}{"id":id,"name":name,"title":title,"slug":slug})
	}
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content_types": out})
}


func CatalogByGenreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	path := r.URL.Path
	idx := strings.Index(path, "/genres/")
	if idx < 0 { http.Error(w, "genre id required", 400); return }
	genreID := path[idx+len("/genres/"):]
	genreID = strings.TrimSuffix(genreID, "/content")
	genreID = strings.TrimSuffix(genreID, "/movies")
	genreID = strings.Trim(genreID, "/")
	if genreID == "" { http.Error(w, "genre id required", 400); return }
	sqlDB, err := getSQLDB()
	if err != nil { http.Error(w, "database not available", 500); return }
	q := `SELECT c.id, c.title, c.slug, c.content_type, c.poster_url, c.landscape_image_url
		FROM contents c
		JOIN content_genres cg ON cg.content_id = c.id
		JOIN genres g ON g.id = cg.genre_id
		WHERE c.status = 'PUBLISHED' AND (g.id::text = $1 OR g.slug = $1)
		ORDER BY c.created_at DESC LIMIT 20`
	rows, err := sqlDB.Query(q, genreID)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	defer rows.Close()
	items := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64; var title, slug, contentType, posterURL, landscapeImage string
		if err := rows.Scan(&id, &title, &slug, &contentType, &posterURL, &landscapeImage); err != nil { continue }
		items = append(items, map[string]interface{}{"id":id,"title":title,"slug":slug,"content_type":contentType,"poster_url":posterURL,"landscape_image_url":landscapeImage})
	}
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"content": items, "items": items})
}
