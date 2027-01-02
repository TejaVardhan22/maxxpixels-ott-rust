package controller

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/service"
)

// CatalogController handles HTTP routes for public catalog lists, movies, series, taxonomies, cast, live, and CMS.
type CatalogController struct {
	svc          *service.CatalogDomainService
	rentalStatus func(context.Context, int64, int64) (map[string]interface{}, error)
	jwtSecret    string
}

// NewCatalogController creates a CatalogController.
func NewCatalogController(svc *service.CatalogDomainService) *CatalogController {
	return &CatalogController{svc: svc}
}

func (c *CatalogController) SetRentalStatus(commerce *service.CommerceDomainService, jwtSecret string) {
	c.rentalStatus = commerce.TVODRentalStatus
	c.jwtSecret = jwtSecret
}

// Compact catalog responses avoid encoding identical lists multiple times.
// Legacy clients retain their existing response aliases.
func writePublicCatalogList(w http.ResponseWriter, r *http.Request, rows []map[string]interface{}, aliases ...string) {
	compact := r.URL.Query().Get("compact") == "1"
	if compact && rows == nil {
		rows = []map[string]interface{}{}
	}
	payload := map[string]interface{}{"data": rows}
	if !compact {
		for _, alias := range aliases {
			payload[alias] = rows
		}
	}
	WriteJSON(w, payload)
}

func (c *CatalogController) PublicContentTypes(w http.ResponseWriter, r *http.Request) {
	rows, err := c.svc.ListPublicTaxonomies(r.Context(), "content_types", true)
	if err != nil && r.URL.Query().Get("compact") == "1" {
		WriteServiceError(w, err)
		return
	}
	writePublicCatalogList(w, r, rows, "content_types", "contentTypes", "items")
}

func (c *CatalogController) PublicGenres(w http.ResponseWriter, r *http.Request) {
	rows, _ := c.svc.ListPublicTaxonomies(r.Context(), "genres", false)
	WriteJSON(w, map[string]interface{}{"genres": rows, "data": rows, "items": rows})
}

func (c *CatalogController) PublicLanguages(w http.ResponseWriter, r *http.Request) {
	rows, err := c.svc.ListPublicTaxonomies(r.Context(), "languages", false)
	if err != nil && r.URL.Query().Get("compact") == "1" {
		WriteServiceError(w, err)
		return
	}
	writePublicCatalogList(w, r, rows, "languages", "items")
}

func (c *CatalogController) PublicCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := c.svc.ListPublicTaxonomies(r.Context(), "categories", false)
	if err != nil && r.URL.Query().Get("compact") == "1" {
		WriteServiceError(w, err)
		return
	}
	writePublicCatalogList(w, r, rows, "categories", "items")
}

func (c *CatalogController) PublicSections(w http.ResponseWriter, r *http.Request) {
	if value := r.URL.Query().Get("section_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			WriteErrorJSON(w, http.StatusBadRequest, "Invalid home rail ID")
			return
		}
		rows, err := c.svc.ListPublicSectionItems(r.Context(), id, r.URL.Query().Get("language"))
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		writePublicCatalogList(w, r, rows, "result", "items")
		return
	}
	out, err := c.svc.ListPublicSections(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	// Mobile sends its current portal with the public catalog request.
	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("language")))
	scope := ""
	switch lang {
	case "kn", "kan", "kannada":
		scope = "KANNADA"
	case "all-indian", "all_indian", "non-kannada", "non_kannada":
		scope = "ALL_INDIAN"
	}
	if scope != "" {
		filtered := make([]map[string]interface{}, 0, len(out))
		for _, row := range out {
			portal, _ := row["portalScope"].(string)
			if portal == "" || portal == "SHARED" || portal == scope {
				filtered = append(filtered, row)
			}
		}
		out = filtered
	}
	if r.URL.Query().Get("compact") == "1" {
		// The repository returns both items and data for older consumers.
		// Keep only items for compact mobile requests.
		for _, section := range out {
			if _, ok := section["items"]; ok {
				delete(section, "data")
			}
		}
	}
	writePublicCatalogList(w, r, out, "sections", "items")
}

