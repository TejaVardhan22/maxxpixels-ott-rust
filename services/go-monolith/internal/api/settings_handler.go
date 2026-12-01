package api

import (
	"encoding/json"
	"net/http"

	"github.com/maxxpixels/go-monolith/pkg/config"
)

func SettingsPublicHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	settings := getSettingsFromDB()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}

func getSettingsFromDB() map[string]interface{} {
	defaultSettings := map[string]interface{}{
		"site_name":            "MaxxPixels",
		"description":          "Stream movies, short films, and web series",
		"og_title":             "MaxxPixels - Stream Movies, Short Films & Web Series",
		"og_description":       "Stream movies, short films, and web series anytime, anywhere.",
		"og_url":               "https://maxxpixels.com",
		"og_image":             "https://maxxpixels.com/logo.png",
		"support_email":        "support@maxxpixels.com",
		"terms_url":            "https://maxxpixels.com/legal/terms-of-service",
		"privacy_url":          "https://maxxpixels.com/legal/privacy-policy",
		"play_for_fun_key":     "pk_b13e8b8d067d61963234",
		"api_base_url":         config.GetConfig().APIBaseURL,
		"graphql_url":          config.GetConfig().GraphQLURL,
		"auth_service_url":     config.GetConfig().AuthServiceURL,
		"cdn_domain":           "https://api.maxxpixels.com",
		"bunny_cdn_domain":     "https://maxxpixels-images.b-cdn.net",
		"storage_path":         "uploads",
		"rent_price_default":   99,
		"validity_hours_default": 48,
		"age_rating_default":   "UA_13+",
		"is_premium_default":   false,
		"is_featured_default":  false,
		"is_trending_default":  false,
		"is_original_default":  false,
		"content_type_default": "MOVIE",
		"default_language":     "en",
		"supported_languages":  []string{"en", "kn", "te", "hi", "mr"},
	}

	return defaultSettings
}


func AdsTxtHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("google.com, pub-0000000000000000, DIRECT, f08c47fec0942fa0\n"))
}

func AppAdsTxtHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("google.com, pub-0000000000000000, DIRECT, f08c47fec0942fa0\n"))
}
