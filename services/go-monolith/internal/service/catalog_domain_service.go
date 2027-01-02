package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/notification"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/async"
	"gorm.io/gorm"
)

var (
	SeasonCols       = map[string]bool{"series_id": true, "season_number": true, "title": true, "description": true, "synopsis": true, "poster_url": true, "release_year": true, "release_date": true, "is_active": true, "created_at": true, "updated_at": true}
	EpisodeCols      = map[string]bool{"season_id": true, "episode_number": true, "rent_price": true, "validity_hours": true, "title": true, "description": true, "synopsis": true, "duration_seconds": true, "duration_minutes": true, "thumbnail_url": true, "still_image_url": true, "video_url": true, "bunny_video_guid": true, "video_asset_id": true, "access_type": true, "is_free_preview": true, "is_premium": true, "status": true, "release_date": true, "published_at": true, "created_at": true, "updated_at": true}
	LiveChannelCols  = map[string]bool{"name": true, "slug": true, "description": true, "logo_url": true, "poster_url": true, "stream_url": true, "hls_stream_url": true, "epg_url": true, "drm_license_url": true, "category": true, "language_code": true, "access_type": true, "channel_number": true, "is_live": true, "is_active": true, "is_premium": true, "is_drm_protected": true, "status": true, "display_order": true, "created_at": true, "updated_at": true}
	LiveEventCols    = map[string]bool{"channel_id": true, "title": true, "slug": true, "description": true, "poster_url": true, "stream_url": true, "hls_stream_url": true, "start_time": true, "end_time": true, "scheduled_start": true, "scheduled_end": true, "status": true, "access_type": true, "is_premium": true, "is_ppv": true, "ppv_price": true, "is_drm_protected": true, "created_at": true, "updated_at": true}
	BannerCols       = map[string]bool{"action_url": true, "display_order": true, "image_url": true, "is_active": true, "title": true, "content_id": true, "subtitle": true, "mobile_image_url": true, "trailer_url": true, "target_url": true, "placement": true, "page_slug": true, "start_time": true, "end_time": true, "created_at": true, "updated_at": true}
	PortalBannerCols = map[string]bool{"title": true, "subtitle": true, "image_url": true, "mobile_image_url": true, "target_url": true, "portal_key": true, "content_id": true, "button_label": true, "display_order": true, "is_active": true, "created_at": true, "updated_at": true}
	IntroVideoCols   = map[string]bool{"title": true, "description": true, "video_url": true, "poster_url": true, "cta_label": true, "is_active": true, "display_order": true, "created_at": true, "updated_at": true}
	SectionCols      = map[string]bool{"title": true, "slug": true, "section_type": true, "target_audience": true, "page_id": true, "display_order": true, "is_active": true, "layout": true, "auto_fetch_limit": true, "content_type_filter": true, "category_id": true, "genre_id": true, "created_at": true, "updated_at": true}
	SectionItemCols  = map[string]bool{"section_id": true, "content_id": true, "display_order": true, "created_at": true}
	LegalPageCols    = map[string]bool{"slug": true, "title": true, "content": true, "is_published": true, "is_active": true, "version": true, "created_at": true, "updated_at": true}
)

// CatalogDomainService orchestrates public catalog, admin movies, series, taxonomies, live, and CMS operations.
type CatalogDomainService struct {
	repo  repositories.CatalogAdminRepository
	email *notification.EmailSender

	async *async.Dispatcher
}

// NewCatalogDomainService creates a CatalogDomainService.
func NewCatalogDomainService(
	repo repositories.CatalogAdminRepository,
	email *notification.EmailSender,

	asyncDispatcher *async.Dispatcher,
) *CatalogDomainService {
	return &CatalogDomainService{repo: repo, email: email, async: asyncDispatcher}
}

func (s *CatalogDomainService) ListPublicTaxonomies(ctx context.Context, table string, activeOnly bool) ([]map[string]interface{}, error) {
	return s.repo.ListPublicTaxonomies(ctx, table, activeOnly)
}

func (s *CatalogDomainService) ListPublicSections(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListPublicSectionsWithItems(ctx)
}

func (s *CatalogDomainService) ListPublicSectionItems(ctx context.Context, sectionID int64, language string) ([]map[string]interface{}, error) {
	return s.repo.ListPublicSectionItems(ctx, sectionID, language)
}