func (c *CatalogController) LanguageContent(lang string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		out, err := c.svc.ListPublishedByLanguage(r.Context(), lang)
		if r.URL.Query().Get("compact") == "1" {
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			if out == nil {
				out = []map[string]interface{}{}
			}
			WriteJSON(w, map[string]interface{}{"data": out, "total_elements": len(out)})
			return
		}
		WriteJSON(w, map[string]interface{}{"result": out, "data": out, "content": out, "total_elements": len(out)})
	}
}

func (c *CatalogController) ByLanguage(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/content/by-language/")
	p = strings.TrimPrefix(p, "/api/content/by-language/")
	p = strings.TrimPrefix(p, "/content/by-language/")
	p = strings.Trim(p, "/")
	if p == "" {
		p = r.URL.Query().Get("language")
	}
	c.LanguageContent(p)(w, r)
}

func (c *CatalogController) HomeIntroVideo(w http.ResponseWriter, r *http.Request) {
	out, err := c.svc.GetActiveIntroVideo(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, out)
}

func (c *CatalogController) HomePortalBanners(w http.ResponseWriter, r *http.Request) {
	rows, _ := c.svc.ListActivePortalBanners(r.Context(), r.URL.Query().Get("portalKey"), r.URL.Query().Get("language"))
	WriteJSON(w, map[string]interface{}{"banners": rows, "data": rows, "items": rows, "result": rows})
}

func (c *CatalogController) PublicBanners(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	activeOnly := r.URL.Query().Get("active") != "false"
	platform := r.URL.Query().Get("platform")
	rows, err := c.svc.ListPublicBanners(r.Context(), activeOnly, platform)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	writePublicCatalogList(w, r, rows, "banners", "result", "items")
}

func (c *CatalogController) PublicCatalogRouter(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path, parts := StripPrefixes(r.URL.Path, "api/v1/catalog", "api/catalog", "catalog")
	// Handle /catalog/seasons/{seasonId}/episodes
	if len(parts) >= 3 && parts[0] == "seasons" && parts[2] == "episodes" {
		sid, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || sid <= 0 {
			WriteErrorJSON(w, http.StatusBadRequest, "invalid season id")
			return
		}
		eps, svcErr := c.svc.ListPublicSeasonEpisodes(r.Context(), sid)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"episodes": eps, "data": eps, "result": eps, "items": eps})
		return
	}
	// Handle /catalog/content/id/{id}
	if len(parts) >= 3 && parts[0] == "content" && parts[1] == "id" {
		c.writeCatalogDetail(w, r, parts[2])
		return
	}
	// Handle /catalog or /catalog/content -> published movie/content list
	if path == "" || path == "content" {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("size"))
		resp, err := c.svc.ListPublicMovies(r.Context(), page, size, r.URL.Query().Get("type"))
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}
	// Older clients also use /catalog/content/{slug}. Resolve the slug, not the literal word content.
	if len(parts) == 2 && parts[0] == "content" {
		c.writeCatalogDetail(w, r, parts[1])
		return
	}
	// Handle /catalog/{idOrSlug}
	c.writeCatalogDetail(w, r, parts[0])
}

func (c *CatalogController) writeCatalogDetail(w http.ResponseWriter, r *http.Request, idOrSlug string) {
	detail, err := c.svc.GetPublicCatalogDetail(r.Context(), idOrSlug)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	mode := repository.StrVal(detail, "monetization")
	if mode == "" {
		mode = repository.StrVal(detail, "accessType")
	}
	if strings.EqualFold(mode, "TVOD") {
		w.Header().Set("Cache-Control", "private, no-store")
		userID := ExtractUserID(r, c.jwtSecret)
		if c.rentalStatus != nil && userID > 0 {
			contentID := repository.ToInt64(detail["id"])
			status, err := c.rentalStatus(r.Context(), userID, contentID)
			if err != nil {
				slog.Warn("catalog rental status unavailable", "contentID", contentID, "error", err)
			} else if status["active"] == true {
				// Existing Android releases read these fields from catalog detail.
				detail["isRented"] = 1
				detail["is_rented"] = 1
			}
		}
	}
	WriteJSON(w, map[string]interface{}{"data": detail, "result": detail, "content": detail})
}

