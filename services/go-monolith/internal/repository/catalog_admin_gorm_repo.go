package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm/clause"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

type catalogAdminGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
}

// NewCatalogAdminGormRepository creates a GORM-backed CatalogAdminRepository.
func NewCatalogAdminGormRepository(db *gorm.DB, schema *SchemaHelper) repositories.CatalogAdminRepository {
	return &catalogAdminGormRepo{db: db, schema: schema}
}

func (r *catalogAdminGormRepo) ListPublicTaxonomies(ctx context.Context, table string, activeOnly bool) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table(table)
	if activeOnly {
		q = q.Where("COALESCE(is_active,true)=true")
	}
	cols := r.schema.TableColumns(table)
	switch {
	case cols["id"]:
		q = q.Order("id ASC")
	case cols["name"]:
		q = q.Order("name ASC")
	case cols["code"]:
		q = q.Order("code ASC")
	default:
		q = q.Order("id ASC")
	}
	if err := q.Find(&rows).Error; err != nil {
		return rows, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
		if rows[i]["id"] == nil && rows[i]["code"] != nil {
			rows[i]["id"] = rows[i]["code"]
		}
	}
	return rows, nil
}

// seriesPredicate recognizes text aliases and a verified series-to-title mapping
// with seasons. A legacy series ID alone is not proof: it can collide with a movie.
func seriesPredicate(alias string) string {
	const values = "('SERIES','WEBSERIES','TVSERIES','SHOW','SHOWS','TVSHOW','TVSHOWS','WEBSHOW','WEBSHOWS')"
	key := func(col string) string {
		return "REGEXP_REPLACE(UPPER(COALESCE(" + alias + "." + col + ",'')), '[[:space:]_-]+', '', 'g') IN " + values
	}
	return "(" + key("content_type") + " OR " + key("type") +
		" OR EXISTS (SELECT 1 FROM content_types ct WHERE ct.id::text = to_jsonb(" + alias + ")->>'content_type_id' AND (" +
		"REGEXP_REPLACE(UPPER(COALESCE(to_jsonb(ct)->>'slug','')), '[[:space:]_-]+', '', 'g') IN " + values +
		" OR REGEXP_REPLACE(UPPER(COALESCE(to_jsonb(ct)->>'name','')), '[[:space:]_-]+', '', 'g') IN " + values +
		" OR REGEXP_REPLACE(UPPER(COALESCE(to_jsonb(ct)->>'title','')), '[[:space:]_-]+', '', 'g') IN " + values + "))" +
		" OR EXISTS (SELECT 1 FROM series linked JOIN seasons ss ON ss.series_id = linked.id WHERE linked.content_id = " + alias + ".id))"
}

func seriesProjection(alias string) string {
	return alias + ".*, " + seriesPredicate(alias) + " AS catalog_is_series"
}

