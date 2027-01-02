package repository

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// IsSeriesType recognizes the naming variants used by legacy catalogs and CMS.
func IsSeriesType(value interface{}) bool {
	v := strings.ToUpper(strings.TrimSpace(fmt.Sprint(value)))
	v = strings.NewReplacer("_", "", "-", "", " ", "").Replace(v)
	switch v {
	case "SERIES", "WEBSERIES", "TVSERIES", "SHOW", "SHOWS", "TVSHOW", "TVSHOWS", "WEBSHOW", "WEBSHOWS":
		return true
	}
	return false
}

// NormalizeRow adds camelCase aliases and frontend-expected field aliases without mutating the caller's map.
func NormalizeRow(row map[string]interface{}) map[string]interface{} {
	if row == nil {
		return row
	}
	out := make(map[string]interface{}, len(row)*2)
	for k, v := range row {
		out[k] = v
		cc := SnakeToCamel(k)
		if cc != k {
			out[cc] = v
		}
	}
	alias := func(camel, snake string) {
		if v, ok := out[snake]; ok {
			out[camel] = v
		}
		if v, ok := out[camel]; ok {
			out[snake] = v
		}
	}
	alias("posterUrl", "poster_url")
	alias("bannerImageUrl", "banner_image_url")
	alias("landscapeImageUrl", "landscape_image_url")
	alias("logoImageUrl", "logo_image_url")
	alias("contentType", "content_type")
	// Only canonicalize content rows; unrelated tables also have a generic "type".
	if _, ok := out["content_type"]; ok || out["catalog_is_series"] == true {
		if IsSeriesType(out["content_type"]) || IsSeriesType(out["type"]) || out["catalog_is_series"] == true {
			out["contentType"], out["content_type"], out["type"] = "SERIES", "SERIES", "SERIES"
			out["isSeries"], out["is_series"] = true, true
			if banner := FirstNonEmpty(StrVal(out, "landscape_image_url"), StrVal(out, "banner_image_url"), StrVal(out, "backdrop_url")); banner != "" {
				out["bannerUrl"] = banner
				out["landscapeImageUrl"], out["landscape_image_url"] = banner, banner
				out["bannerImageUrl"], out["banner_image_url"] = banner, banner
				out["backdropUrl"], out["backdrop_url"] = banner, banner
			}
		}
	}
	delete(out, "catalog_is_series")
	delete(out, "catalogIsSeries")

	alias("originalLanguageCode", "original_language_code")
	if v, ok := out["original_language_code"].(string); ok && strings.TrimSpace(v) != "" {
		code := strings.TrimSpace(v)
		langDisplay := map[string]string{
			"te": "Telugu", "hi": "Hindi", "ta": "Tamil", "kn": "Kannada", "ml": "Malayalam",
			"mr": "Marathi", "bn": "Bengali", "gu": "Gujarati", "pa": "Punjabi", "or": "Odia",
			"as": "Assamese", "ur": "Urdu", "bho": "Bhojpuri", "en": "English",
		}
		display := code
		if full, found := langDisplay[strings.ToLower(code)]; found {
			display = full
		}
		if _, exists := out["originalLanguage"]; !exists || out["originalLanguage"] == nil || out["originalLanguage"] == "" {
			out["originalLanguage"] = display
		}
		if _, exists := out["language"]; !exists || out["language"] == nil || out["language"] == "" {
			out["language"] = display
		}
		if _, exists := out["languageName"]; !exists || out["languageName"] == nil || out["languageName"] == "" {
			out["languageName"] = display
		}
	}
	alias("releaseYear", "release_year")
	alias("releaseDate", "release_date")
	alias("durationSeconds", "duration_seconds")
	alias("viewCount", "view_count")
	alias("isPremium", "is_premium")
	alias("isFeatured", "is_featured")
	alias("isTrending", "is_trending")
	alias("isOriginal", "is_original")
	alias("ageRating", "age_rating")
	alias("accessType", "access_type")
	alias("createdAt", "created_at")
	alias("updatedAt", "updated_at")
	alias("shortDescription", "short_description")
	alias("trailerUrl", "trailer_url")
	alias("seoKeywords", "seo_keywords")
	alias("scheduledPublishAt", "scheduled_publish_at")
	alias("expiresAt", "expires_at")
	alias("publishedAt", "published_at")

	toHHMMSS := func(v interface{}) (string, bool) {
		switch n := v.(type) {
		case float64:
			s := int(n)
			return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60), true
		case int:
			return fmt.Sprintf("%02d:%02d:%02d", n/3600, (n%3600)/60, n%60), true
		case int32:
			s := int(n)
			return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60), true
		case int64:
			s := int(n)
			return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60), true
		default:
			return "", false
		}
	}
	for _, pair := range [][2]string{{"skipIntroStart", "skip_intro_start"}, {"skipIntroEnd", "skip_intro_end"}, {"skipOutroStart", "skip_outro_start"}} {
		camel, snake := pair[0], pair[1]
		if v, ok := out[snake]; ok {
			if s, ok2 := toHHMMSS(v); ok2 {
				out[camel] = s
				out[snake] = v
			}
		}
	}
	return out
}

