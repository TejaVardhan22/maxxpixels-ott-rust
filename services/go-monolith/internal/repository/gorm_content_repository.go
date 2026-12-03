package repository

import (
	"strings"
	"context"
	"fmt"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

// gormContentRepository is the GORM-backed implementation of ContentRepository.
type gormContentRepository struct {
	db *gorm.DB
}

// WithDB returns a new repository bound to the given GORM DB (supports transactions).
func (r *gormContentRepository) WithDB(db *gorm.DB) repositories.ContentRepository {
	return &gormContentRepository{db: db}
}

func NewGormContentRepository(db *gorm.DB) repositories.ContentRepository {
	return &gormContentRepository{db: db}
}

func (r *gormContentRepository) dbFor(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx)
}

func (r *gormContentRepository) Create(ctx context.Context, c *models.Content) (int64, error) {
	if err := r.dbFor(ctx).Create(c).Error; err != nil {
		return 0, fmt.Errorf("content create: %w", err)
	}
	return c.ID, nil
}

func (r *gormContentRepository) GetByID(ctx context.Context, id int64) (*models.Content, error) {
	var c models.Content
	if err := r.dbFor(ctx).First(&c, id).Error; err != nil {
		return nil, fmt.Errorf("content get by id: %w", err)
	}
	return &c, nil
}

func (r *gormContentRepository) GetBySlug(ctx context.Context, slug string) (*models.Content, error) {
	var c models.Content
	if err := r.dbFor(ctx).Where("slug = ?", slug).First(&c).Error; err != nil {
		return nil, fmt.Errorf("content get by slug: %w", err)
	}
	return &c, nil
}

func (r *gormContentRepository) List(ctx context.Context, opts repositories.ListContentOpts) ([]*models.Content, int64, error) {
	var items []*models.Content
	var total int64

	q := r.dbFor(ctx).Model(&models.Content{})

	if opts.ContentType != "" {
		q = q.Where("content_type = ?", opts.ContentType)
	}
	if opts.Status != "" {
		q = q.Where("status = ?", opts.Status)
	}
	if opts.IsFeatured != nil {
		q = q.Where("is_featured = ?", *opts.IsFeatured)
	}
	if opts.IsTrending != nil {
		q = q.Where("is_trending = ?", *opts.IsTrending)
	}
	if opts.Search != "" {
		q = q.Where("title ILIKE ?", "%"+opts.Search+"%")
	}
	if opts.Language != "" {
		lang := strings.ToLower(strings.TrimSpace(opts.Language))
		indianLangs := []string{"hindi","hi","tamil","ta","telugu","te","kannada","kn","malayalam","ml","marathi","mr","bengali","bn","gujarati","gu","punjabi","pa","odia","or","assamese","as","bhojpuri","bho","konkani","kok","sanskrit","sa","urdu","ur"}
		kannada := []string{"kannada","kn"}
		matchAny := func(vals []string) {
			args := make([]interface{}, 0, len(vals))
			ph := make([]string, 0, len(vals))
			for _, v := range vals { ph = append(ph, "?"); args = append(args, v) }
			q = q.Where("LOWER(COALESCE(original_language_code,'')) IN ("+strings.Join(ph, ",")+")", args...)
		}
		excludeAny := func(vals []string) {
			args := make([]interface{}, 0, len(vals))
			ph := make([]string, 0, len(vals))
			for _, v := range vals { ph = append(ph, "?"); args = append(args, v) }
			q = q.Where("LOWER(COALESCE(original_language_code,'')) NOT IN ("+strings.Join(ph, ",")+") AND COALESCE(original_language_code,'') <> ''", args...)
		}
		switch lang {
		case "kannada", "kn":
			matchAny(kannada)
		case "non-kannada", "non_kannada", "all_indian", "all-indian":
			excludeAny(kannada)
		case "all":
			// no filter
		default:
			// map common names to code variants
			alias := map[string][]string{
				"hindi":{"hindi","hi"},"tamil":{"tamil","ta"},"telugu":{"telugu","te"},"malayalam":{"malayalam","ml"},
				"marathi":{"marathi","mr"},"bengali":{"bengali","bn"},"gujarati":{"gujarati","gu"},"punjabi":{"punjabi","pa"},
				"odia":{"odia","or"},"assamese":{"assamese","as"},"urdu":{"urdu","ur"},"bhojpuri":{"bhojpuri","bho"},
			}
			if vals, ok := alias[lang]; ok {
				matchAny(vals)
			} else if len(lang) == 2 || len(lang) == 3 {
				matchAny([]string{lang})
			} else {
				_ = indianLangs
				q = q.Where("LOWER(COALESCE(original_language_code,'')) = ?", lang)
			}
		}
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("content count: %w", err)
	}

	orderBy := "created_at DESC"
	switch strings.ToLower(strings.TrimSpace(opts.OrderBy)) {
	case "popular", "views", "view_count desc", "top":
		orderBy = "COALESCE(view_count, 0) DESC, created_at DESC"
	case "trending":
		orderBy = "COALESCE(is_trending, false) DESC, COALESCE(view_count, 0) DESC, created_at DESC"
	case "latest", "newest", "release_date desc":
		orderBy = "COALESCE(release_date, created_at) DESC, created_at DESC"
	case "upcoming", "release_date asc":
		orderBy = "COALESCE(scheduled_publish_at, release_date, created_at) ASC"
	case "created_at asc":
		orderBy = "created_at ASC"
	case "title asc":
		orderBy = "title ASC"
	}
	offset := (opts.Page - 1) * opts.Size
	if offset < 0 {
		offset = 0
	}

	if err := q.Order(orderBy).Limit(opts.Size).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("content list: %w", err)
	}

	return items, total, nil
}

