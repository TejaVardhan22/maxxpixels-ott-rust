package repository

import (
	"context"
	"fmt"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

// gormTaxonomyRepository is the GORM-backed implementation of TaxonomyRepository.
type gormTaxonomyRepository struct {
	db *gorm.DB
}

func NewGormTaxonomyRepository(db *gorm.DB) repositories.TaxonomyRepository {
	return &gormTaxonomyRepository{db: db}
}

// Categories

func (r *gormTaxonomyRepository) CreateCategory(ctx context.Context, c *models.Category) (int64, error) {
	if err := r.db.WithContext(ctx).Create(c).Error; err != nil {
		return 0, fmt.Errorf("category create: %w", err)
	}
	return c.ID, nil
}

func (r *gormTaxonomyRepository) GetCategory(ctx context.Context, id int64) (*models.Category, error) {
	var c models.Category
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, fmt.Errorf("category get by id: %w", err)
	}
	return &c, nil
}

func (r *gormTaxonomyRepository) GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error) {
	var c models.Category
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&c).Error; err != nil {
		return nil, fmt.Errorf("category get by slug: %w", err)
	}
	return &c, nil
}

func (r *gormTaxonomyRepository) ListCategories(ctx context.Context, activeOnly bool) ([]*models.Category, error) {
	var items []*models.Category
	q := r.db.WithContext(ctx).Model(&models.Category{}).Order("display_order ASC, name ASC")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("category list: %w", err)
	}
	return items, nil
}

func (r *gormTaxonomyRepository) UpdateCategory(ctx context.Context, c *models.Category) error {
		if err := r.db.WithContext(ctx).Model(c).Updates(c).Error; err != nil {
		return fmt.Errorf("category update: %w", err)
	}
	return nil
}

func (r *gormTaxonomyRepository) DeleteCategory(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&models.Category{}, id).Error; err != nil {
		return fmt.Errorf("category delete: %w", err)
	}
	return nil
}

// Genres

func (r *gormTaxonomyRepository) CreateGenre(ctx context.Context, g *models.Genre) (int64, error) {
	if err := r.db.WithContext(ctx).Create(g).Error; err != nil {
		return 0, fmt.Errorf("genre create: %w", err)
	}
	return g.ID, nil
}

func (r *gormTaxonomyRepository) GetGenre(ctx context.Context, id int64) (*models.Genre, error) {
	var g models.Genre
	if err := r.db.WithContext(ctx).First(&g, id).Error; err != nil {
		return nil, fmt.Errorf("genre get by id: %w", err)
	}
	return &g, nil
}

func (r *gormTaxonomyRepository) GetGenreBySlug(ctx context.Context, slug string) (*models.Genre, error) {
	var g models.Genre
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&g).Error; err != nil {
		return nil, fmt.Errorf("genre get by slug: %w", err)
	}
	return &g, nil
}

func (r *gormTaxonomyRepository) ListGenres(ctx context.Context, activeOnly bool) ([]*models.Genre, error) {
	var items []*models.Genre
	q := r.db.WithContext(ctx).Model(&models.Genre{}).Order("display_order ASC, name ASC")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("genre list: %w", err)
	}
	return items, nil
}

func (r *gormTaxonomyRepository) UpdateGenre(ctx context.Context, g *models.Genre) error {
		if err := r.db.WithContext(ctx).Model(g).Updates(g).Error; err != nil {
		return fmt.Errorf("genre update: %w", err)
	}
	return nil
}

func (r *gormTaxonomyRepository) DeleteGenre(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&models.Genre{}, id).Error; err != nil {
		return fmt.Errorf("genre delete: %w", err)
	}
	return nil
}