func (s *CatalogDomainService) ListPublicBanners(ctx context.Context, activeOnly bool, platform string) ([]map[string]interface{}, error) {
	return s.repo.ListPublicBanners(ctx, activeOnly, platform)
}

func (s *CatalogDomainService) GetPublicCatalogDetail(ctx context.Context, idOrSlug string) (map[string]interface{}, error) {
	bunnyHost := strings.TrimRight(strings.TrimSpace(os.Getenv("BUNNY_STREAM_CDN_HOSTNAME")), "/")
	row, err := s.repo.GetPublicCatalogDetail(ctx, idOrSlug, bunnyHost)
	if err != nil {
		return nil, NotFoundErr("content not found")
	}
	return row, nil
}

func (s *CatalogDomainService) ListPublicSeasonEpisodes(ctx context.Context, seasonID int64) ([]map[string]interface{}, error) {
	return s.repo.ListPublicEpisodes(ctx, seasonID)
}

func (s *CatalogDomainService) ListPublicCategoryContent(ctx context.Context, catIDOrSlug string) ([]map[string]interface{}, error) {
	return s.repo.ListPublicCategoryContent(ctx, catIDOrSlug)
}

func (s *CatalogDomainService) ListPublicCast(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListCastMembers(ctx)
}

func (s *CatalogDomainService) GetLegalPageBySlug(ctx context.Context, slug string) (map[string]interface{}, error) {
	row, err := s.repo.GetLegalPageBySlug(ctx, slug)
	if err != nil {
		return nil, NotFoundErr("legal page not found")
	}
	return row, nil
}

func (s *CatalogDomainService) ListPublishedByLanguage(ctx context.Context, lang string) ([]map[string]interface{}, error) {
	where, args := repository.LanguageWhere(lang)
	return s.repo.ListPublishedByLanguage(ctx, where, args)
}

func (s *CatalogDomainService) GetActiveIntroVideo(ctx context.Context) (map[string]interface{}, error) {
	row, err := s.repo.GetActiveIntroVideo(ctx)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return map[string]interface{}{"data": nil, "videoUrl": "", "video_url": ""}, nil
	}
	vurl := ""
	for _, k := range []string{"videoUrl", "video_url", "hlsUrl", "hls_url", "streamUrl", "stream_url", "url"} {
		if sv, ok := row[k].(string); ok && strings.TrimSpace(sv) != "" {
			vurl = strings.TrimSpace(sv)
			break
		}
	}
	row["videoUrl"] = vurl
	row["video_url"] = vurl
	return map[string]interface{}{"data": row, "result": row, "videoUrl": vurl, "video_url": vurl, "title": row["title"]}, nil
}

func (s *CatalogDomainService) ListActivePortalBanners(ctx context.Context, portalKey string, language string) ([]map[string]interface{}, error) {
	return s.repo.ListActivePortalBanners(ctx, portalKey, language)
}

func (s *CatalogDomainService) ListLegalPages(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListLegalPages(ctx)
}

func (s *CatalogDomainService) ListAdminMovies(ctx context.Context, page, size int, filter repositories.MovieListFilter) (map[string]interface{}, error) {
	return s.listMovies(ctx, page, size, filter, false)
}

func (s *CatalogDomainService) ListPublicMovies(ctx context.Context, page, size int, contentType string) (map[string]interface{}, error) {
	return s.listMovies(ctx, page, size, repositories.MovieListFilter{Type: contentType}, true)
}

func (s *CatalogDomainService) listMovies(ctx context.Context, page, size int, filter repositories.MovieListFilter, publishedOnly bool) (map[string]interface{}, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 1000 {
		size = 1000
	}
	offset := (page - 1) * size
	filter.Type = strings.ToUpper(strings.TrimSpace(filter.Type))
	filter.ContentType = strings.ToUpper(strings.TrimSpace(filter.ContentType))
	filter.Language = strings.ToLower(strings.TrimSpace(filter.Language))
	filter.Title = strings.TrimSpace(filter.Title)
	rows, total, err := s.repo.ListMovies(ctx, filter, size, offset, publishedOnly)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"content":        rows,
		"data":           rows,
		"items":          rows,
		"page":           page,
		"size":           size,
		"total_elements": total,
		"totalElements":  total,
		"total":          total,
		"total_pages":    (total + int64(size) - 1) / int64(size),
		"last":           int64(offset+len(rows)) >= total,
	}, nil
}

