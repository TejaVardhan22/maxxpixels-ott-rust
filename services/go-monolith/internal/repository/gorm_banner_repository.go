package repository

import (
	"context"
	"fmt"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

// gormBannerRepository is the GORM-backed implementation of BannerRepository.
type gormBannerRepository struct {
	db *gorm.DB
}

func NewGormBannerRepository(db *gorm.DB) repositories.BannerRepository {
	return &gormBannerRepository{db: db}
}

func (r *gormBannerRepository) Create(ctx context.Context, b *models.Banner) (int64, error) {
	if err := r.db.WithContext(ctx).Create(b).Error; err != nil {
		return 0, fmt.Errorf("banner create: %w", err)
	}
	return b.ID, nil
}

func (r *gormBannerRepository) List(ctx context.Context, activeOnly bool, platform string) ([]*models.Banner, error) {
	var items []*models.Banner
	q := r.db.WithContext(ctx).Model(&models.Banner{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	q = q.Order("display_order ASC, id DESC")
	if err := q.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("banner list: %w", err)
	}
	return items, nil
}

func (r *gormBannerRepository) GetByID(ctx context.Context, id int64) (*models.Banner, error) {
	var b models.Banner
	if err := r.db.WithContext(ctx).First(&b, id).Error; err != nil {
		return nil, fmt.Errorf("banner get by id: %w", err)
	}
	return &b, nil
}

func (r *gormBannerRepository) Update(ctx context.Context, b *models.Banner) error {
		if err := r.db.WithContext(ctx).Model(b).Updates(b).Error; err != nil {
		return fmt.Errorf("banner update: %w", err)
	}
	return nil
}

func (r *gormBannerRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&models.Banner{}, id).Error; err != nil {
		return fmt.Errorf("banner delete: %w", err)
	}
	return nil
}