// SnakeToCamel converts snake_case strings to camelCase.
func SnakeToCamel(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// CamelToSnake converts camelCase strings to snake_case.
func CamelToSnake(s string) string {
	var out []rune
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				out = append(out, '_')
			}
			out = append(out, r+32)
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}

// Slugify converts a catalog name to a lowercase URL path segment.
func Slugify(name string) string {
	var slug strings.Builder
	separator := false
	for _, ch := range strings.ToLower(name) {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			if separator && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			slug.WriteRune(ch)
			separator = false
		} else {
			separator = true
		}
	}
	return slug.String()
}

// NormalizeSnakeBody converts payload keys to snake_case and optionally filters to allowed columns.
func NormalizeSnakeBody(body map[string]interface{}, allowed map[string]bool) map[string]interface{} {
	out := map[string]interface{}{}
	aliases := map[string]string{"max_uses": "usage_limit", "maximum_uses": "usage_limit"}
	for k, v := range body {
		sk := CamelToSnake(k)
		if mapped, ok := aliases[sk]; ok {
			if allowed == nil || allowed[mapped] {
				sk = mapped
			}
		}
		if allowed == nil || allowed[sk] {
			out[sk] = v
		}
	}
	return out
}

// ParseHHMMSSToSeconds converts integer strings or HH:MM:SS / MM:SS into seconds.
func ParseHHMMSSToSeconds(v interface{}) (int, bool) {
	s := strings.TrimSpace(fmt.Sprintf("%v", v))
	if s == "" || s == "<nil>" {
		return 0, false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	parts := strings.Split(s, ":")
	nums := make([]int, 0, 3)
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return 0, false
		}
		nums = append(nums, n)
	}
	switch len(nums) {
	case 3:
		return nums[0]*3600 + nums[1]*60 + nums[2], true
	case 2:
		return nums[0]*60 + nums[1], true
	case 1:
		return nums[0], true
	default:
		return 0, false
	}
}