func (r *gormContentRepository) Update(ctx context.Context, c *models.Content) error {
	if err := r.dbFor(ctx).Model(c).Updates(map[string]interface{}{
		"title": c.Title, "slug": c.Slug, "description": c.Description,
		"status": c.Status, "poster_url": c.PosterUrl,
		"landscape_image_url": c.LandscapeImageUrl, "banner_image_url": c.BannerImageUrl,
		"age_rating": c.AgeRating, "duration_seconds": c.DurationSeconds,
		"release_year": c.ReleaseYear, "is_premium": c.IsPremium,
		"is_featured": c.IsFeatured, "is_trending": c.IsTrending,
		"is_original": c.IsOriginal, "updated_at": "now()",
	}).Error; err != nil {
		return fmt.Errorf("content update: %w", err)
	}
	return nil
}

func (r *gormContentRepository) Delete(ctx context.Context, id int64) error {
	if err := r.dbFor(ctx).Delete(&models.Content{}, id).Error; err != nil {
		return fmt.Errorf("content delete: %w", err)
	}
	return nil
}

func (r *gormContentRepository) AssignCategories(ctx context.Context, contentID int64, categoryIDs []int64) error {
	if len(categoryIDs) == 0 {
		return r.dbFor(ctx).Exec("DELETE FROM content_categories WHERE content_id = ?", contentID).Error
	}
	if err := r.dbFor(ctx).Exec("DELETE FROM content_categories WHERE content_id = ?", contentID).Error; err != nil {
		return fmt.Errorf("content categories clear: %w", err)
	}
	var rows []models.ContentCategory
	for _, cid := range categoryIDs {
		rows = append(rows, models.ContentCategory{ContentId: contentID, CategoryId: cid})
	}
	if err := r.dbFor(ctx).CreateInBatches(rows, 100).Error; err != nil {
		return fmt.Errorf("content categories insert: %w", err)
	}
	return nil
}

func (r *gormContentRepository) AssignGenres(ctx context.Context, contentID int64, genreIDs []int64) error {
	if len(genreIDs) == 0 {
		return r.dbFor(ctx).Exec("DELETE FROM content_genres WHERE content_id = ?", contentID).Error
	}
	if err := r.dbFor(ctx).Exec("DELETE FROM content_genres WHERE content_id = ?", contentID).Error; err != nil {
		return fmt.Errorf("content genres clear: %w", err)
	}
	var rows []models.ContentGenre
	for _, gid := range genreIDs {
		rows = append(rows, models.ContentGenre{ContentId: contentID, GenreId: gid})
	}
	if err := r.dbFor(ctx).CreateInBatches(rows, 100).Error; err != nil {
		return fmt.Errorf("content genres insert: %w", err)
	}
	return nil
}

func (r *gormContentRepository) IncrementViewCount(ctx context.Context, contentID int64) error {
	if err := r.dbFor(ctx).Model(&models.Content{}).Where("id = ?", contentID).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error; err != nil {
		return fmt.Errorf("content increment view count: %w", err)
	}
	return nil
}
