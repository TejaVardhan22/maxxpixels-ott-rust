package repositories

import (
	"context"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
)

// ContentRepository defines the data access contract for Content entities.
// Implementations are free to use GORM, raw SQL, or any other persistence mechanism.
type ContentRepository interface {
	Create(ctx context.Context, c *models.Content) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Content, error)
	GetBySlug(ctx context.Context, slug string) (*models.Content, error)
	List(ctx context.Context, opts ListContentOpts) ([]*models.Content, int64, error)
	Update(ctx context.Context, c *models.Content) error
	Delete(ctx context.Context, id int64) error
	AssignCategories(ctx context.Context, contentID int64, categoryIDs []int64) error
	AssignGenres(ctx context.Context, contentID int64, genreIDs []int64) error
	IncrementViewCount(ctx context.Context, contentID int64) error
}

// ListContentOpts holds optional filters for ContentRepository.List.
type ListContentOpts struct {
	Page        int
	Size        int
	ContentType string
	Status      string
	IsFeatured  *bool
	IsTrending  *bool
	Search      string
	OrderBy     string
	Language    string
}

// BannerRepository defines the data access contract for Banner entities.
type BannerRepository interface {
	Create(ctx context.Context, b *models.Banner) (int64, error)
	List(ctx context.Context, activeOnly bool, platform string) ([]*models.Banner, error)
	GetByID(ctx context.Context, id int64) (*models.Banner, error)
	Update(ctx context.Context, b *models.Banner) error
	Delete(ctx context.Context, id int64) error
}

var _ = time.Second