// NormalizeContentWriteBody maps all admin/producer content payload aliases into canonical DB columns.
func NormalizeContentWriteBody(body map[string]interface{}) map[string]interface{} {
	if body == nil {
		return body
	}
	out := map[string]interface{}{}
	for k, v := range body {
		out[k] = v
	}
	if v, ok := out["subtitles"]; ok {
		if b, err := json.Marshal(v); err == nil {
			out["subtitles_json"] = string(b)
		}
		delete(out, "subtitles")
	}
	if v, ok := out["audioTracks"]; ok {
		if b, err := json.Marshal(v); err == nil {
			out["audio_tracks_json"] = string(b)
		}
		delete(out, "audioTracks")
	}
	if v, ok := out["audio_tracks"]; ok {
		if b, err := json.Marshal(v); err == nil {
			out["audio_tracks_json"] = string(b)
		}
		delete(out, "audio_tracks")
	}
	mapSkip := func(keys []string, col string) {
		for _, k := range keys {
			if v, ok := out[k]; ok {
				if secs, ok2 := ParseHHMMSSToSeconds(v); ok2 {
					out[col] = secs
				} else if strings.TrimSpace(fmt.Sprintf("%v", v)) == "" {
					out[col] = nil
				}
				if k != col {
					delete(out, k)
				}
			}
		}
	}
	mapSkip([]string{"skipIntroStart", "skip_intro_start"}, "skip_intro_start")
	mapSkip([]string{"skipIntroEnd", "skip_intro_end"}, "skip_intro_end")
	mapSkip([]string{"skipOutroStart", "skip_outro_start"}, "skip_outro_start")
	if v, ok := out["seoKeywords"]; ok {
		out["seo_keywords"] = v
		delete(out, "seoKeywords")
	}
	if v, ok := out["scheduledPublishAt"]; ok {
		out["scheduled_publish_at"] = v
		delete(out, "scheduledPublishAt")
	}
	if v, ok := out["vastTagUrl"]; ok {
		out["vast_tag_url"] = v
		delete(out, "vastTagUrl")
	}
	if v, ok := out["expiresAt"]; ok {
		out["expires_at"] = v
		delete(out, "expiresAt")
	}
	if v, ok := out["publishedAt"]; ok {
		out["published_at"] = v
		delete(out, "publishedAt")
	}
	for _, m := range []struct{ from, to string }{
		{"masterPlaylistUrl", "master_playlist_url"}, {"master_playlist_url", "master_playlist_url"},
		{"streamUrl", "stream_url"}, {"stream_url", "stream_url"},
		{"hlsUrl", "hls_url"}, {"hls_url", "hls_url"},
		{"videoUrl", "video_url"}, {"video_url", "video_url"},
		{"videoAssetId", "video_asset_id"}, {"video_asset_id", "video_asset_id"},
		{"bunnyVideoGuid", "bunny_video_guid"}, {"bunny_video_guid", "bunny_video_guid"},
		{"posterUrl", "poster_url"}, {"poster_url", "poster_url"}, {"thumbnailUrl", "poster_url"},
		{"bannerUrl", "landscape_image_url"}, {"banner_url", "banner_image_url"}, {"bannerImageUrl", "banner_image_url"},
		{"landscapeImageUrl", "landscape_image_url"}, {"landscapeUrl", "landscape_image_url"},
		{"backdropUrl", "backdrop_url"}, {"backdrop_url", "backdrop_url"},
		{"logoImageUrl", "logo_image_url"}, {"logoUrl", "logo_image_url"}, {"logo_url", "logo_image_url"},
		{"originalLanguage", "original_language_code"}, {"original_language", "original_language_code"},
		{"originalLanguageCode", "original_language_code"}, {"language", "original_language_code"},
		{"languageCode", "original_language_code"}, {"language_code", "original_language_code"},
		{"languageName", "original_language_code"}, {"language_name", "original_language_code"}, {"lang", "original_language_code"},
		{"maturityRating", "age_rating"}, {"maturity_rating", "age_rating"},
	} {
		if v, ok := out[m.from]; ok {
			if s, isStr := v.(string); isStr && strings.TrimSpace(s) == "" {
				if m.from != m.to {
					delete(out, m.from)
				}
				continue
			}
			out[m.to] = v
			if m.from != m.to {
				delete(out, m.from)
			}
		}
	}
	if v, ok := out["original_language_code"].(string); ok {
		lv := strings.TrimSpace(v)
		langToCode := map[string]string{
			"telugu": "te", "hindi": "hi", "tamil": "ta", "kannada": "kn", "malayalam": "ml",
			"marathi": "mr", "bengali": "bn", "gujarati": "gu", "punjabi": "pa", "odia": "or",
			"assamese": "as", "urdu": "ur", "bhojpuri": "bho", "english": "en",
		}
		if code, found := langToCode[strings.ToLower(lv)]; found {
			out["original_language_code"] = code
		} else if lv != "" {
			out["original_language_code"] = strings.ToLower(lv)
		}
	}
	if mp, ok := out["master_playlist_url"]; ok {
		s := strings.TrimSpace(fmt.Sprintf("%v", mp))
		if s != "" && s != "<nil>" {
			if v, ok := out["stream_url"]; !ok || strings.TrimSpace(fmt.Sprintf("%v", v)) == "" || fmt.Sprintf("%v", v) == "<nil>" {
				out["stream_url"] = s
			}
			if v, ok := out["hls_url"]; !ok || strings.TrimSpace(fmt.Sprintf("%v", v)) == "" || fmt.Sprintf("%v", v) == "<nil>" {
				out["hls_url"] = s
			}
		}
	}
	if v, ok := out["cast"]; ok {
		switch tv := v.(type) {
		case string:
			if strings.TrimSpace(tv) != "" {
				out["cast_json"] = tv
			}
		default:
			if b, err := json.Marshal(tv); err == nil {
				out["cast_json"] = string(b)
			}
		}
		delete(out, "cast")
	}
	for _, k := range []string{"contentWarnings", "content_warnings", "qualityBadges", "quality_badges"} {
		if v, ok := out[k]; ok && v != nil {
			target := CamelToSnake(k)
			switch tv := v.(type) {
			case string:
				out[target] = tv
			default:
				if b, err := json.Marshal(tv); err == nil {
					out[target] = string(b)
				}
			}
			if k != target {
				delete(out, k)
			}
		}
	}
	for _, k := range []string{"genres", "categories", "languages", "sections", "tags"} {
		if _, ok := out[k]; ok {
			if _, isArr := out[k].([]interface{}); isArr {
				delete(out, k)
			}
			if _, isMap := out[k].(map[string]interface{}); isMap {
				delete(out, k)
			}
		}
	}
	allowed := map[string]bool{
		"id": true, "title": true, "slug": true, "description": true, "short_description": true,
		"content_type": true, "type": true, "status": true, "access_type": true, "monetization": true,
		"rent_price": true, "validity_hours": true, "release_year": true, "release_date": true,
		"age_rating": true, "poster_url": true, "poster_2_url": true, "backdrop_url": true,
		"landscape_image_url": true, "logo_image_url": true, "banner_image_url": true, "trailer_url": true,
		"subtitles_json": true, "audio_tracks_json": true, "cast_json": true, "content_warnings": true,
		"quality_badges": true, "skip_intro_start": true, "skip_intro_end": true, "skip_outro_start": true,
		"scheduled_publish_at": true, "expires_at": true, "duration_seconds": true, "original_language_code": true,
		"is_premium": true, "is_featured": true, "is_trending": true, "is_original": true,
		"producer_id": true, "content_type_id": true, "production_name": true, "producer_contact_phone": true,
		"producer_email": true, "google_drive_link": true, "one_line_brief": true, "submission_source": true,
		"agreement_url": true, "agreement_status": true, "drm_rule_id": true, "created_at": true,
		"updated_at": true, "published_at": true, "seo_keywords": true, "stream_url": true,
		"hls_url": true, "video_url": true, "master_playlist_url": true, "video_asset_id": true,
		"bunny_video_guid": true,
	}
	final := map[string]interface{}{}
	timeCols := map[string]bool{
		"scheduled_publish_at": true, "expires_at": true, "published_at": true,
		"release_date": true, "created_at": true, "updated_at": true,
	}
	for k, v := range out {
		sk := CamelToSnake(k)
		if !allowed[sk] {
			continue
		}
		if timeCols[sk] {
			s := strings.TrimSpace(fmt.Sprintf("%v", v))
			if s == "" || s == "<nil>" {
				final[sk] = nil
				continue
			}
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			if sk == "rent_price" || sk == "validity_hours" || sk == "release_year" || sk == "duration_seconds" ||
				sk == "producer_id" || sk == "content_type_id" || sk == "drm_rule_id" ||
				sk == "skip_intro_start" || sk == "skip_intro_end" || sk == "skip_outro_start" {
				final[sk] = nil
				continue
			}
		}
		final[sk] = v
	}
	if IsSeriesType(final["content_type"]) || IsSeriesType(final["type"]) {
		final["content_type"], final["type"] = "SERIES", "SERIES"
	}
	return final
}