func (s *CatalogDomainService) GetAdminMovie(ctx context.Context, id int64) (map[string]interface{}, error) {
	row, err := s.repo.GetAdminMovie(ctx, id, os.Getenv("BUNNY_STREAM_CDN_HOSTNAME"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundErr("not found")
	}
	return row, err
}

func (s *CatalogDomainService) resolveProducerOnContent(ctx context.Context, body map[string]interface{}) {
	if body == nil {
		return
	}
	for _, k := range []string{"producerId", "producer_id"} {
		if v, ok := body[k]; ok {
			if k == "producerId" {
				delete(body, "producerId")
			}
			switch t := v.(type) {
			case float64:
				if t > 0 {
					body["producer_id"] = int64(t)
				} else {
					body["producer_id"] = nil
				}
			case int64:
				if t > 0 {
					body["producer_id"] = t
				} else {
					body["producer_id"] = nil
				}
			case int:
				if t > 0 {
					body["producer_id"] = int64(t)
				} else {
					body["producer_id"] = nil
				}
			case string:
				sv := strings.TrimSpace(t)
				if sv == "" {
					body["producer_id"] = nil
				} else if n, err := strconv.ParseInt(sv, 10, 64); err == nil {
					body["producer_id"] = n
				}
			}
		}
	}
	for _, pk := range []string{"producer", "productionHouse", "production_house", "productionName", "production_name", "producerName"} {
		v, ok := body[pk]
		if !ok {
			continue
		}
		var name string
		switch t := v.(type) {
		case []interface{}:
			if len(t) > 0 {
				name = strings.TrimSpace(fmt.Sprintf("%v", t[0]))
			}
		case []string:
			if len(t) > 0 {
				name = strings.TrimSpace(t[0])
			}
		case string:
			name = strings.TrimSpace(t)
		}
		if name != "" && name != "<nil>" {
			body["production_name"] = name
			if _, hasID := body["producer_id"]; !hasID {
				if pid := s.repo.ResolveProducerIDByName(ctx, name); pid > 0 {
					body["producer_id"] = pid
				}
			}
			break
		} else if pk == "producer" {
			body["producer_id"] = nil
			body["production_name"] = nil
		}
	}
	delete(body, "producer")
}

func (s *CatalogDomainService) CreateAdminMovie(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	rawBody := make(map[string]interface{}, len(body))
	for k, v := range body {
		rawBody[k] = v
	}
	s.resolveProducerOnContent(ctx, body)
	normalized := repository.NormalizeContentWriteBody(body)
	created, _, err := s.repo.CreateAdminMovie(ctx, normalized, rawBody)
	return created, err
}

func (s *CatalogDomainService) UpdateAdminMovie(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	rawBody := make(map[string]interface{}, len(body))
	for k, v := range body {
		rawBody[k] = v
	}
	s.resolveProducerOnContent(ctx, body)
	normalized := repository.NormalizeContentWriteBody(body)
	if err := s.repo.UpdateAdminMovie(ctx, id, normalized, rawBody); err != nil {
		return err
	}
	if st, _ := normalized["status"].(string); strings.ToUpper(st) == "PUBLISHED" {
		title, _, pEmail := s.repo.GetPublishedContentNotificationTarget(ctx, id)
		if pEmail != "" && s.email != nil {
			subj, msg := notification.ContentPublishedEmail(title)
			s.async.Go("email.content.published", func(bg context.Context) {
				if err := s.email.Send(bg, pEmail, subj, msg); err == nil {
					s.repo.RecordNotificationHistory(bg, "EMAIL", pEmail, subj, "Content published", "sent", "ok")
				} else {
					s.repo.RecordNotificationHistory(bg, "EMAIL", pEmail, subj, "Content published", "failed", err.Error())
				}
			})
		}
	}
	return nil
}

func (s *CatalogDomainService) DeleteContent(ctx context.Context, id int64) error {
	return s.repo.DeleteContent(ctx, id)
}

func (s *CatalogDomainService) ListSeries(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListSeries(ctx)
}

func (s *CatalogDomainService) CreateSeries(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	clean := repository.NormalizeContentWriteBody(body)
	repository.NormalizeSeriesBanner(clean)
	copySeriesMetadata(clean, body)
	if err := validateSeriesRental(clean); err != nil {
		return nil, err
	}
	row, err := s.repo.CreateSeries(ctx, clean)
	return row, mapSeriesWriteError(err)
}

func (s *CatalogDomainService) GetSeries(ctx context.Context, id int64) (map[string]interface{}, error) {
	row, err := s.repo.GetSeries(ctx, id)
	if err != nil {
		return nil, mapSeriesWriteError(err)
	}
	return row, nil
}

func (s *CatalogDomainService) UpdateSeries(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	clean := repository.NormalizeContentWriteBody(body)
	repository.NormalizeSeriesBanner(clean)
	copySeriesMetadata(clean, body)
	// Partial edits must validate against persisted terms, rather than require
	// clients to resend an unchanged price or duration.
	if _, mode := clean["monetization"]; mode || hasSeriesRentalField(clean) {
		current, err := s.repo.GetSeries(ctx, id)
		if err != nil {
			return mapSeriesWriteError(err)
		}
		terms := map[string]interface{}{
			"monetization":   repository.FirstNonNil(current["monetization"], current["access_type"], current["accessType"]),
			"rent_price":     repository.FirstNonNil(current["rent_price"], current["rentPrice"]),
			"validity_hours": repository.FirstNonNil(current["validity_hours"], current["validityHours"]),
		}
		for k, v := range clean {
			terms[k] = v
		}
		if _, modeSet := clean["monetization"]; !modeSet {
			if access, ok := clean["access_type"]; ok {
				terms["monetization"] = access
			}
		}
		if err := validateSeriesRental(terms); err != nil {
			return err
		}
	}
	return mapSeriesWriteError(s.repo.UpdateSeries(ctx, id, clean))
}

// Taxonomy links are persisted separately from the contents row. Retain only
// explicitly supplied fields so an unrelated patch cannot clear existing links.
func copySeriesMetadata(clean, raw map[string]interface{}) {
	for _, key := range []string{"categories", "category", "genres", "genre", "producer", "productionHouse", "producerName"} {
		if v, ok := raw[key]; ok {
			clean[key] = v
		}
	}
}

func hasSeriesRentalField(body map[string]interface{}) bool {
	_, price := body["rent_price"]
	_, hours := body["validity_hours"]
	_, access := body["access_type"]
	return price || hours || access
}

func validateSeriesRental(body map[string]interface{}) error {
	mode := repository.FirstNonNil(body["monetization"], body["access_type"])
	if !strings.EqualFold(strings.TrimSpace(fmt.Sprint(mode)), "TVOD") {
		return nil
	}
	rawPrice := body["rent_price"]
	price, priceErr := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(rawPrice)), 64)
	if priceErr != nil || rawPrice == nil || math.IsNaN(price) || math.IsInf(price, 0) || price < 0 || (price > 0 && price < 1) || price > 99999999 {
		return BadRequestErr("Enter ₹0 for episode-only rentals or at least ₹1 for the complete series.")
	}
	if price == 0 {
		return nil
	}
	hours := repository.ToFloat64Any(body["validity_hours"])
	if math.IsNaN(hours) || math.IsInf(hours, 0) || hours < 1 || hours > math.MaxInt32 || math.Trunc(hours) != hours {
		return BadRequestErr("Enter the series rental validity in whole hours.")
	}
	return nil
}