func (c *CatalogController) PublicCategoryContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	_, parts := StripPrefixes(r.URL.Path, "api/v1/categories", "api/categories", "categories")
	if len(parts) == 0 || parts[0] == "" {
		c.PublicCategories(w, r)
		return
	}
	rows, err := c.svc.ListPublicCategoryContent(r.Context(), parts[0])
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"content": rows, "items": rows, "data": rows, "result": rows})
}

func (c *CatalogController) PublicCastList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	rows, err := c.svc.ListPublicCast(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"cast": rows, "data": rows, "result": rows, "items": rows})
}

func (c *CatalogController) PublicLegal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	_, parts := StripPrefixes(r.URL.Path, "api/v1/legal", "api/legal", "legal")
	if len(parts) >= 1 && parts[0] != "" {
		page, err := c.svc.GetLegalPageBySlug(r.Context(), parts[0])
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"data": page, "result": page, "page": page})
		return
	}
	rows, err := c.svc.ListLegalPages(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, map[string]interface{}{"result": rows, "data": rows, "items": rows})
}

func (c *CatalogController) AdminMoviesList(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		c.AdminMoviesItem(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	size, _ := strconv.Atoi(query.Get("size"))
	resp, err := c.svc.ListAdminMovies(r.Context(), page, size, repositories.MovieListFilter{
		Type:        query.Get("type"),
		ContentType: query.Get("contentType"),
		Language:    query.Get("language"),
		Title:       query.Get("q"),
		Status:      query.Get("status"),
	})
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CatalogController) AdminMoviesItem(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	idStr := parts[len(parts)-1]
	if idStr == "movies" {
		if r.Method == http.MethodPost {
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateAdminMovie(r.Context(), body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
			return
		}
		c.AdminMoviesList(w, r)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		out, svcErr := c.svc.GetAdminMovie(ctx, id)
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			WriteServiceError(w, service.NewServiceError(http.StatusGatewayTimeout, "load content details: database request timed out"))
			return
		}
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, out)
	case http.MethodPut, http.MethodPatch, http.MethodPost:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.UpdateAdminMovie(r.Context(), id, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.DeleteContent(r.Context(), id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *CatalogController) AdminTaxonomy(table string) http.HandlerFunc {
	allowed := map[string]bool{"categories": true, "genres": true, "languages": true, "content_types": true}
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowed[table] {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListTaxonomy(r.Context(), table)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			resp, svcErr := c.svc.CreateTaxonomy(r.Context(), table, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, resp)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (c *CatalogController) AdminTaxonomyItem(table, idField string) http.HandlerFunc {
	allowed := map[string]bool{"categories": true, "genres": true, "languages": true, "content_types": true}
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowed[table] {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		idStr := strings.TrimSpace(parts[len(parts)-1])
		if idStr == "" {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodPut, http.MethodPatch:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			arg, svcErr := c.svc.UpdateTaxonomy(r.Context(), table, idField, idStr, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": arg, "code": idStr, "status": "updated"})
		case http.MethodDelete:
			arg, svcErr := c.svc.DeleteTaxonomy(r.Context(), table, idField, idStr)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": arg, "code": idStr, "status": "deleted"})
		case http.MethodGet:
			row, svcErr := c.svc.GetTaxonomyItem(r.Context(), table, idField, idStr)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, row)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (c *CatalogController) AdminCast(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := c.svc.ListCastMembers(r.Context())
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rows)
	case http.MethodPost:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		created, svcErr := c.svc.CreateCastMember(r.Context(), body)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteStatusJSON(w, http.StatusCreated, created)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *CatalogController) AdminCastItem(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	id, err := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.UpdateCastMember(r.Context(), id, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.DeleteCastMember(r.Context(), id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *CatalogController) AdminSeries(w http.ResponseWriter, r *http.Request) {
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/series", "api/admin/series", "admin/series")
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListSeries(r.Context())
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, map[string]interface{}{"data": rows, "items": rows, "content": rows, "total": len(rows)})
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateSeries(r.Context(), body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	seriesID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid series id", http.StatusBadRequest)
		return
	}
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			row, svcErr := c.svc.GetSeries(r.Context(), seriesID)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, row)
		case http.MethodPut, http.MethodPatch, http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if svcErr := c.svc.UpdateSeries(r.Context(), seriesID, body); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": seriesID, "status": "updated"})
		case http.MethodDelete:
			if svcErr := c.svc.DeleteSeries(r.Context(), seriesID); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": seriesID, "status": "deleted"})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	if parts[1] == "seasons" {
		c.handleSeasons(w, r, seriesID, parts[2:])
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *CatalogController) handleSeasons(w http.ResponseWriter, r *http.Request, seriesID int64, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListSeasons(r.Context(), seriesID)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateSeason(r.Context(), seriesID, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	seasonID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid season id", http.StatusBadRequest)
		return
	}
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodPut, http.MethodPatch:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if svcErr := c.svc.UpdateSeason(r.Context(), seriesID, seasonID, body); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": seasonID, "status": "updated"})
		case http.MethodDelete:
			if svcErr := c.svc.DeleteSeason(r.Context(), seriesID, seasonID); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": seasonID, "status": "deleted"})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	if parts[1] == "episodes" {
		c.handleEpisodes(w, r, seriesID, seasonID, parts[2:])
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *CatalogController) handleEpisodes(w http.ResponseWriter, r *http.Request, seriesID, seasonID int64, parts []string) {
	seasons, err := c.svc.ListSeasons(r.Context(), seriesID)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	found := false
	for _, season := range seasons {
		if repository.ToInt64(season["id"]) == seasonID {
			found = true
			break
		}
	}
	if !found {
		WriteErrorJSON(w, http.StatusNotFound, "Season not found in this series")
		return
	}

	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListEpisodes(r.Context(), seasonID)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateEpisode(r.Context(), seasonID, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	episodeID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid episode id", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.UpdateEpisode(r.Context(), seasonID, episodeID, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": episodeID, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.DeleteEpisode(r.Context(), seasonID, episodeID); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": episodeID, "status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *CatalogController) AdminLiveChannels(w http.ResponseWriter, r *http.Request) {
	path, parts := StripPrefixes(r.URL.Path, "api/v1/admin/live/channels", "api/admin/live/channels", "admin/live/channels")
	if path == "" {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListTableRows(r.Context(), "live_channels", "display_order ASC NULLS LAST, id DESC")
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateTableRow(r.Context(), "live_channels", body, service.LiveChannelCols)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	c.handleTableItemMutation(w, r, "live_channels", id, service.LiveChannelCols)
}

func (c *CatalogController) AdminLiveEvents(w http.ResponseWriter, r *http.Request) {
	path, parts := StripPrefixes(r.URL.Path, "api/v1/admin/live/events", "api/admin/live/events", "admin/live/events")
	if path == "" {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListTableRows(r.Context(), "live_events", "id DESC")
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateTableRow(r.Context(), "live_events", body, service.LiveEventCols)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	c.handleTableItemMutation(w, r, "live_events", id, service.LiveEventCols)
}

func (c *CatalogController) handleTableItemMutation(w http.ResponseWriter, r *http.Request, table string, id int64, allowed map[string]bool) {
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.UpdateTableRow(r.Context(), table, id, body, allowed); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.DeleteTableRow(r.Context(), table, id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *CatalogController) AdminSimpleCRUD(table string, allowed map[string]bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		var idStr string
		if len(parts) > 0 {
			last := parts[len(parts)-1]
			if _, err := strconv.ParseInt(last, 10, 64); err == nil {
				idStr = last
			}
		}
		if idStr == "" {
			switch r.Method {
			case http.MethodGet:
				rows, err := c.svc.ListTableRows(r.Context(), table, "id DESC")
				if err != nil {
					WriteServiceError(w, err)
					return
				}
				WriteJSON(w, rows)
			case http.MethodPost:
				body, err := DecodeJSONMap(r, false)
				if err != nil {
					http.Error(w, "invalid json", http.StatusBadRequest)
					return
				}
				created, svcErr := c.svc.CreateTableRow(r.Context(), table, body, allowed)
				if svcErr != nil {
					WriteServiceError(w, svcErr)
					return
				}
				WriteStatusJSON(w, http.StatusCreated, created)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}
		id, _ := strconv.ParseInt(idStr, 10, 64)
		c.handleTableItemMutation(w, r, table, id, allowed)
	}
}

func (c *CatalogController) AdminSections(w http.ResponseWriter, r *http.Request) {
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/cms/sections", "api/admin/cms/sections", "admin/cms/sections")
	if len(parts) == 0 {
		c.AdminSimpleCRUD("sections", service.SectionCols)(w, r)
		return
	}
	if len(parts) == 1 && parts[0] == "reorder" {
		if r.Method != http.MethodPut {
			WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			WriteErrorJSON(w, http.StatusBadRequest, "Invalid rail order")
			return
		}
		if err := c.svc.ReorderSections(r.Context(), body); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "updated"})
		return
	}
	sectionID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || sectionID <= 0 {
		WriteErrorJSON(w, http.StatusBadRequest, "Invalid home row ID")
		return
	}
	if len(parts) == 2 && parts[1] == "items" {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListSectionItems(r.Context(), sectionID)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.AddSectionItem(r.Context(), sectionID, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	if len(parts) == 3 && parts[1] == "items" && r.Method == http.MethodDelete {
		itemID, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || itemID <= 0 {
			WriteErrorJSON(w, http.StatusBadRequest, "Invalid home row item ID")
			return
		}
		if err := c.svc.RemoveSectionItem(r.Context(), sectionID, itemID); err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": itemID, "status": "deleted"})
		return
	}
	if len(parts) != 1 {
		WriteErrorJSON(w, http.StatusNotFound, "Home row endpoint not found")
		return
	}
	c.handleTableItemMutation(w, r, "sections", sectionID, service.SectionCols)
}

func (c *CatalogController) AdminIntroVideo(w http.ResponseWriter, r *http.Request) {
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/intro-video", "api/admin/intro-video", "admin/intro-video")
	if len(parts) == 2 && parts[1] == "activate" {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		_ = c.svc.ActivateIntroVideo(r.Context(), id)
		WriteJSON(w, map[string]interface{}{"id": id, "status": "activated"})
		return
	}
	c.AdminSimpleCRUD("intro_videos", service.IntroVideoCols)(w, r)
}

func (c *CatalogController) AdminLegal(w http.ResponseWriter, r *http.Request) {
	path, parts := StripPrefixes(r.URL.Path, "api/v1/admin/legal", "api/admin/legal", "admin/legal")
	if path == "" {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.ListLegalPages(r.Context())
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.CreateTableRow(r.Context(), "legal_pages", body, service.LegalPageCols)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	key := parts[0]
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.UpdateLegalPage(r.Context(), key, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "updated", "key": key})
	case http.MethodDelete:
		if svcErr := c.svc.DeleteLegalPage(r.Context(), key); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"status": "deleted", "key": key})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
