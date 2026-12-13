package repositories

import (
	"context"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
)

// UserRepository defines the data access contract for User entities.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByUniqueFoldedEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, u *models.User) error
	UpdatePassword(ctx context.Context, id int64, hash string) error
	UpdateLastLogin(ctx context.Context, id int64) error
}

var _ = time.Second