func (s *CatalogDomainService) DeleteSeries(ctx context.Context, id int64) error {
	return mapSeriesWriteError(s.repo.DeleteSeriesCascade(ctx, id))
}

func (s *CatalogDomainService) ListSeasons(ctx context.Context, seriesID int64) ([]map[string]interface{}, error) {
	rows, err := s.repo.ListSeasons(ctx, seriesID)
	return rows, mapSeriesWriteError(err)
}

func (s *CatalogDomainService) CreateSeason(ctx context.Context, seriesID int64, body map[string]interface{}) (map[string]interface{}, error) {
	clean := repository.NormalizeSnakeBody(body, SeasonCols)
	delete(clean, "id")
	delete(clean, "series_id")
	if err := validateSeasonWrite(clean, true); err != nil {
		return nil, err
	}
	row, err := s.repo.CreateSeason(ctx, seriesID, clean)
	return row, mapSeriesWriteError(err)
}

func (s *CatalogDomainService) UpdateSeason(ctx context.Context, seriesID, seasonID int64, body map[string]interface{}) error {
	clean := repository.NormalizeSnakeBody(body, SeasonCols)
	delete(clean, "id")
	delete(clean, "series_id")
	if err := validateSeasonWrite(clean, false); err != nil {
		return err
	}
	return mapSeriesWriteError(s.repo.UpdateSeason(ctx, seriesID, seasonID, clean))
}