func (r *catalogAdminGormRepo) ListPublicSectionsWithItems(ctx context.Context) ([]map[string]interface{}, error) {
	secs := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("sections").Where("COALESCE(is_active,true)=true").
		Order("display_order ASC, id ASC").Find(&secs).Error; err != nil {
		return nil, err
	}
	if len(secs) == 0 {
		return secs, nil
	}

	ids := make([]int64, 0, len(secs))
	for _, s := range secs {
		ids = append(ids, ToInt64(s["id"]))
	}
	var rows []map[string]interface{}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT items.*
		FROM sections s
		CROSS JOIN LATERAL (
			SELECT c.*, `+seriesPredicate("c")+` AS catalog_is_series, si.section_id AS cms_section_id, si.display_order AS cms_item_order, si.id AS cms_item_id
			FROM section_items si
			JOIN contents c ON c.id = si.content_id
			WHERE si.section_id = s.id AND UPPER(c.status) = 'PUBLISHED'
			ORDER BY si.display_order, si.id
			LIMIT 30
		) items
		WHERE s.id IN ?
		ORDER BY items.cms_section_id, items.cms_item_order, items.cms_item_id
	`, ids).Scan(&rows).Error; err != nil {
		return nil, err
	}

	itemsBySection := make(map[int64][]map[string]interface{}, len(secs))
	for _, id := range ids {
		itemsBySection[id] = []map[string]interface{}{}
	}
	for _, row := range rows {
		sectionID := ToInt64(row["cms_section_id"])
		delete(row, "cms_section_id")
		delete(row, "cms_item_order")
		delete(row, "cms_item_id")
		itemsBySection[sectionID] = append(itemsBySection[sectionID], publicContentRow(row))
	}
	for i, section := range secs {
		items := itemsBySection[ids[i]]
		section = normalizeSectionRow(section)
		scope, _ := section["portalScope"].(string)
		if scope != PortalShared {
			filtered := make([]map[string]interface{}, 0, len(items))
			for _, item := range items {
				code, _ := item["original_language_code"].(string)
				if PortalMatchesLanguage(scope, code) {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		}
		section["items"], section["data"] = items, items
		secs[i] = section
	}
	return secs, nil
}

func (r *catalogAdminGormRepo) ListPublicSectionItems(ctx context.Context, sectionID int64, language string) ([]map[string]interface{}, error) {
	var section map[string]interface{}
	if err := r.db.WithContext(ctx).Table("sections").Where("id = ? AND COALESCE(is_active,true)=true", sectionID).Take(&section).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []map[string]interface{}{}, nil
		}
		return nil, err
	}
	section = normalizeSectionRow(section)
	scope, _ := section["portalScope"].(string)
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("contents").Select(seriesProjection("contents")).
		Joins("JOIN section_items si ON si.content_id = contents.id").
		Where("si.section_id = ? AND UPPER(contents.status) = 'PUBLISHED'", sectionID)
	if scope == PortalKannada {
		where, args := LanguageWhere("kannada")
		q = q.Where(where, args...)
	}
	if scope == PortalAllIndian {
		where, args := LanguageWhere("non-kannada")
		q = q.Where(where, args...)
	}
	if language != "" {
		where, args := LanguageWhere(language)
		q = q.Where(where, args...)
	}
	if err := q.Order("si.display_order ASC, si.id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = publicContentRow(rows[i])
	}
	return rows, nil
}

func (r *catalogAdminGormRepo) ListPublishedByLanguage(ctx context.Context, where string, args []interface{}) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("contents").Select(seriesProjection("contents")).Where("UPPER(COALESCE(status,'PUBLISHED'))='PUBLISHED'")
	if where != "" && where != "1=1" {
		q = q.Where(where, args...)
	}
	err := q.Order("created_at DESC").Limit(200).Find(&rows).Error
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		out = append(out, publicContentRow(row))
	}
	return out, err
}

func (r *catalogAdminGormRepo) GetActiveIntroVideo(ctx context.Context) (map[string]interface{}, error) {
	var row map[string]interface{}
	err := r.db.WithContext(ctx).Table("intro_videos").
		Where("COALESCE(is_active,true) = true").
		Order("id DESC").Limit(1).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil || len(row) == 0 {
		return nil, err
	}
	return NormalizeRow(row), nil
}

func (r *catalogAdminGormRepo) ListActivePortalBanners(ctx context.Context, portalKey string, language string) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("portal_banners").Where("COALESCE(is_active,true) = true")
	if pk := strings.TrimSpace(portalKey); pk != "" && !strings.EqualFold(pk, "all") {
		q = q.Where("LOWER(COALESCE(portal_key,'')) = LOWER(?)", pk)
	}
	// Remove portal banners for ALL_INDIAN content (Indian movies)
	if strings.EqualFold(language, "ALL_INDIAN") {
		return []map[string]interface{}{}, nil
	}
	cols := r.schema.TableColumns("portal_banners")
	if cols["display_order"] {
		q = q.Order("display_order ASC, id ASC")
	} else {
		q = q.Order("id ASC")
	}
	err := q.Find(&rows).Error
	if err != nil {
		return nil, err
	}
	// Override image URL for Kannada portal banners
	if strings.EqualFold(language, "KANNADA") {
		for i := range rows {
			rows[i]["image_url"] = "https://bunny.maxxpixels.com/cms-kannada/whatsapp-kannada-banner.jpg"
			rows[i]["ImageUrl"] = "https://bunny.maxxpixels.com/cms-kannada/whatsapp-kannada-banner.jpg"
		}
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

func (r *catalogAdminGormRepo) ListLegalPages(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("legal_pages").Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

func (r *catalogAdminGormRepo) GetLegalPageBySlug(ctx context.Context, slug string) (map[string]interface{}, error) {
	var row map[string]interface{}
	err := r.db.WithContext(ctx).Table("legal_pages").Where("LOWER(slug) = LOWER(?) OR id::text = ?", slug, slug).Take(&row).Error
	if err != nil {
		return nil, err
	}
	return NormalizeRow(row), nil
}

func (r *catalogAdminGormRepo) ListPublicBanners(ctx context.Context, activeOnly bool, platform string) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	columns := "b.*, COALESCE(c.original_language_code,'') as original_language_code, COALESCE(c.content_type,'') as content_type, COALESCE(c.slug,'') as content_slug, " + seriesPredicate("c") + " AS catalog_is_series"
	if r.schema.TableColumns("contents")["content_type_id"] {
		columns += ", c.content_type_id as content_type_id"
	}
	q := r.db.WithContext(ctx).Table("banners b").
		Select(columns).
		Joins("LEFT JOIN contents c ON c.id = b.content_id")
	if activeOnly {
		q = q.Where("COALESCE(b.is_active,true) = true")
	}
	if p := strings.TrimSpace(platform); p != "" && !strings.EqualFold(p, "ALL") {
		cols := r.schema.TableColumns("banners")
		if cols["platform"] {
			q = q.Where("COALESCE(NULLIF(UPPER(b.platform),''),'ALL') IN ('ALL', UPPER(?))", p)
		}
	}
	if err := q.Order("b.display_order ASC, b.id DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

func publicContentRow(row map[string]interface{}) map[string]interface{} {
	out := NormalizeRow(row)
	for key := range out {
		switch CamelToSnake(key) {
		case "hls_url", "hls_stream_url", "stream_url", "video_url", "video_asset_id",
			"bunny_video_guid", "master_playlist_url", "playback_manifest_url", "manifest_url",
			"source_url", "file_url", "drm_license_url", "google_drive_link",
			"producer_email", "producer_contact_phone", "agreement_url":
			delete(out, key)
		}
	}
	return out
}

func (r *catalogAdminGormRepo) GetPublicCatalogDetail(ctx context.Context, idOrSlug string, bunnyCDNHost string) (map[string]interface{}, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(idOrSlug), 10, 64)
	if err != nil || id <= 0 {
		r.db.WithContext(ctx).Table("contents").Select("id").Where("LOWER(slug) = LOWER(?)", strings.TrimSpace(idOrSlug)).Limit(1).Scan(&id)
	}
	if id <= 0 {
		return nil, fmt.Errorf("content not found")
	}
	out, err := r.GetAdminMovie(ctx, id, bunnyCDNHost)
	if err != nil {
		return nil, err
	}
	if status, _ := out["status"].(string); !strings.EqualFold(status, "PUBLISHED") {
		return nil, gorm.ErrRecordNotFound
	}
	if cj, ok := out["castJson"].(string); ok && strings.TrimSpace(cj) != "" {
		var castArr []interface{}
		if json.Unmarshal([]byte(cj), &castArr) == nil {
			out["cast"] = castArr
		}
	}
	if subJSON, ok := out["subtitlesJson"].(string); ok && strings.TrimSpace(subJSON) != "" {
		var subs []interface{}
		if json.Unmarshal([]byte(subJSON), &subs) == nil {
			out["subtitles"] = subs
		}
	}
	if strings.EqualFold(StrVal(out, "contentType"), "SERIES") || strings.EqualFold(StrVal(out, "type"), "SERIES") {
		seasons, err := r.ListSeasons(ctx, id)
		if err != nil {
			return nil, err
		}
		for si := range seasons {
			sid := ToInt64(seasons[si]["id"])
			if sid > 0 {
				eps, err := r.ListPublicEpisodes(ctx, sid)
				if err != nil {
					return nil, err
				}
				seasons[si]["episodes"] = eps
			}
		}
		out["seasons"] = seasons
		out["season"] = seasons
	}
	mode := StrVal(out, "monetization")
	if mode == "" {
		mode = StrVal(out, "accessType")
	}
	if strings.EqualFold(mode, "TVOD") {
		offer, err := configuredTVODOffer(r.db.WithContext(ctx), id)
		if err != nil {
			return nil, err
		}
		out["rentPrice"] = offer["price"]
		out["rent_price"] = offer["price"]
		setRentalDuration(out, ToInt64(offer["validityHours"]))
		out["currency"] = offer["currency"]
	}
	return publicContentRow(out), nil
}

func setRentalDuration(row map[string]interface{}, hours int64) {
	if hours <= 0 {
		return
	}
	row["validityHours"] = hours
	row["validity_hours"] = hours
	row["rentalDurationHours"] = hours
	// Older mobile versions read the day fields on title detail and otherwise
	// use their built-in two-day default.
	days := float64(hours) / 24
	row["rentDay"] = days
	row["rent_day"] = days
}

func (r *catalogAdminGormRepo) ListPublicCategoryContent(ctx context.Context, categoryIDOrSlug string) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	key := strings.TrimSpace(categoryIDOrSlug)
	if key == "" {
		return rows, nil
	}
	q := r.db.WithContext(ctx).Table("contents c").
		Select(seriesProjection("c")).
		Joins("JOIN content_categories cc ON cc.content_id = c.id").
		Joins("LEFT JOIN categories cat ON cat.id = cc.category_id").
		Where("UPPER(COALESCE(c.status,'PUBLISHED')) = 'PUBLISHED'")
	if numID, err := strconv.ParseInt(key, 10, 64); err == nil && numID > 0 {
		q = q.Where("cc.category_id = ?", numID)
	} else {
		q = q.Where("LOWER(COALESCE(cat.slug,'')) = LOWER(?) OR LOWER(COALESCE(cat.name,'')) = LOWER(?)", key, key)
	}
	if err := q.Order("c.created_at DESC, c.id DESC").Limit(100).Scan(&rows).Error; err != nil {
		return rows, err
	}
	for i := range rows {
		rows[i] = publicContentRow(rows[i])
	}
	return rows, nil
}

func (r *catalogAdminGormRepo) ListMovies(ctx context.Context, filter repositories.MovieListFilter, size, offset int, publishedOnly bool) ([]map[string]interface{}, int64, error) {
	q := r.db.WithContext(ctx).Table("contents")
	if publishedOnly || strings.EqualFold(filter.Status, "PUBLISHED") {
		q = q.Where("UPPER(status) = 'PUBLISHED'")
	}
	if filter.Type != "" && filter.Type != "ALL" {
		if IsSeriesType(filter.Type) {
			q = q.Where(seriesPredicate("contents"))
		} else {
			q = q.Where("(UPPER(COALESCE(content_type,'')) = ? OR UPPER(COALESCE(type,'')) = ?) AND NOT "+seriesPredicate("contents"), filter.Type, filter.Type)
		}
	}
	if filter.ContentType != "" && filter.ContentType != "ALL" {
		if IsSeriesType(filter.ContentType) {
			q = q.Where(seriesPredicate("contents"))
		} else {
			q = q.Where(`REGEXP_REPLACE(
				UPPER(COALESCE(NULLIF(TRIM(content_type), ''), NULLIF(TRIM(type), ''), 'MOVIE')),
				'[[:space:]-]+', '_', 'g'
			) = ? AND NOT `+seriesPredicate("contents"), filter.ContentType)
		}
	}
	if filter.Language != "" {
		where, args := LanguageWhere(filter.Language)
		q = q.Where(where, args...)
	}
	if filter.Title != "" {
		q = q.Where("STRPOS(LOWER(title), LOWER(?)) > 0", filter.Title)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []map[string]interface{}
	if err := q.Select(seriesProjection("contents")).Order("created_at DESC NULLS LAST, id DESC").Limit(size).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	if rows == nil {
		rows = make([]map[string]interface{}, 0)
	}
	for i, row := range rows {
		if publishedOnly {
			rows[i] = publicContentRow(row)
		} else {
			rows[i] = NormalizeRow(row)
		}
	}
	return rows, total, nil
}

func (r *catalogAdminGormRepo) GetAdminMovie(ctx context.Context, id int64, bunnyCDNHost string) (map[string]interface{}, error) {
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table("contents").Select(seriesProjection("contents")).Where("id = ?", id).Take(&row).Error; err != nil {
		return nil, err
	}
	out := NormalizeRow(row)
	var mvRow map[string]interface{}
	if err := r.db.WithContext(ctx).Table("movies").Where("content_id = ? OR (content_id IS NULL AND id = ?)", id, id).Take(&mvRow).Error; err == nil && mvRow != nil {
		mv := NormalizeRow(mvRow)
		pickStr := func(m map[string]interface{}, keys ...string) string {
			for _, k := range keys {
				if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
					return strings.TrimSpace(v)
				}
			}
			return ""
		}
		guid := pickStr(mv, "bunnyVideoGuid", "bunny_video_guid", "videoAssetId", "video_asset_id")
		if guid == "" {
			guid = pickStr(out, "bunnyVideoGuid", "bunny_video_guid", "videoAssetId", "video_asset_id")
		}
		hls := pickStr(mv, "hlsUrl", "hls_url", "streamUrl", "stream_url", "videoUrl", "video_url", "masterPlaylistUrl", "master_playlist_url")
		if hls == "" {
			hls = pickStr(out, "masterPlaylistUrl", "master_playlist_url", "hlsUrl", "hls_url", "streamUrl", "stream_url", "videoUrl", "video_url")
		}
		if hls == "" && guid != "" && bunnyCDNHost != "" {
			hls = fmt.Sprintf("https://%s/%s/playlist.m3u8", strings.TrimRight(bunnyCDNHost, "/"), guid)
		}
		if hls != "" {
			out["masterPlaylistUrl"] = hls
			out["hlsUrl"] = hls
			out["streamUrl"] = hls
			out["videoUrl"] = hls
		}
		if guid != "" {
			out["bunnyVideoGuid"] = guid
			out["videoAssetId"] = guid
		}
		if ph := pickStr(mv, "productionHouse", "production_house"); ph != "" {
			out["productionHouse"] = ph
			if out["producer"] == nil || out["producer"] == "" {
				out["producer"] = ph
			}
			if out["productionName"] == nil || out["productionName"] == "" {
				out["productionName"] = ph
			}
		}
		if out["durationSeconds"] == nil && mv["durationSeconds"] != nil {
			out["durationSeconds"] = mv["durationSeconds"]
		}
		if out["durationMinutes"] == nil && mv["durationMinutes"] != nil {
			out["durationMinutes"] = mv["durationMinutes"]
		}
	}
	for _, bk := range []string{"bannerImageUrl", "landscapeImageUrl", "backdropUrl", "bannerUrl"} {
		if v, ok := out[bk].(string); ok && strings.TrimSpace(v) != "" {
			out["bannerUrl"] = v
			out["bannerImageUrl"] = v
			out["landscapeUrl"] = v
			out["landscapeImageUrl"] = v
			out["backdropUrl"] = v
			break
		}
	}
	var catRows []map[string]interface{}
	r.db.WithContext(ctx).Table("content_categories cc").Select("COALESCE(c.name, cc.category_id::text) as name, cc.category_id as id").Joins("LEFT JOIN categories c ON c.id=cc.category_id").Where("cc.content_id = ?", id).Scan(&catRows)
	cats := make([]string, 0, len(catRows))
	for _, cr := range catRows {
		if n, ok := cr["name"].(string); ok && n != "" {
			cats = append(cats, n)
		}
	}
	out["categories"] = cats
	out["category"] = cats

	var genRows []map[string]interface{}
	r.db.WithContext(ctx).Table("content_genres cg").Select("COALESCE(g.name, cg.genre_id::text) as name, cg.genre_id as id").Joins("LEFT JOIN genres g ON g.id=cg.genre_id").Where("cg.content_id = ?", id).Scan(&genRows)
	gens := make([]string, 0, len(genRows))
	for _, gr := range genRows {
		if n, ok := gr["name"].(string); ok && n != "" {
			gens = append(gens, n)
		}
	}
	out["genres"] = gens

	if pid := ToInt64(out["producerId"]); pid > 0 {
		var pr map[string]interface{}
		if err := r.db.WithContext(ctx).Table("producer_profiles").Where("id=?", pid).Take(&pr).Error; err == nil {
			pn := NormalizeRow(pr)
			pname := fmt.Sprintf("%v", FirstNonNil(pn["companyName"], pn["productionName"], pn["contactPerson"], pn["name"]))
			if pname == "<nil>" {
				pname = ""
			}
			if pname != "" {
				out["producer"] = pname
				out["producerName"] = pname
				out["productionName"] = pname
				out["productionHouse"] = pname
			}
			if v, ok := pn["email"].(string); ok && v != "" {
				out["producerEmail"] = v
			}
			if v, ok := pn["phone"].(string); ok && v != "" {
				out["producerContactPhone"] = v
			}
		}
	}
	if p, _ := out["producer"].(string); strings.TrimSpace(p) == "" {
		for _, pk := range []string{"productionHouse", "productionName", "producerName"} {
			if v, ok := out[pk].(string); ok && strings.TrimSpace(v) != "" {
				out["producer"] = v
				out["producerName"] = v
				out["productionHouse"] = v
				out["productionName"] = v
				break
			}
		}
	}
	for _, jf := range []struct{ src, dst string }{
		{"cast_json", "cast"}, {"castJson", "cast"},
		{"audio_tracks_json", "audioTracks"}, {"audioTracksJson", "audioTracks"},
		{"subtitles_json", "subtitles"}, {"subtitlesJson", "subtitles"},
		{"content_warnings", "contentWarnings"}, {"contentWarnings", "contentWarnings"},
		{"quality_badges", "qualityBadges"}, {"qualityBadges", "qualityBadges"},
	} {
		if out[jf.dst] != nil {
			continue
		}
		if s, ok := out[jf.src].(string); ok && strings.TrimSpace(s) != "" {
			var parsed interface{}
			if json.Unmarshal([]byte(s), &parsed) == nil {
				out[jf.dst] = parsed
			}
		}
	}
	return out, nil
}

func (r *catalogAdminGormRepo) ensureSlug(ctx context.Context, body map[string]interface{}) {
	slug, _ := body["slug"].(string)
	slug = strings.TrimSpace(slug)
	if slug == "" {
		title, _ := body["title"].(string)
		slug = Slugify(title)
		if slug == "" {
			slug = fmt.Sprintf("content-%d", time.Now().Unix())
		}
	}
	var cnt int64
	r.db.WithContext(ctx).Table("contents").Where("slug = ?", slug).Count(&cnt)
	if cnt > 0 {
		slug = fmt.Sprintf("%s-%d", slug, time.Now().Unix()%100000)
	}
	body["slug"] = slug
}

func (r *catalogAdminGormRepo) syncTaxonomies(ctx context.Context, contentID int64, body map[string]interface{}) {
	rawCats, hasCats := body["categories"]
	if !hasCats || rawCats == nil {
		rawCats, hasCats = body["category"]
	}
	if hasCats {
		var catList []interface{}
		switch t := rawCats.(type) {
		case []interface{}:
			catList = t
		case []string:
			for _, s := range t {
				catList = append(catList, s)
			}
		case string:
			for _, s := range strings.Split(t, ",") {
				if st := strings.TrimSpace(s); st != "" {
					catList = append(catList, st)
				}
			}
		}
		if catList != nil {
			r.db.WithContext(ctx).Exec("DELETE FROM content_categories WHERE content_id=?", contentID)
			for _, it := range catList {
				var name string
				switch v := it.(type) {
				case string:
					name = v
				case map[string]interface{}:
					name = fmt.Sprintf("%v", FirstNonNil(v["name"], v["title"], v["slug"], v["id"]))
				default:
					name = fmt.Sprintf("%v", v)
				}
				name = strings.TrimSpace(name)
				if name == "" || name == "<nil>" {
					continue
				}
				var catID int64
				r.db.WithContext(ctx).Table("categories").Select("id").Where("LOWER(name)=LOWER(?) OR LOWER(COALESCE(slug,''))=LOWER(?)", name, name).Limit(1).Scan(&catID)
				if catID == 0 {
					r.db.WithContext(ctx).Table("categories").Select("id").Where("id::text=?", name).Limit(1).Scan(&catID)
				}
				if catID > 0 {
					r.db.WithContext(ctx).Exec("INSERT INTO content_categories(content_id,category_id) VALUES (?,?) ON CONFLICT DO NOTHING", contentID, catID)
				}
			}
		}
	}

	rawGens, hasGens := body["genres"]
	if !hasGens || rawGens == nil {
		rawGens, hasGens = body["genre"]
	}
	if hasGens {
		var genList []interface{}
		switch t := rawGens.(type) {
		case []interface{}:
			genList = t
		case []string:
			for _, s := range t {
				genList = append(genList, s)
			}
		case string:
			for _, s := range strings.Split(t, ",") {
				if st := strings.TrimSpace(s); st != "" {
					genList = append(genList, st)
				}
			}
		}
		if genList != nil {
			r.db.WithContext(ctx).Exec("DELETE FROM content_genres WHERE content_id=?", contentID)
			for _, it := range genList {
				var name string
				switch v := it.(type) {
				case string:
					name = v
				case map[string]interface{}:
					name = fmt.Sprintf("%v", FirstNonNil(v["name"], v["title"], v["slug"], v["id"]))
				default:
					name = fmt.Sprintf("%v", v)
				}
				name = strings.TrimSpace(name)
				if name == "" || name == "<nil>" {
					continue
				}
				var genID int64
				r.db.WithContext(ctx).Table("genres").Select("id").Where("LOWER(name)=LOWER(?) OR LOWER(COALESCE(slug,''))=LOWER(?)", name, name).Limit(1).Scan(&genID)
				if genID == 0 {
					r.db.WithContext(ctx).Table("genres").Select("id").Where("id::text=?", name).Limit(1).Scan(&genID)
				}
				if genID > 0 {
					r.db.WithContext(ctx).Exec("INSERT INTO content_genres(content_id,genre_id) VALUES (?,?) ON CONFLICT DO NOTHING", contentID, genID)
				}
			}
		}
	}
}

func (r *catalogAdminGormRepo) syncMoviesRow(ctx context.Context, contentID int64, raw map[string]interface{}) {
	pickStr := func(keys ...string) string {
		for _, k := range keys {
			switch v := raw[k].(type) {
			case string:
				if strings.TrimSpace(v) != "" {
					return strings.TrimSpace(v)
				}
			case []interface{}:
				if len(v) > 0 {
					s := strings.TrimSpace(fmt.Sprintf("%v", v[0]))
					if s != "" && s != "<nil>" {
						return s
					}
				}
			case []string:
				if len(v) > 0 && strings.TrimSpace(v[0]) != "" {
					return strings.TrimSpace(v[0])
				}
			}
		}
		return ""
	}
	hls := pickStr("masterPlaylistUrl", "master_playlist_url", "hlsUrl", "hls_url", "streamUrl", "stream_url", "videoUrl", "video_url")
	guid := pickStr("bunnyVideoGuid", "bunny_video_guid", "videoAssetId", "video_asset_id", "bunnyVideoId")
	prod := pickStr("producer", "productionHouse", "production_house", "productionName", "production_name")
	if hls == "" && guid == "" && prod == "" {
		return
	}
	upd := map[string]interface{}{}
	if hls != "" {
		upd["hls_url"] = hls
		upd["stream_url"] = hls
		upd["video_url"] = hls
	}
	if guid != "" {
		upd["bunny_video_guid"] = guid
		upd["video_asset_id"] = guid
	}
	if prod != "" {
		upd["production_house"] = prod
	}
	var count int64
	r.db.WithContext(ctx).Table("movies").Where("id = ? OR content_id = ?", contentID, contentID).Count(&count)
	if count > 0 {
		upd = r.schema.FilterColumns("movies", upd)
		if len(upd) > 0 {
			_ = r.db.WithContext(ctx).Table("movies").Where("id = ? OR content_id = ?", contentID, contentID).Updates(upd).Error
		}
	} else {
		upd["id"] = contentID
		upd["content_id"] = contentID
		upd = r.schema.FilterColumns("movies", upd)
		if len(upd) > 0 {
			_ = r.db.WithContext(ctx).Table("movies").Create(upd).Error
		}
	}
}

func (r *catalogAdminGormRepo) alignSeriesTaxonomy(ctx context.Context, body map[string]interface{}) {
	if !IsSeriesType(body["content_type"]) && !IsSeriesType(body["type"]) {
		return
	}
	body["content_type"], body["type"] = "SERIES", "SERIES"
	if !r.schema.TableColumns("contents")["content_type_id"] {
		return
	}
	var types []map[string]interface{}
	if r.db.WithContext(ctx).Table("content_types").Order("id").Find(&types).Error != nil {
		return
	}
	for _, typ := range types {
		if IsSeriesType(typ["slug"]) || IsSeriesType(typ["name"]) || IsSeriesType(typ["title"]) {
			body["content_type_id"] = typ["id"]
			return
		}
	}
	// Remove a stale movie taxonomy reference when no registered series taxon exists.
	body["content_type_id"] = nil
}

func (r *catalogAdminGormRepo) CreateAdminMovie(ctx context.Context, normalizedBody, rawBody map[string]interface{}) (map[string]interface{}, int64, error) {
	r.alignSeriesTaxonomy(ctx, normalizedBody)
	r.ensureSlug(ctx, normalizedBody)
	if _, ok := normalizedBody["created_at"]; !ok {
		normalizedBody["created_at"] = time.Now().UTC()
	}
	normalizedBody["updated_at"] = time.Now().UTC()
	clean := r.schema.FilterColumns("contents", normalizedBody)
	if err := r.db.WithContext(ctx).Table("contents").Create(&clean).Error; err != nil {
		return nil, 0, err
	}
	var newID int64
	if v, ok := clean["id"]; ok {
		newID = ToInt64(v)
	}
	if newID == 0 {
		r.db.WithContext(ctx).Table("contents").Select("id").Where("title=? AND created_at=?", clean["title"], clean["created_at"]).Order("id DESC").Limit(1).Scan(&newID)
	}
	if newID > 0 {
		r.syncTaxonomies(ctx, newID, rawBody)
		if !IsSeriesType(normalizedBody["content_type"]) {
			r.syncMoviesRow(ctx, newID, rawBody)
		}
	}
	return clean, newID, nil
}

func (r *catalogAdminGormRepo) UpdateAdminMovie(ctx context.Context, id int64, normalizedBody, rawBody map[string]interface{}) error {
	r.alignSeriesTaxonomy(ctx, normalizedBody)
	if s, ok := normalizedBody["slug"].(string); !ok || strings.TrimSpace(s) == "" {
		delete(normalizedBody, "slug")
	}
	normalizedBody["updated_at"] = time.Now().UTC()
	clean := r.schema.FilterColumns("contents", normalizedBody)
	if len(clean) > 0 {
		if err := r.db.WithContext(ctx).Table("contents").Where("id = ?", id).Updates(clean).Error; err != nil {
			return err
		}
	}
	r.syncTaxonomies(ctx, id, rawBody)
	if !IsSeriesType(normalizedBody["content_type"]) {
		r.syncMoviesRow(ctx, id, rawBody)
	}
	return nil
}

func (r *catalogAdminGormRepo) DeleteContent(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("contents").Where("id = ?", id).Delete(nil).Error
}

func (r *catalogAdminGormRepo) ResolveProducerIDByName(ctx context.Context, name string) int64 {
	var p struct{ ID int64 }
	r.db.WithContext(ctx).Table("producer_profiles").Select("id").
		Where("LOWER(COALESCE(company_name,'')) = LOWER(?) OR LOWER(COALESCE(contact_person,'')) = LOWER(?) OR LOWER(COALESCE(email,'')) = LOWER(?)", name, name, name).
		Limit(1).Scan(&p)
	return p.ID
}

func (r *catalogAdminGormRepo) GetPublishedContentNotificationTarget(ctx context.Context, contentID int64) (string, int64, string) {
	var info struct {
		Title      string
		ProducerID int64
	}
	r.db.WithContext(ctx).Table("contents").Select("title, producer_id").Where("id = ?", contentID).Scan(&info)
	var pEmail string
	if info.ProducerID > 0 {
		r.db.WithContext(ctx).Table("producer_profiles").Select("email").Where("id = ?", info.ProducerID).Scan(&pEmail)
	}
	return info.Title, info.ProducerID, pEmail
}

func (r *catalogAdminGormRepo) RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string) {
	recordNotificationHistoryRow(ctx, r.db, channel, target, title, body, status, response)
}

func (r *catalogAdminGormRepo) ListSeries(ctx context.Context) ([]map[string]interface{}, error) {
	var rows []map[string]interface{}
	q := r.db.WithContext(ctx).Table("contents c").Select(`c.*, TRUE AS catalog_is_series,
		(SELECT COUNT(*) FROM seasons s WHERE s.series_id = COALESCE(sr.id, CASE WHEN NOT EXISTS (SELECT 1 FROM series sx WHERE sx.id=c.id) THEN c.id END)) AS season_count,
		(SELECT COUNT(*) FROM episodes e JOIN seasons s ON s.id = e.season_id WHERE s.series_id = COALESCE(sr.id, CASE WHEN NOT EXISTS (SELECT 1 FROM series sx WHERE sx.id=c.id) THEN c.id END)) AS episode_count`).
		Joins(`LEFT JOIN LATERAL (SELECT id FROM series WHERE content_id = c.id OR (id = c.id AND content_id IS NULL)
			ORDER BY CASE WHEN content_id IS NOT NULL THEN 0 ELSE 1 END, id LIMIT 1) sr ON true`).
		Where(seriesPredicate("c"))
	if err := q.Order("c.created_at DESC NULLS LAST, c.id DESC").Limit(200).Find(&rows).Error; err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

// resolveSeriesStorageID translates the public content ID used by Admin into
// the legacy series primary key referenced by seasons.series_id. On writes the
// content row is locked so concurrent first-season requests cannot race.
func (r *catalogAdminGormRepo) resolveSeriesStorageID(ctx context.Context, db *gorm.DB, contentID int64, create bool) (int64, error) {
	var parent struct{ ID int64 }
	q := db.WithContext(ctx).Table("contents").Select("id").Where("id = ? AND "+seriesPredicate("contents"), contentID)
	if create {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Take(&parent).Error; err != nil {
		return 0, err
	}
	var series struct{ ID int64 }
	err := db.WithContext(ctx).Table("series").Select("id").
		Where("content_id = ? OR (id = ? AND content_id IS NULL)", contentID, contentID).
		Order("CASE WHEN content_id IS NOT NULL THEN 0 ELSE 1 END, id").Take(&series).Error
	if err == nil {
		return series.ID, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}
	// Never treat another title's series primary key as this content's parent.
	var occupied int64
	if err := db.WithContext(ctx).Table("series").Where("id = ?", contentID).Count(&occupied).Error; err != nil {
		return 0, err
	}
	if occupied != 0 {
		return 0, ErrSeriesMappingConflict
	}
	if !create {
		// Legacy installations without a foreign key may already have seasons
		// keyed directly by content ID. Reads must not create records.
		return contentID, nil
	}
	row := r.schema.FilterColumns("series", map[string]interface{}{
		"id": contentID, "content_id": contentID, "total_seasons": 0,
		"total_episodes": 0, "is_ongoing": true,
	})
	if row["id"] == nil || row["content_id"] == nil {
		return 0, fmt.Errorf("series schema missing required identity columns")
	}
	if err := db.WithContext(ctx).Table("series").Create(&row).Error; err != nil {
		return 0, err
	}
	return contentID, nil
}

var ErrSeriesMappingConflict = errors.New("series content mapping conflicts with an existing title")
var ErrSeasonNumberConflict = errors.New("season number already exists")

// ErrSeriesMetadataInvalid is returned instead of silently dropping unknown links.
var ErrSeriesMetadataInvalid = errors.New("invalid series category, genre or producer selection")

func seriesTaxonomyValues(raw interface{}) ([]string, error) {
	var values []interface{}
	switch v := raw.(type) {
	case []interface{}:
		values = v
	case []string:
		for _, value := range v {
			values = append(values, value)
		}
	case string:
		for _, value := range strings.Split(v, ",") {
			values = append(values, value)
		}
	default:
		return nil, ErrSeriesMetadataInvalid
	}
	names := make([]string, 0, len(values))
	for _, val := range values {
		if obj, ok := val.(map[string]interface{}); ok {
			val = FirstNonNil(obj["id"], obj["name"], obj["title"], obj["slug"])
		}
		name := strings.TrimSpace(fmt.Sprint(val))
		if name == "" || name == "<nil>" {
			return nil, ErrSeriesMetadataInvalid
		}
		names = append(names, name)
	}
	return names, nil
}

func deleteSeriesLinkFields(body map[string]interface{}) {
	for _, key := range []string{"categories", "category", "genres", "genre", "producer"} {
		delete(body, key)
	}
}

func syncSeriesTaxonomy(tx *gorm.DB, id int64, body map[string]interface{}) error {
	for _, spec := range []struct{ plural, singular, join, fk string }{
		{"categories", "category", "content_categories", "category_id"},
		{"genres", "genre", "content_genres", "genre_id"},
	} {
		raw, ok := body[spec.plural]
		if !ok {
			raw, ok = body[spec.singular]
		}
		if !ok || raw == nil {
			continue
		}
		names, err := seriesTaxonomyValues(raw)
		if err != nil {
			return err
		}
		ids := make(map[int64]bool)
		// Resolve every selection before changing any links; transaction rollback also
		// protects existing links if a later insert or another field fails.
		for _, name := range names {
			var found []int64
			if err := tx.Table(spec.plural).Where("id::text = ? OR LOWER(name) = LOWER(?) OR LOWER(COALESCE(to_jsonb("+spec.plural+")->>'slug','')) = LOWER(?)", name, name, name).Limit(2).Pluck("id", &found).Error; err != nil {
				return err
			}
			if len(found) != 1 {
				return ErrSeriesMetadataInvalid
			}
			ids[found[0]] = true
		}
		selected := make([]int64, 0, len(ids))
		for selection := range ids {
			selected = append(selected, selection)
		}
		remove := tx.Table(spec.join).Where("content_id = ?", id)
		if len(selected) > 0 {
			remove = remove.Where(spec.fk+" NOT IN ?", selected)
		}
		if err := remove.Delete(nil).Error; err != nil {
			return err
		}
		for selection := range ids {
			if err := tx.Exec("INSERT INTO "+spec.join+" (content_id, "+spec.fk+") VALUES (?, ?) ON CONFLICT DO NOTHING", id, selection).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// Resolve a producer name to a profile without inventing a profile for legacy
// producer-only user accounts. A production name is retained even if no profile exists.
func resolveSeriesProducer(tx *gorm.DB, body map[string]interface{}) error {
	name := ""
	provided := false
	for _, k := range []string{"producer", "productionHouse", "producerName", "production_name"} {
		if v, ok := body[k]; ok && v != nil {
			provided = true
			name = strings.TrimSpace(fmt.Sprint(v))
			if name != "" {
				break
			}
		}
	}
	if !provided {
		return nil
	}
	if name == "" || name == "<nil>" {
		return ErrSeriesMetadataInvalid
	}
	body["production_name"] = name
	if ToInt64(body["producer_id"]) > 0 {
		return nil
	}
	var ids []int64
	if err := tx.Table("producer_profiles p").Where(`LOWER(COALESCE(to_jsonb(p)->>'studio_name','')) = LOWER(?) OR LOWER(COALESCE(to_jsonb(p)->>'company_name','')) = LOWER(?) OR LOWER(COALESCE(to_jsonb(p)->>'contact_person','')) = LOWER(?) OR LOWER(COALESCE(to_jsonb(p)->>'name','')) = LOWER(?)`, name, name, name, name).Limit(2).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 1 {
		body["producer_id"] = ids[0]
	} else if len(ids) > 1 {
		return ErrSeriesMetadataInvalid
	} else {
		body["producer_id"] = nil
	}
	return nil
}

func readSeriesMetadata(db *gorm.DB, id int64, row map[string]interface{}) (map[string]interface{}, error) {
	out := NormalizeRow(row)
	for _, spec := range []struct{ plural, join, fk string }{
		{"categories", "content_categories", "category_id"}, {"genres", "content_genres", "genre_id"},
	} {
		names := make([]string, 0)
		if err := db.Table(spec.join+" link").Joins("LEFT JOIN "+spec.plural+" t ON t.id=link."+spec.fk).Where("link.content_id = ?", id).Order("link."+spec.fk).Pluck("COALESCE(NULLIF(t.name,''), link."+spec.fk+"::text)", &names).Error; err != nil {
			return nil, err
		}
		out[spec.plural] = names
	}
	out["category"] = out["categories"]
	name := StrVal(out, "production_name")
	if pid := ToInt64(out["producer_id"]); pid > 0 {
		var profile map[string]interface{}
		err := db.Table("producer_profiles").Where("id = ?", pid).Take(&profile).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if err == nil {
			name = FirstNonEmpty(StrVal(profile, "studio_name"), StrVal(profile, "company_name"), StrVal(profile, "contact_person"), StrVal(profile, "name"), name)
		}
	}
	if name != "" {
		out["producer"], out["producerName"], out["productionHouse"], out["productionName"] = name, name, name, name
	}
	return out, nil
}

func (r *catalogAdminGormRepo) CreateSeries(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	r.ensureSlug(ctx, body)
	body["content_type"] = "SERIES"
	body["type"] = "SERIES"
	r.alignSeriesTaxonomy(ctx, body)
	if _, ok := body["status"]; !ok {
		body["status"] = "PUBLISHED"
	}
	now := time.Now().UTC()
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = now
	}
	body["updated_at"] = now
	var clean map[string]interface{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := resolveSeriesProducer(tx, body); err != nil {
			return err
		}
		clean = r.schema.FilterColumns("contents", body)
		deleteSeriesLinkFields(clean)
		delete(clean, "id")
		if err := tx.Table("contents").Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).Create(&clean).Error; err != nil {
			return err
		}
		createdID := ToInt64(clean["id"])
		if createdID <= 0 {
			return fmt.Errorf("series creation did not return a content ID")
		}
		if _, err := r.resolveSeriesStorageID(ctx, tx, createdID, true); err != nil {
			return err
		}
		return syncSeriesTaxonomy(tx, createdID, body)
	})
	if err != nil {
		return nil, err
	}
	return NormalizeRow(clean), nil
}

func (r *catalogAdminGormRepo) GetSeries(ctx context.Context, id int64) (map[string]interface{}, error) {
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table("contents").Select(seriesProjection("contents")).Where("id = ? AND "+seriesPredicate("contents"), id).Take(&row).Error; err != nil {
		return nil, err
	}
	return readSeriesMetadata(r.db.WithContext(ctx), id, row)
}

func (r *catalogAdminGormRepo) UpdateSeries(ctx context.Context, id int64, body map[string]interface{}) error {
	body["content_type"], body["type"] = "SERIES", "SERIES"
	r.alignSeriesTaxonomy(ctx, body)
	body["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := resolveSeriesProducer(tx, body); err != nil {
			return err
		}
		clean := r.schema.FilterColumns("contents", body)
		deleteSeriesLinkFields(clean)
		res := tx.Table("contents").Where("id = ? AND "+seriesPredicate("contents"), id).Updates(clean)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return syncSeriesTaxonomy(tx, id, body)
	})
}

func (r *catalogAdminGormRepo) DeleteSeriesCascade(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		storageID, err := r.resolveSeriesStorageID(ctx, tx, id, false)
		if err != nil {
			return err
		}
		if err := tx.Table("episodes").Where("season_id IN (?)", tx.Table("seasons").Select("id").Where("series_id = ?", storageID)).Delete(nil).Error; err != nil {
			return err
		}
		if err := tx.Table("seasons").Where("series_id = ?", storageID).Delete(nil).Error; err != nil {
			return err
		}
		if err := tx.Table("series").Where("id = ? AND (content_id = ? OR (id = ? AND content_id IS NULL))", storageID, id, id).Delete(nil).Error; err != nil {
			return err
		}
		return tx.Table("contents").Where("id = ?", id).Delete(nil).Error
	})
}

func (r *catalogAdminGormRepo) ListSeasons(ctx context.Context, seriesID int64) ([]map[string]interface{}, error) {
	storageID, err := r.resolveSeriesStorageID(ctx, r.db, seriesID, false)
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("seasons").Where("series_id = ?", storageID).Order("season_number ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

func (r *catalogAdminGormRepo) CreateSeason(ctx context.Context, seriesID int64, body map[string]interface{}) (map[string]interface{}, error) {
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = time.Now().UTC()
	}
	body["updated_at"] = time.Now().UTC()
	if s, ok := body["release_date"].(string); ok && strings.TrimSpace(s) == "" {
		body["release_date"] = nil
	}
	// Resolve/create the parent and insert the season atomically. This repairs
	// existing contents-only web series without a schema change.
	var clean map[string]interface{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		storageID, err := r.resolveSeriesStorageID(ctx, tx, seriesID, true)
		if err != nil {
			return err
		}
		body["series_id"] = storageID
		var duplicate int64
		if err := tx.Table("seasons").Where("series_id = ? AND season_number = ?", storageID, body["season_number"]).Count(&duplicate).Error; err != nil {
			return err
		}
		if duplicate > 0 {
			return ErrSeasonNumberConflict
		}
		clean = r.schema.FilterColumns("seasons", body)
		delete(clean, "id")
		if err := tx.Table("seasons").Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).Create(&clean).Error; err != nil {
			return err
		}
		if ToInt64(clean["id"]) <= 0 {
			return fmt.Errorf("season creation did not return an ID")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return NormalizeRow(clean), nil
}

func (r *catalogAdminGormRepo) UpdateSeason(ctx context.Context, seriesID, seasonID int64, body map[string]interface{}) error {
	storageID, err := r.resolveSeriesStorageID(ctx, r.db, seriesID, false)
	if err != nil {
		return err
	}
	delete(body, "series_id")
	body["updated_at"] = time.Now().UTC()
	if s, ok := body["release_date"].(string); ok && strings.TrimSpace(s) == "" {
		body["release_date"] = nil
	}
	clean := r.schema.FilterColumns("seasons", body)
	result := r.db.WithContext(ctx).Table("seasons").Where("id = ? AND series_id = ?", seasonID, storageID).Updates(clean)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *catalogAdminGormRepo) DeleteSeasonCascade(ctx context.Context, seriesID, seasonID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		storageID, err := r.resolveSeriesStorageID(ctx, tx, seriesID, false)
		if err != nil {
			return err
		}
		var season struct{ ID int64 }
		if err := tx.Table("seasons").Select("id").Where("id = ? AND series_id = ?", seasonID, storageID).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&season).Error; err != nil {
			return err
		}
		if err := tx.Table("episodes").Where("season_id = ?", seasonID).Delete(nil).Error; err != nil {
			return err
		}
		return tx.Table("seasons").Where("id = ? AND series_id = ?", seasonID, storageID).Delete(nil).Error
	})
}

func (r *catalogAdminGormRepo) ListPublicEpisodes(ctx context.Context, seasonID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("episodes e").Select("e.*").
		Joins("JOIN seasons s ON s.id = e.season_id").
		Joins("LEFT JOIN series sr ON sr.id = s.series_id").
		Joins("JOIN contents c ON c.id = COALESCE(sr.content_id, s.series_id)").
		Where("e.season_id = ? AND UPPER(c.status) = 'PUBLISHED'", seasonID).
		Where("UPPER(COALESCE(NULLIF(to_jsonb(e)->>'status', ''), 'PUBLISHED')) = 'PUBLISHED'").
		Order("e.episode_number, e.id").Find(&rows).Error
	for i, row := range rows {
		rows[i] = publicContentRow(row)
	}
	return rows, err
}

func (r *catalogAdminGormRepo) ListEpisodes(ctx context.Context, seasonID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("episodes").Where("season_id = ?", seasonID).Order("episode_number ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, nil
}

// ErrEpisodeRentalSchemaNotReady prevents advertising paid episode rentals before
// both pricing and episode-scoped payment/entitlement storage are installed.
var ErrEpisodeRentalSchemaNotReady = errors.New("episode rental schema is not ready (Goose migration 0016 required)")

func (r *catalogAdminGormRepo) checkEpisodeRentalSchema(body map[string]interface{}) error {
	if ToFloat64Any(body["rent_price"]) <= 0 {
		return nil
	}
	for table, required := range map[string][]string{
		"episodes":          {"rent_price", "validity_hours"},
		"payment_orders":    {"episode_id"},
		"content_purchases": {"episode_id"},
	} {
		cols := r.schema.TableColumns(table)
		for _, col := range required {
			if !cols[col] {
				// A migration may have been applied since startup.
				r.schema.InvalidateTable(table)
				cols = r.schema.TableColumns(table)
				break
			}
		}
		for _, col := range required {
			if !cols[col] {
				return ErrEpisodeRentalSchemaNotReady
			}
		}
	}
	return nil
}

func (r *catalogAdminGormRepo) CreateEpisode(ctx context.Context, seasonID int64, body map[string]interface{}) (map[string]interface{}, error) {
	body["season_id"] = seasonID
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = time.Now().UTC()
	}
	body["updated_at"] = time.Now().UTC()
	if date, ok := body["release_date"].(string); ok && strings.TrimSpace(date) == "" {
		body["release_date"] = nil
	}
	if err := r.checkEpisodeRentalSchema(body); err != nil {
		return nil, err
	}
	clean := r.schema.FilterColumns("episodes", body)
	delete(clean, "id")
	if err := r.db.WithContext(ctx).Table("episodes").Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).Create(&clean).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(clean), nil
}

func (r *catalogAdminGormRepo) UpdateEpisode(ctx context.Context, seasonID, episodeID int64, body map[string]interface{}) error {
	body["updated_at"] = time.Now().UTC()
	delete(body, "season_id")
	if date, ok := body["release_date"].(string); ok && strings.TrimSpace(date) == "" {
		body["release_date"] = nil
	}
	if err := r.checkEpisodeRentalSchema(body); err != nil {
		return err
	}
	clean := r.schema.FilterColumns("episodes", body)
	res := r.db.WithContext(ctx).Table("episodes").Where("id = ? AND season_id = ?", episodeID, seasonID).Updates(clean)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *catalogAdminGormRepo) DeleteEpisode(ctx context.Context, seasonID, episodeID int64) error {
	return r.db.WithContext(ctx).Table("episodes").Where("id = ? AND season_id = ?", episodeID, seasonID).Delete(nil).Error
}

func (r *catalogAdminGormRepo) normalizeTaxonomyBody(table string, body map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(body))
	for k, v := range body {
		out[CamelToSnake(k)] = v
	}
	if table == "languages" {
		if v, ok := out["code"].(string); ok {
			out["code"] = strings.ToLower(strings.TrimSpace(v))
		}
		if _, hasCode := out["code"]; !hasCode {
			if v, ok := out["id"].(string); ok && strings.TrimSpace(v) != "" {
				out["code"] = strings.ToLower(strings.TrimSpace(v))
			}
		}
	}
	return r.schema.FilterColumns(table, out)
}

func (r *catalogAdminGormRepo) resolveTaxonomyWhere(table, idField, idStr string) (string, interface{}, bool) {
	cols := r.schema.TableColumns(table)
	useCode := table == "languages" && !cols["id"] && cols["code"]
	if !useCode && cols[idField] {
		if numID, err := strconv.ParseInt(idStr, 10, 64); err == nil {
			return idField + " = ?", numID, true
		}
		if cols["code"] {
			return "LOWER(code) = LOWER(?)", idStr, true
		}
		return "", nil, false
	}
	if cols["code"] {
		return "LOWER(code) = LOWER(?)", idStr, true
	}
	return "", nil, false
}

func (r *catalogAdminGormRepo) ListTaxonomy(ctx context.Context, table string) ([]map[string]interface{}, error) {
	return r.ListPublicTaxonomies(ctx, table, false)
}

func (r *catalogAdminGormRepo) GetTaxonomyItem(ctx context.Context, table, idField, idStr string) (map[string]interface{}, error) {
	wc, wa, ok := r.resolveTaxonomyWhere(table, idField, idStr)
	if !ok {
		return nil, fmt.Errorf("invalid id")
	}
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table(table).Where(wc, wa).First(&row).Error; err != nil {
		return nil, err
	}
	row = NormalizeRow(row)
	if row["id"] == nil && row["code"] != nil {
		row["id"] = row["code"]
	}
	return row, nil
}

func (r *catalogAdminGormRepo) CreateTaxonomy(ctx context.Context, table string, body map[string]interface{}) (map[string]interface{}, error) {
	cols := r.schema.TableColumns(table)
	if cols["id"] {
		delete(body, "id")
	}
	now := time.Now().UTC()
	body["created_at"] = now
	body["updated_at"] = now
	clean := r.normalizeTaxonomyBody(table, body)
	if len(clean) == 0 {
		return nil, fmt.Errorf("empty payload")
	}
	if err := r.db.WithContext(ctx).Table(table).Create(&clean).Error; err != nil {
		return nil, err
	}
	resp := NormalizeRow(clean)
	if resp["id"] == nil && resp["code"] != nil {
		resp["id"] = resp["code"]
	}
	return resp, nil
}

func (r *catalogAdminGormRepo) UpdateTaxonomy(ctx context.Context, table, idField, idStr string, body map[string]interface{}) (interface{}, error) {
	wc, wa, ok := r.resolveTaxonomyWhere(table, idField, idStr)
	if !ok {
		return nil, fmt.Errorf("invalid id")
	}
	delete(body, "id")
	body["updated_at"] = time.Now().UTC()
	clean := r.normalizeTaxonomyBody(table, body)
	if len(clean) > 0 {
		if err := r.db.WithContext(ctx).Table(table).Where(wc, wa).Updates(clean).Error; err != nil {
			return nil, err
		}
	}
	return wa, nil
}

func (r *catalogAdminGormRepo) DeleteTaxonomy(ctx context.Context, table, idField, idStr string) (interface{}, error) {
	wc, wa, ok := r.resolveTaxonomyWhere(table, idField, idStr)
	if !ok {
		return nil, fmt.Errorf("invalid id")
	}
	if err := r.db.WithContext(ctx).Table(table).Where(wc, wa).Delete(nil).Error; err != nil {
		return nil, err
	}
	return wa, nil
}

func (r *catalogAdminGormRepo) ListCastMembers(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("cast_members").Order("id DESC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *catalogAdminGormRepo) CreateCastMember(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	now := time.Now().UTC()
	body["created_at"] = now
	body["updated_at"] = now
	clean := r.schema.FilterColumns("cast_members", body)
	err := r.db.WithContext(ctx).Table("cast_members").Create(clean).Error
	return NormalizeRow(clean), err
}

func (r *catalogAdminGormRepo) UpdateCastMember(ctx context.Context, id int64, body map[string]interface{}) error {
	body["updated_at"] = time.Now().UTC()
	clean := r.schema.FilterColumns("cast_members", body)
	return r.db.WithContext(ctx).Table("cast_members").Where("id = ?", id).Updates(clean).Error
}

func (r *catalogAdminGormRepo) DeleteCastMember(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("cast_members").Where("id = ?", id).Delete(nil).Error
}

func (r *catalogAdminGormRepo) ListTableRows(ctx context.Context, table, orderBy string) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table(table)
	if orderBy != "" {
		q = q.Order(orderBy)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		if table == "sections" {
			rows[i] = normalizeSectionRow(rows[i])
			sid := ToInt64(rows[i]["id"])
			if sid > 0 {
				var cnt int64
				r.db.WithContext(ctx).Table("section_items").Where("section_id = ?", sid).Count(&cnt)
				rows[i]["itemCount"] = cnt
			}
			if v, ok := rows[i]["isActive"]; ok && rows[i]["active"] == nil {
				rows[i]["active"] = v
			}
		} else {
			rows[i] = NormalizeRow(rows[i])
		}
	}
	return rows, nil
}

func (r *catalogAdminGormRepo) CreateTableRow(ctx context.Context, table string, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	now := time.Now().UTC()
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = now
	}
	body["updated_at"] = now
	clean := r.schema.FilterColumns(table, body)
	if table == "sections" && r.schema.TableColumns(table)["page_id"] && ToInt64(clean["page_id"]) <= 0 {
		var pageID int64
		if err := r.db.WithContext(ctx).Table("pages").Select("id").
			Order("CASE WHEN LOWER(slug) = 'home' THEN 0 ELSE 1 END, id ASC").
			Limit(1).Scan(&pageID).Error; err != nil {
			return nil, fmt.Errorf("resolve home page for section: %w", err)
		}
		if pageID > 0 {
			clean["page_id"] = pageID
		} else {
			// Fresh schemas with a page_id default can still create their first section.
			delete(clean, "page_id")
		}
	}
	if err := r.db.WithContext(ctx).Table(table).Create(clean).Error; err != nil {
		return nil, err
	}
	if table == "sections" {
		return normalizeSectionRow(clean), nil
	}
	return NormalizeRow(clean), nil
}

func normalizeSectionRow(row map[string]interface{}) map[string]interface{} {
	normalized := NormalizeRow(row)
	slug, _ := normalized["slug"].(string)
	normalized["portalScope"] = SectionPortal(slug)
	normalized["portal_scope"] = normalized["portalScope"]
	if value, _ := normalized["sectionType"].(string); strings.TrimSpace(value) == "" {
		if legacyType, _ := normalized["type"].(string); strings.TrimSpace(legacyType) != "" {
			normalized["sectionType"] = legacyType
			normalized["section_type"] = legacyType
		}
	}
	if active, ok := normalized["is_active"].(bool); ok {
		normalized["active"] = active
		normalized["isActive"] = active
	}
	return normalized
}

func (r *catalogAdminGormRepo) UpdateTableRow(ctx context.Context, table string, id int64, body map[string]interface{}) error {
	delete(body, "id")
	body["updated_at"] = time.Now().UTC()
	clean := r.schema.FilterColumns(table, body)
	if table == "sections" {
		if _, requested := body["is_active"]; requested {
			if _, writable := clean["is_active"]; !writable {
				return errors.New("sections.is_active is not available in the database schema")
			}
		}
	}
	// Serialize portal changes with title attachments to avoid a cross-portal
	// title being inserted between validation and the scope update.
	if table == "sections" {
		if slug, ok := clean["slug"].(string); ok {
			return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				var section map[string]interface{}
				if err := tx.Table("sections").Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&section).Error; err != nil {
					return err
				}
				scope := SectionPortal(slug)
				if scope != PortalShared {
					var incompatible int64
					q := tx.Table("section_items si").Joins("JOIN contents c ON c.id = si.content_id").Where("si.section_id = ?", id)
					const code = "LOWER(TRIM(COALESCE(c.original_language_code,'')))"
					if scope == PortalKannada {
						q = q.Where(code+" NOT IN ?", []string{"kn", "kan", "kannada"})
					} else {
						q = q.Where(code+" IN ?", []string{"", "kn", "kan", "kannada"})
					}
					if err := q.Count(&incompatible).Error; err != nil {
						return err
					}
					if incompatible > 0 {
						return ErrSectionLanguage
					}
				}
				return tx.Table("sections").Where("id = ?", id).Updates(clean).Error
			})
		}
	}
	if len(clean) == 0 {
		return nil
	}
	result := r.db.WithContext(ctx).Table(table).Where("id = ?", id).Updates(clean)
	if table == "sections" && result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *catalogAdminGormRepo) ReorderSections(ctx context.Context, ids []int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []map[string]interface{}
		if err := tx.Table("sections").Select("id, slug").Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN ?", ids).Order("id ASC").Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) != len(ids) {
			return gorm.ErrRecordNotFound
		}
		scope := ""
		for _, row := range rows {
			slug, _ := row["slug"].(string)
			current := SectionPortal(slug)
			if scope != "" && scope != current {
				return ErrSectionLanguage
			}
			scope = current
		}
		for i, id := range ids {
			if err := tx.Table("sections").Where("id = ?", id).Update("display_order", i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *catalogAdminGormRepo) DeleteTableRow(ctx context.Context, table string, id int64) error {
	if table == "sections" {
		// Remove only CMS associations, never the underlying content. A failed
		// parent delete rolls back the link deletion as well.
		return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("DELETE FROM section_items WHERE section_id = ?", id).Error; err != nil {
				return err
			}
			result := tx.Exec("DELETE FROM sections WHERE id = ?", id)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
			return nil
		})
	}
	return r.db.WithContext(ctx).Table(table).Where("id = ?", id).Delete(nil).Error
}

var (
	ErrSectionLanguage    = errors.New("title does not match rail portal")
	ErrSectionUnpublished = errors.New("title is not published")
	ErrSectionDuplicate   = errors.New("title already attached")
	ErrSectionResume      = errors.New("continue watching is automatic")
)

func (r *catalogAdminGormRepo) ListSectionItems(ctx context.Context, sectionID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("section_items si").
		Select("si.*, c.title, c.original_language_code, c.status").
		Joins("LEFT JOIN contents c ON c.id = si.content_id").
		Where("si.section_id = ?", sectionID).Order("si.display_order ASC, si.id ASC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *catalogAdminGormRepo) AddSectionItem(ctx context.Context, sectionID int64, body map[string]interface{}) (map[string]interface{}, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var section map[string]interface{}
		if err := tx.Table("sections").Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", sectionID).Take(&section).Error; err != nil {
			return err
		}
		section = normalizeSectionRow(section)
		if section["sectionType"] == "CONTINUE_WATCHING" {
			return ErrSectionResume
		}
		contentID := ToInt64(body["content_id"])
		var content map[string]interface{}
		if err := tx.Table("contents").Select("id, status, original_language_code").Where("id = ?", contentID).Take(&content).Error; err != nil {
			return err
		}
		status, _ := content["status"].(string)
		if !strings.EqualFold(status, "PUBLISHED") {
			return ErrSectionUnpublished
		}
		scope, _ := section["portalScope"].(string)
		code, _ := content["original_language_code"].(string)
		if !PortalMatchesLanguage(scope, code) {
			return ErrSectionLanguage
		}
		var count int64
		if err := tx.Table("section_items").Where("section_id = ? AND content_id = ?", sectionID, contentID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrSectionDuplicate
		}
		body["section_id"], body["content_id"] = sectionID, contentID
		if _, exists := body["display_order"]; !exists {
			var order int64
			if err := tx.Table("section_items").Where("section_id = ?", sectionID).Select("COALESCE(MAX(display_order), 0) + 1").Scan(&order).Error; err != nil {
				return err
			}
			body["display_order"] = order
		}
		if !r.schema.TableColumns("section_items")["created_at"] {
			delete(body, "created_at")
		} else if _, ok := body["created_at"]; !ok {
			body["created_at"] = time.Now().UTC()
		}
		return tx.Table("section_items").Create(&body).Error
	})
	return NormalizeRow(body), err
}

func (r *catalogAdminGormRepo) RemoveSectionItem(ctx context.Context, sectionID, itemID int64) error {
	result := r.db.WithContext(ctx).Table("section_items").Where("id = ? AND section_id = ?", itemID, sectionID).Delete(nil)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *catalogAdminGormRepo) ActivateIntroVideo(ctx context.Context, id int64) error {
	_ = r.db.WithContext(ctx).Table("intro_videos").Where("id <> ?", id).Update("is_active", false).Error
	return r.db.WithContext(ctx).Table("intro_videos").Where("id = ?", id).Update("is_active", true).Error
}

func (r *catalogAdminGormRepo) UpdateLegalPage(ctx context.Context, key string, body map[string]interface{}) error {
	delete(body, "id")
	body["updated_at"] = time.Now().UTC()
	q := r.db.WithContext(ctx).Table("legal_pages")
	if id, err := strconv.ParseInt(key, 10, 64); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("slug = ?", key)
	}
	return q.Updates(body).Error
}

func (r *catalogAdminGormRepo) DeleteLegalPage(ctx context.Context, key string) error {
	q := r.db.WithContext(ctx).Table("legal_pages")
	if id, err := strconv.ParseInt(key, 10, 64); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("slug = ?", key)
	}
	return q.Delete(nil).Error
}
