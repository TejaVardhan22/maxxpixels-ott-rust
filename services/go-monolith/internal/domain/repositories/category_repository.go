package repositories

import (
	"context"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
)

// TaxonomyRepository defines the data access contract for categories and genres.
type TaxonomyRepository interface {
	// Categories
	CreateCategory(ctx context.Context, c *models.Category) (int64, error)
	GetCategory(ctx context.Context, id int64) (*models.Category, error)
	GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error)
	ListCategories(ctx context.Context, activeOnly bool) ([]*models.Category, error)
	UpdateCategory(ctx context.Context, c *models.Category) error
	DeleteCategory(ctx context.Context, id int64) error

	// Genres
	CreateGenre(ctx context.Context, g *models.Genre) (int64, error)
	GetGenre(ctx context.Context, id int64) (*models.Genre, error)
	GetGenreBySlug(ctx context.Context, slug string) (*models.Genre, error)
	ListGenres(ctx context.Context, activeOnly bool) ([]*models.Genre, error)
	UpdateGenre(ctx context.Context, g *models.Genre) error
	DeleteGenre(ctx context.Context, id int64) error
}

var _ = time.Second
