package repository

import (
	"context"
	"errors"
	"strconv"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type portalAuthenticatorGorm struct{ db *gorm.DB }

func NewPortalAuthenticatorStore(db *gorm.DB) repositories.PortalAuthenticatorStore {
	if db == nil {
		return nil
	}
	return &portalAuthenticatorGorm{db: db}
}

// EnsurePortalAuthenticatorRLS also applies to the table owner. Backups need a
// separately provisioned role that can read every row without applying policies.
func EnsurePortalAuthenticatorRLS(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, stmt := range []string{
			"ALTER TABLE public.portal_authenticators ENABLE ROW LEVEL SECURITY",
			"ALTER TABLE public.portal_authenticators FORCE ROW LEVEL SECURITY",
			"DROP POLICY IF EXISTS authenticator_owner ON public.portal_authenticators",
			`CREATE POLICY authenticator_owner ON public.portal_authenticators
			 USING (user_id::text = current_setting('maxx.authenticator_user', true))
			 WITH CHECK (user_id::text = current_setting('maxx.authenticator_user', true))`,
		} {
			if err := tx.Exec(stmt).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *portalAuthenticatorGorm) asUser(ctx context.Context, userID int64, fn func(*gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT set_config('maxx.authenticator_user', ?, true)", strconv.FormatInt(userID, 10)).Error; err != nil {
			return err
		}
		return fn(tx)
	})
}

func (r *portalAuthenticatorGorm) GetPortalAuthenticator(ctx context.Context, userID int64) ([]byte, error) {
	var row models.PortalAuthenticator
	err := r.asUser(ctx, userID, func(tx *gorm.DB) error {
		return tx.Select("secret").Where("user_id = ?", userID).Take(&row).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return row.Secret, err
}

func (r *portalAuthenticatorGorm) EnrollPortalAuthenticator(ctx context.Context, userID int64, secret []byte, counter int64) (bool, error) {
	var enrolled bool
	err := r.asUser(ctx, userID, func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.PortalAuthenticator{
			UserID: userID, Secret: secret, Counter: counter,
		})
		enrolled = result.RowsAffected == 1
		return result.Error
	})
	return enrolled, err
}

func (r *portalAuthenticatorGorm) ConsumePortalAuthenticatorCounter(ctx context.Context, userID, counter int64) (bool, error) {
	var consumed bool
	err := r.asUser(ctx, userID, func(tx *gorm.DB) error {
		result := tx.Model(&models.PortalAuthenticator{}).
			Where("user_id = ? AND counter < ?", userID, counter).Update("counter", counter)
		consumed = result.RowsAffected == 1
		return result.Error
	})
	return consumed, err
}
