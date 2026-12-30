package service

import (
	"context"
	"fmt"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"gorm.io/gorm"
)

// BannerService encapsulates business logic for Banner operations.
type BannerService struct {
	bannerRepo repositories.BannerRepository
	db         *gorm.DB
}

// NewBannerService creates a BannerService.
func NewBannerService(bannerRepo repositories.BannerRepository, db *gorm.DB) *BannerService {
	return &BannerService{bannerRepo: bannerRepo, db: db}
}

// ListBanners returns banners, optionally filtered to active only.
func (s *BannerService) ListBanners(ctx context.Context, activeOnly bool, platform string) ([]*models.Banner, error) {
	return s.bannerRepo.List(ctx, activeOnly, platform)
}

// CreateBanner creates a banner within a transaction and dispatches an async cache-invalidation event.
func (s *BannerService) CreateBanner(ctx context.Context, b *models.Banner) (int64, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return 0, fmt.Errorf("begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	txRepo := repository.NewGormBannerRepository(tx)
	id, err := txRepo.Create(ctx, b)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("create banner: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}

	// Async cache invalidation via goroutine (non-blocking).
	// Recover + bounded context so a panic or slow Redis call cannot crash
	// the process during long runs.
	go func() {
		defer func() { _ = recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.invalidateBannerCache(ctx, platformFromBanner(b))
	}()

	return id, nil
}

// UpdateBanner updates a banner within a transaction.
func (s *BannerService) UpdateBanner(ctx context.Context, b *models.Banner) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	txRepo := repository.NewGormBannerRepository(tx)
	if err := txRepo.Update(ctx, b); err != nil {
		tx.Rollback()
		return fmt.Errorf("update banner: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	go func() {
		defer func() { _ = recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.invalidateBannerCache(ctx, platformFromBanner(b))
	}()
	return nil
}

// DeleteBanner removes a banner within a transaction.
func (s *BannerService) DeleteBanner(ctx context.Context, id int64) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	txRepo := repository.NewGormBannerRepository(tx)
	if err := txRepo.Delete(ctx, id); err != nil {
		tx.Rollback()
		return fmt.Errorf("delete banner: %w", err)
	}

	return tx.Commit().Error
}

// GetBanner fetches a single banner by ID.
func (s *BannerService) GetBanner(ctx context.Context, id int64) (*models.Banner, error) {
	return s.bannerRepo.GetByID(ctx, id)
}

// invalidateBannerCache is an async goroutine task.
func (s *BannerService) invalidateBannerCache(ctx context.Context, platform string) {
	_ = ctx
	_ = platform
	// In production: purge Redis/CDN cache for banner listings.
}

func platformFromBanner(b *models.Banner) string {
	if b.Placement != nil {
		return *b.Placement
	}
	return "ALL"
}