func (s *CatalogDomainService) DeleteSeason(ctx context.Context, seriesID, seasonID int64) error {
	return mapSeriesWriteError(s.repo.DeleteSeasonCascade(ctx, seriesID, seasonID))
}

func validateSeasonWrite(body map[string]interface{}, required bool) error {
	if raw, exists := body["season_number"]; exists || required {
		number := repository.ToInt64(raw)
		if number <= 0 || number > 2147483647 {
			return BadRequestErr("Enter a positive whole season number.")
		}
		if v, ok := raw.(float64); ok && v != float64(number) {
			return BadRequestErr("Enter a positive whole season number.")
		}
		body["season_number"] = number
	}
	if raw, exists := body["release_date"]; exists && raw != nil {
		date, ok := raw.(string)
		if !ok {
			return BadRequestErr("Enter a valid season release date.")
		}
		date = strings.TrimSpace(date)
		if date == "" {
			body["release_date"] = nil
		} else if _, err := time.Parse("2006-01-02", date); err != nil {
			return BadRequestErr("Enter a valid season release date (YYYY-MM-DD).")
		} else {
			body["release_date"] = date
		}
	}
	return nil
}

func mapSeriesWriteError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NotFoundErr("Web series or season not found.")
	}
	if errors.Is(err, repository.ErrSeriesMetadataInvalid) {
		return BadRequestErr("Choose valid existing categories, genres and producer details before saving the series.")
	}
	if errors.Is(err, repository.ErrSeriesMappingConflict) {
		return ConflictErr("This web series has a conflicting catalog relationship. Contact support.")
	}
	if errors.Is(err, repository.ErrSeasonNumberConflict) {
		return ConflictErr("A season with this number already exists.")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ConflictErr("These series or season details already exist.")
	}
	return err
}

func (s *CatalogDomainService) ListEpisodes(ctx context.Context, seasonID int64) ([]map[string]interface{}, error) {
	return s.repo.ListEpisodes(ctx, seasonID)
}

func (s *CatalogDomainService) CreateEpisode(ctx context.Context, seasonID int64, body map[string]interface{}) (map[string]interface{}, error) {
	clean := repository.NormalizeSnakeBody(body, EpisodeCols)
	delete(clean, "id")
	if err := validateEpisodeRental(clean); err != nil {
		return nil, err
	}
	created, err := s.repo.CreateEpisode(ctx, seasonID, clean)
	return created, mapEpisodeWriteError(err)
}

func (s *CatalogDomainService) UpdateEpisode(ctx context.Context, seasonID, episodeID int64, body map[string]interface{}) error {
	clean := repository.NormalizeSnakeBody(body, EpisodeCols)
	delete(clean, "id")
	if err := validateEpisodeRental(clean); err != nil {
		return err
	}
	return mapEpisodeWriteError(s.repo.UpdateEpisode(ctx, seasonID, episodeID, clean))
}

func mapEpisodeWriteError(err error) error {
	if errors.Is(err, repository.ErrEpisodeRentalSchemaNotReady) {
		return NewServiceJSONError(409, map[string]interface{}{
			"code":    "EPISODE_RENTAL_SCHEMA_NOT_READY",
			"message": "Episode rental pricing is not enabled on this server. Ask your administrator to apply Goose migration 0016, then retry.",
		})
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NotFoundErr("Episode not found in this season.")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ConflictErr("An episode with these details already exists in this season.")
	}
	return err
}

