package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/models"
	"gorm.io/gorm"
)

// gormUserRepository is the GORM-backed implementation of UserRepository.
type gormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) repositories.UserRepository {
	return &gormUserRepository{db: db}
}

func (r *gormUserRepository) Create(ctx context.Context, u *models.User) (int64, error) {
	if err := r.db.WithContext(ctx).Create(u).Error; err != nil {
		return 0, fmt.Errorf("user create: %w", err)
	}
	return u.ID, nil
}

func (r *gormUserRepository) GetByID(ctx context.Context, id int64) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, fmt.Errorf("user get by id: %w", err)
	}
	return &u, nil
}

func (r *gormUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		return nil, fmt.Errorf("user get by email: %w", err)
	}
	return &u, nil
}

func (r *gormUserRepository) GetByUniqueFoldedEmail(ctx context.Context, email string) (*models.User, error) {
	var matches []models.User
	if err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?)", email).Limit(2).Find(&matches).Error; err != nil {
		return nil, err
	}
	if len(matches) != 1 {
		return nil, gorm.ErrRecordNotFound
	}
	return &matches[0], nil
}

func (r *gormUserRepository) Update(ctx context.Context, u *models.User) error {
	u.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Model(u).Updates(u).Error; err != nil {
		return fmt.Errorf("user update: %w", err)
	}
	return nil
}

func (r *gormUserRepository) UpdatePassword(ctx context.Context, id int64, hash string) error {
	if err := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{"password_hash": hash, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("user update password: %w", err)
	}
	return nil
}

func (r *gormUserRepository) UpdateLastLogin(ctx context.Context, id int64) error {
	now := time.Now()
	if err := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{"last_login_at": &now, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("user update last login: %w", err)
	}
	return nil
}