// SanitizeCastBody normalizes cast member write payloads.
func SanitizeCastBody(body map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	get := func(keys ...string) (interface{}, bool) {
		for _, k := range keys {
			if v, ok := body[k]; ok && v != nil && v != "" {
				return v, true
			}
		}
		return nil, false
	}
	if v, ok := get("name", "Name"); ok {
		out["name"] = v
	}
	if v, ok := get("role", "Role"); ok {
		out["role"] = v
	}
	if v, ok := get("bio", "Bio", "biography"); ok {
		out["bio"] = v
	}
	if v, ok := get("image_url", "imageUrl", "profileImageUrl", "profile_image_url", "photoUrl", "photo_url", "avatarUrl", "avatar_url", "avatar"); ok {
		out["image_url"] = v
	}
	if v, ok := body["is_active"]; ok {
		out["is_active"] = v
	}
	if v, ok := body["isActive"]; ok {
		out["is_active"] = v
	}
	if _, ok := out["is_active"]; !ok {
		out["is_active"] = true
	}
	return out
}

// LanguageWhere builds the SQL WHERE fragment for language-filtered catalog queries.
func LanguageWhere(lang string) (string, []interface{}) {
	requested := strings.ToLower(strings.TrimSpace(lang))
	kannada := []string{"kannada", "kn", "kan"}
	aliases := [][]string{
		kannada, {"hindi", "hi"}, {"tamil", "ta"}, {"telugu", "te"}, {"malayalam", "ml"},
		{"marathi", "mr"}, {"bengali", "bn"}, {"gujarati", "gu"}, {"punjabi", "pa"},
		{"odia", "or", "od", "oriya", "ori"}, {"assamese", "as"}, {"urdu", "ur"}, {"bhojpuri", "bho"},
		{"english", "en"},
	}
	const contentLanguage = "LOWER(TRIM(COALESCE(contents.original_language_code,'')))"
	matchAny := func(values []string) (string, []interface{}) {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(values)), ",")
		args := make([]interface{}, 0, len(values)*3)
		for range 3 {
			for _, value := range values {
				args = append(args, value)
			}
		}
		// The Admin language catalog can introduce codes absent from historical content rows.
		return contentLanguage + " IN (" + placeholders + ") OR EXISTS (" +
			"SELECT 1 FROM languages lang WHERE " +
			"(LOWER(TRIM(lang.code)) IN (" + placeholders + ") OR LOWER(TRIM(lang.name)) IN (" + placeholders + ")) " +
			"AND " + contentLanguage + " IN (LOWER(TRIM(lang.code)), LOWER(TRIM(lang.name))))", args
	}

	switch requested {
	case "all", "":
		return "1=1", nil
	case "non-kannada", "non_kannada", "all_indian", "all-indian", "allindian", "except-kannada":
		where, args := matchAny(kannada)
		return "NOT (" + where + ") AND " + contentLanguage + " <> ''", args
	default:
		values := []string{requested}
		for _, group := range aliases {
			if slices.Contains(group, requested) {
				values = group
				break
			}
		}
		where, args := matchAny(values)
		return "(" + where + ")", args
	}
}