func validateEpisodeRental(body map[string]interface{}) error {
	raw, exists := body["rent_price"]
	if !exists {
		return nil
	}
	price := repository.ToFloat64Any(raw)
	if price < 0 || (price > 0 && price < 1) || price > 99999999 {
		return BadRequestErr("Episode rental price must be zero or at least ₹1")
	}
	if price > 0 && repository.ToInt64(body["validity_hours"]) <= 0 {
		return BadRequestErr("Enter a positive episode rental duration")
	}
	return nil
}

func (s *CatalogDomainService) DeleteEpisode(ctx context.Context, seasonID, episodeID int64) error {
	return s.repo.DeleteEpisode(ctx, seasonID, episodeID)
}

func (s *CatalogDomainService) ListTaxonomy(ctx context.Context, table string) ([]map[string]interface{}, error) {
	return s.repo.ListTaxonomy(ctx, table)
}

func (s *CatalogDomainService) CreateTaxonomy(ctx context.Context, table string, body map[string]interface{}) (map[string]interface{}, error) {
	resp, err := s.repo.CreateTaxonomy(ctx, table, body)
	if err != nil && err.Error() == "empty payload" {
		return nil, BadRequestErr("empty payload")
	}
	return resp, err
}

func (s *CatalogDomainService) GetTaxonomyItem(ctx context.Context, table, idField, idStr string) (map[string]interface{}, error) {
	row, err := s.repo.GetTaxonomyItem(ctx, table, idField, idStr)
	if err != nil {
		if err.Error() == "invalid id" {
			return nil, BadRequestErr("invalid id")
		}
		return nil, NotFoundErr("not found")
	}
	return row, nil
}

func (s *CatalogDomainService) UpdateTaxonomy(ctx context.Context, table, idField, idStr string, body map[string]interface{}) (interface{}, error) {
	res, err := s.repo.UpdateTaxonomy(ctx, table, idField, idStr, body)
	if err != nil && err.Error() == "invalid id" {
		return nil, BadRequestErr("invalid id")
	}
	return res, err
}

func (s *CatalogDomainService) DeleteTaxonomy(ctx context.Context, table, idField, idStr string) (interface{}, error) {
	res, err := s.repo.DeleteTaxonomy(ctx, table, idField, idStr)
	if err != nil && err.Error() == "invalid id" {
		return nil, BadRequestErr("invalid id")
	}
	return res, err
}

func (s *CatalogDomainService) ListCastMembers(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListCastMembers(ctx)
}

func (s *CatalogDomainService) CreateCastMember(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	return s.repo.CreateCastMember(ctx, repository.SanitizeCastBody(body))
}

func (s *CatalogDomainService) UpdateCastMember(ctx context.Context, id int64, body map[string]interface{}) error {
	return s.repo.UpdateCastMember(ctx, id, repository.SanitizeCastBody(body))
}

func (s *CatalogDomainService) DeleteCastMember(ctx context.Context, id int64) error {
	return s.repo.DeleteCastMember(ctx, id)
}

func (s *CatalogDomainService) ListTableRows(ctx context.Context, table, orderBy string) ([]map[string]interface{}, error) {
	return s.repo.ListTableRows(ctx, table, orderBy)
}

func (s *CatalogDomainService) CreateTableRow(ctx context.Context, table string, body map[string]interface{}, allowed map[string]bool) (map[string]interface{}, error) {
	if body["active"] != nil && body["is_active"] == nil && body["isActive"] == nil {
		body["is_active"] = body["active"]
	}
	clean := repository.NormalizeSnakeBody(body, allowed)
	if table == "live_channels" {
		return s.createLiveChannel(ctx, clean)
	}
	if table == "sections" {
		if err := setSectionVisibility(clean, body); err != nil {
			return nil, err
		}
		setSectionTypeColumns(clean, body, "CURATED")
		if err := setSectionPortal(clean, body); err != nil {
			return nil, err
		}
		if slug, _ := clean["slug"].(string); strings.TrimSpace(slug) == "" {
			if title, _ := clean["title"].(string); strings.TrimSpace(title) != "" {
				sSlug := strings.ToLower(strings.TrimSpace(title))
				sSlug = strings.ReplaceAll(sSlug, " ", "-")
				clean["slug"] = fmt.Sprintf("%s-%d", sSlug, time.Now().Unix()%10000)
			}
		}
	}
	return s.repo.CreateTableRow(ctx, table, clean)
}