// PlanAllowedCols defines columns permitted in plans writes.
var PlanAllowedCols = map[string]bool{
	"name": true, "code": true, "description": true, "price": true, "discount_price": true, "currency": true,
	"billing_period": true, "billing_cycle": true, "duration_days": true, "trial_days": true,
	"max_resolution": true, "max_video_quality": true, "max_devices": true, "max_registered_devices": true,
	"max_concurrent_streams": true, "max_profiles": true, "ads_enabled": true, "has_ads": true,
	"downloads_enabled": true, "download_allowed": true, "allow_downloads": true, "is_active": true,
	"is_autopay_eligible": true, "is_popular": true, "features_json": true, "single_use_only": true,
	"razorpay_plan_id": true, "created_at": true, "updated_at": true,
}

// NormalizePlanBody maps frontend plan field aliases to DB columns.
func NormalizePlanBody(body map[string]interface{}) map[string]interface{} {
	out := NormalizeSnakeBody(body, PlanAllowedCols)
	if v, ok := body["autopayEnabled"]; ok {
		out["is_autopay_eligible"] = v
	}
	if v, ok := body["autoRenew"]; ok {
		out["is_autopay_eligible"] = v
	}
	if v, ok := body["active"]; ok {
		out["is_active"] = v
	}
	if v, ok := body["isActive"]; ok {
		out["is_active"] = v
	}
	if v, ok := body["maxStreams"]; ok {
		out["max_concurrent_streams"] = v
	}
	if v, ok := out["max_resolution"]; ok {
		if _, ok2 := out["max_video_quality"]; !ok2 {
			out["max_video_quality"] = v
		}
	}
	if v, ok := out["max_video_quality"]; ok {
		if _, ok2 := out["max_resolution"]; !ok2 {
			out["max_resolution"] = v
		}
	}
	return out
}

// NilIfEmpty returns nil for whitespace-only strings.
func NilIfEmpty(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

// NilIfZero returns nil when v == 0.
func NilIfZero(v int64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

// ToInt64 converts common numeric/string types into int64.
func ToInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case int32:
		return int64(t)
	case float64:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	default:
		return 0
	}
}

// ToFloat64Any converts common numeric/string types into float64.
func ToFloat64Any(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case string:
		n, _ := strconv.ParseFloat(strings.TrimSpace(t), 64)
		return n
	default:
		return 0
	}
}

// FirstNonNil returns the first non-nil and non-empty string value.
func FirstNonNil(vals ...interface{}) interface{} {
	for _, v := range vals {
		if v != nil && fmt.Sprintf("%v", v) != "" {
			return v
		}
	}
	return nil
}

// FirstNonEmpty returns the first non-whitespace string.
func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// FirstOr returns the first non-empty string or non-nil value.
func FirstOr(vals ...interface{}) interface{} {
	for _, v := range vals {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
		if v != nil {
			if _, ok := v.(string); !ok {
				return v
			}
		}
	}
	return nil
}

// StrVal extracts a string value from a map.
func StrVal(m map[string]interface{}, k string) string {
	if m == nil {
		return ""
	}
	v, ok := m[k]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		return fmt.Sprintf("%v", t)
	}
}

// Int64Val extracts an int64 value from a map.
func Int64Val(m map[string]interface{}, k string) int64 {
	if m == nil {
		return 0
	}
	v, ok := m[k]
	if !ok || v == nil {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case int:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(t, 10, 64)
		return n
	default:
		return 0
	}
}

// MustJSON serializes v to JSON, falling back to "{}".
func MustJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// NormalizeSeriesBanner keeps all supported storage aliases in sync. Blank or
// omitted artwork on a partial edit must never erase a previously stored banner.
func NormalizeSeriesBanner(body map[string]interface{}) {
	cols := []string{"landscape_image_url", "banner_image_url", "backdrop_url"}
	banner := FirstNonEmpty(StrVal(body, cols[0]), StrVal(body, cols[1]), StrVal(body, cols[2]))
	for _, col := range cols {
		if banner != "" {
			body[col] = banner
		} else {
			delete(body, col)
		}
	}
}