func (s *CatalogDomainService) createLiveChannel(ctx context.Context, clean map[string]interface{}) (map[string]interface{}, error) {
	name, _ := clean["name"].(string)
	if strings.TrimSpace(name) == "" {
		return nil, BadRequestErr("Channel name is required")
	}
	slug, ok := clean["slug"].(string)
	if clean["slug"] != nil && !ok {
		return nil, BadRequestErr("Channel slug must be a string")
	}
	slug = strings.TrimSpace(slug)
	generated := slug == ""
	if generated {
		slug = repository.Slugify(name)
		slug = strings.TrimRight(slug[:min(len(slug), 64)], "-")
		if slug == "" {
			slug = "channel"
		}
	}
	clean["slug"] = slug
	row, err := s.repo.CreateTableRow(ctx, "live_channels", clean)
	if generated && isDuplicateLiveChannel(err) {
		// Let the database arbitrate concurrent requests for the same name.
		clean["slug"] = slug + "-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
		row, err = s.repo.CreateTableRow(ctx, "live_channels", clean)
	}
	return row, mapLiveChannelWriteError(err)
}

func isDuplicateLiveChannel(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func mapLiveChannelWriteError(err error) error {
	if isDuplicateLiveChannel(err) {
		return ConflictErr("A live channel already uses these details")
	}
	return err
}

func (s *CatalogDomainService) UpdateTableRow(ctx context.Context, table string, id int64, body map[string]interface{}, allowed map[string]bool) error {
	if body["active"] != nil && body["is_active"] == nil && body["isActive"] == nil {
		body["is_active"] = body["active"]
	}
	clean := repository.NormalizeSnakeBody(body, allowed)
	if table == "live_channels" {
		slug, ok := clean["slug"].(string)
		if clean["slug"] != nil && !ok {
			return BadRequestErr("Channel slug must be a string")
		}
		if slug = strings.TrimSpace(slug); slug == "" {
			delete(clean, "slug")
		} else {
			clean["slug"] = slug
		}
		return mapLiveChannelWriteError(s.repo.UpdateTableRow(ctx, table, id, clean))
	}
	if table == "sections" {
		if err := setSectionVisibility(clean, body); err != nil {
			return err
		}
		setSectionTypeColumns(clean, body, "")
		if err := setSectionPortal(clean, body); err != nil {
			return err
		}
		return mapSectionWriteError(s.repo.UpdateTableRow(ctx, table, id, clean))
	}
	return s.repo.UpdateTableRow(ctx, table, id, clean)
}

// The portal is stored in the existing unique slug. Legacy writes without a
// portal field retain their original slug and visibility.
func setSectionPortal(clean, body map[string]interface{}) error {
	value, present := body["portalScope"]
	if !present {
		value, present = body["portal_scope"]
	}
	if !present {
		return nil
	}
	scope, ok := value.(string)
	if !ok {
		return BadRequestErr("Select Kannada, All Indian Languages or Shared")
	}
	scope = strings.ToUpper(strings.TrimSpace(scope))
	prefix := ""
	switch scope {
	case repository.PortalKannada:
		prefix = "cms-kannada-"
	case repository.PortalAllIndian:
		prefix = "cms-all-indian-"
	case repository.PortalShared:
		prefix = "cms-shared-"
	default:
		return BadRequestErr("Invalid home rail portal")
	}
	title, _ := clean["title"].(string)
	slug := repository.Slugify(title)
	if slug == "" {
		slug = "rail"
	}
	slug = strings.TrimRight(slug[:min(len(slug), 100)], "-")
	clean["slug"] = prefix + slug + "-" + uuid.NewString()
	return nil
}

// Admin clients may send a complete row with stale snake_case aliases. The
// explicit visibility control must take precedence, including false.
func setSectionVisibility(clean, body map[string]interface{}) error {
	for _, key := range []string{"active", "isActive", "is_active"} {
		value, present := body[key]
		if !present || value == nil {
			continue
		}
		active, ok := value.(bool)
		if !ok {
			return BadRequestErr("Home row visibility must be true or false")
		}
		clean["is_active"] = active
		return nil
	}
	delete(clean, "is_active")
	return nil
}

func mapSectionWriteError(err error) error {
	if errors.Is(err, repository.ErrSectionLanguage) {
		return BadRequestErr("Remove titles that do not match the destination portal before moving this rail")
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NotFoundErr("Home row not found")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return NewServiceErrorWithCause(409, "Home row is linked to other records and cannot be removed", err)
	}
	return err
}

// Keep both column names in sync. The repository filters out columns absent from the schema.
func setSectionTypeColumns(clean, body map[string]interface{}, fallback string) {
	sectionType := fallback
	for _, key := range []string{"sectionType", "section_type", "type"} {
		if value, ok := body[key].(string); ok && strings.TrimSpace(value) != "" {
			sectionType = strings.TrimSpace(value)
			break
		}
	}
	if sectionType == "" {
		delete(clean, "section_type")
		return
	}
	clean["section_type"] = sectionType
	clean["type"] = sectionType
}

func (s *CatalogDomainService) ReorderSections(ctx context.Context, body map[string]interface{}) error {
	values, ok := body["ids"].([]interface{})
	if !ok || len(values) == 0 || len(values) > 1000 {
		return BadRequestErr("Provide the ordered rail IDs")
	}
	ids := make([]int64, 0, len(values))
	seen := map[int64]bool{}
	for _, value := range values {
		id := repository.ToInt64(value)
		if id <= 0 || seen[id] {
			return BadRequestErr("Rail IDs must be unique positive numbers")
		}
		ids = append(ids, id)
		seen[id] = true
	}
	err := s.repo.ReorderSections(ctx, ids)
	if errors.Is(err, repository.ErrSectionLanguage) {
		return BadRequestErr("Reorder rails within one portal at a time")
	}
	return mapSectionWriteError(err)
}

func (s *CatalogDomainService) DeleteTableRow(ctx context.Context, table string, id int64) error {
	err := s.repo.DeleteTableRow(ctx, table, id)
	if table == "sections" {
		return mapSectionWriteError(err)
	}
	return err
}

func (s *CatalogDomainService) ListSectionItems(ctx context.Context, sectionID int64) ([]map[string]interface{}, error) {
	return s.repo.ListSectionItems(ctx, sectionID)
}

func (s *CatalogDomainService) AddSectionItem(ctx context.Context, sectionID int64, body map[string]interface{}) (map[string]interface{}, error) {
	clean := repository.NormalizeSnakeBody(body, SectionItemCols)
	if repository.ToInt64(clean["content_id"]) <= 0 {
		return nil, BadRequestErr("Select a valid published title")
	}
	row, err := s.repo.AddSectionItem(ctx, sectionID, clean)
	if errors.Is(err, repository.ErrSectionLanguage) {
		return nil, BadRequestErr("Title language does not match this rail's portal")
	}
	if errors.Is(err, repository.ErrSectionUnpublished) {
		return nil, BadRequestErr("Only published titles may be attached to a rail")
	}
	if errors.Is(err, repository.ErrSectionDuplicate) {
		return nil, ConflictErr("Title is already attached to this rail")
	}
	if errors.Is(err, repository.ErrSectionResume) {
		return nil, BadRequestErr("Continue Watching is populated automatically")
	}
	return row, mapSectionWriteError(err)
}

func (s *CatalogDomainService) RemoveSectionItem(ctx context.Context, sectionID, itemID int64) error {
	return mapSectionWriteError(s.repo.RemoveSectionItem(ctx, sectionID, itemID))
}

func (s *CatalogDomainService) ActivateIntroVideo(ctx context.Context, id int64) error {
	return s.repo.ActivateIntroVideo(ctx, id)
}

func (s *CatalogDomainService) UpdateLegalPage(ctx context.Context, key string, body map[string]interface{}) error {
	clean := repository.NormalizeSnakeBody(body, LegalPageCols)
	return s.repo.UpdateLegalPage(ctx, key, clean)
}

func (s *CatalogDomainService) DeleteLegalPage(ctx context.Context, key string) error {
	return s.repo.DeleteLegalPage(ctx, key)
}
