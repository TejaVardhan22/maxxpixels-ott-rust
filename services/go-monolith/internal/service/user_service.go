package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService encapsulates business logic for User operations.
type UserService struct {
	userRepo repositories.UserRepository
	db       *gorm.DB
}

// NewUserService creates a UserService.
func NewUserService(userRepo repositories.UserRepository, db *gorm.DB) *UserService {
	return &UserService{userRepo: userRepo, db: db}
}

// RegisterResult holds the outcome of user registration.
type RegisterResult struct {
	UserID int64
	Email  string
}

// Register creates a new user with a bcrypt-hashed password inside a transaction.
func (s *UserService) Register(ctx context.Context, email, password, fullName, phone string) (*RegisterResult, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Check if email already exists within the same transaction
	txRepo := repository.NewGormUserRepository(tx)
	if _, err := txRepo.GetByEmail(ctx, email); err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &models.User{
		Email:         email,
		PasswordHash:  string(hash),
		FullName:      &fullName,
		Phone:         &phone,
		AuthMethod:    "PASSWORD",
		Status:        "ACTIVE",
		EmailVerified: false,
	}

	if _, err := txRepo.Create(ctx, u); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create user: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	// Async welcome-email dispatch via goroutine (non-blocking)
	go s.dispatchWelcomeEmail(u.ID, email)

	return &RegisterResult{UserID: u.ID, Email: email}, nil
}

// dispatchWelcomeEmail is an async background task (goroutine).
func (s *UserService) dispatchWelcomeEmail(userID int64, email string) {
	_ = userID
	_ = email
	// In production: call email/SMS service, push to queue.
}

// Authenticate validates email/password and returns the user on success.
func (s *UserService) Authenticate(ctx context.Context, email, password string) (*models.User, error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Update last login asynchronously (does not block auth response)
	go func() {
		if err := s.userRepo.UpdateLastLogin(context.Background(), u.ID); err != nil {
			// Log and continue; last-login is non-critical
			_ = err
		}
	}()

	return u, nil
}

// GetByEmail fetches a user by email.
func (s *UserService) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}

// HasActiveSubscription returns true if user has an active/trialing subscription.
// Works seamlessly whether the subscriptions table uses end_date (production) or current_end_at.
func (s *UserService) HasActiveSubscription(ctx context.Context, userID int64) bool {
	if userID <= 0 {
		return false
	}
	var cols []string
	_ = s.db.WithContext(ctx).Raw(`
		SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'subscriptions'
		  AND column_name IN ('end_date', 'current_end_at')
	`).Scan(&cols).Error

	hasEndDate := false
	hasCurrentEndAt := false
	for _, col := range cols {
		if col == "end_date" {
			hasEndDate = true
		} else if col == "current_end_at" {
			hasCurrentEndAt = true
		}
	}

	var dateCond string
	switch {
	case hasEndDate && hasCurrentEndAt:
		dateCond = "AND (COALESCE(end_date, current_end_at) IS NULL OR COALESCE(end_date, current_end_at) > NOW())"
	case hasEndDate:
		dateCond = "AND (end_date IS NULL OR end_date > NOW())"
	case hasCurrentEndAt:
		dateCond = "AND (current_end_at IS NULL OR current_end_at > NOW())"
	default:
		dateCond = ""
	}

	var cnt int64
	_ = s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM subscriptions
		WHERE user_id = ?
		  AND UPPER(COALESCE(status,'')) IN ('ACTIVE','TRIALING','AUTHENTICATED')
		  `+dateCond, userID).Scan(&cnt).Error
	return cnt > 0
}

// GetProfile fetches a user by ID.
func (s *UserService) GetProfile(ctx context.Context, id int64) (*models.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

// GetRoles returns role names for a user.
func (s *UserService) GetRoles(ctx context.Context, userID int64) ([]string, error) {
	var roles []string
	err := s.db.WithContext(ctx).
		Table("roles").
		Select("roles.name").
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", userID).
		Pluck("name", &roles).Error
	if err != nil {
		return nil, err
	}
	if len(roles) == 0 {
		roles = []string{"ROLE_USER"}
	}
	return roles, nil
}

// UpdateProfile updates basic profile fields within a transaction.
func (s *UserService) UpdateProfile(ctx context.Context, id int64, fullName, phone, avatarURL *string) error {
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

	txRepo := repository.NewGormUserRepository(tx)

	u, err := txRepo.GetByID(ctx, id)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("user not found: %w", err)
	}

	if fullName != nil {
		u.FullName = fullName
	}
	if phone != nil {
		u.Phone = phone
	}
	if avatarURL != nil {
		u.AvatarURL = avatarURL
	}

	if err := txRepo.Update(ctx, u); err != nil {
		tx.Rollback()
		return fmt.Errorf("update profile: %w", err)
	}

	return tx.Commit().Error
}

// ChangePassword updates the user's password within a transaction after verifying the old one.
func (s *UserService) ChangePassword(ctx context.Context, id int64, oldPassword, newPassword string) error {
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

	txRepo := repository.NewGormUserRepository(tx)

	u, err := txRepo.GetByID(ctx, id)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("user not found: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(oldPassword)); err != nil {
		tx.Rollback()
		return fmt.Errorf("invalid current password")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("hash password: %w", err)
	}

	if err := txRepo.UpdatePassword(ctx, id, string(hash)); err != nil {
		tx.Rollback()
		return fmt.Errorf("update password: %w", err)
	}

	return tx.Commit().Error
}

var _ = time.Second

type SecurityPolicy struct {
	JWTExpirationHours        int    `json:"jwtExpirationHours"`
	RefreshTokenExpirationDays int   `json:"refreshTokenExpirationDays"`
	MaxFailedLoginAttempts    int    `json:"maxFailedLoginAttempts"`
	AllowedIPCIDRBlocks       string `json:"allowedIpCidrBlocks"`
	EnforceMFAAdmin           bool   `json:"enforceMfaAdmin"`
	EnforceMFAProducer        bool   `json:"enforceMfaProducer"`
}

func (s *UserService) GetSecurityPolicy(ctx context.Context) SecurityPolicy {
	p := SecurityPolicy{JWTExpirationHours: 24, RefreshTokenExpirationDays: 30, MaxFailedLoginAttempts: 5, EnforceMFAAdmin: true, EnforceMFAProducer: true}
	var row struct{ Data string }
	if err := s.db.WithContext(ctx).Raw("SELECT COALESCE(data::text,'{}') as data FROM security_policies WHERE id=1").Scan(&row).Error; err == nil && strings.TrimSpace(row.Data) != "" {
		_ = json.Unmarshal([]byte(row.Data), &p)
	}
	if p.JWTExpirationHours <= 0 { p.JWTExpirationHours = 24 }
	if p.RefreshTokenExpirationDays <= 0 { p.RefreshTokenExpirationDays = 30 }
	if p.MaxFailedLoginAttempts <= 0 { p.MaxFailedLoginAttempts = 5 }
	return p
}

func (s *UserService) EnsureLoginLockColumns() {
	s.db.Exec("ALTER TABLE users ADD COLUMN IF NOT EXISTS failed_login_attempts INT DEFAULT 0")
	s.db.Exec("ALTER TABLE users ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ")
}

func (s *UserService) IsLoginLocked(ctx context.Context, userID int64) (bool, time.Time) {
	s.EnsureLoginLockColumns()
	var row struct{ LockedUntil *time.Time }
	s.db.WithContext(ctx).Raw("SELECT locked_until FROM users WHERE id=?", userID).Scan(&row)
	if row.LockedUntil != nil && row.LockedUntil.After(time.Now()) { return true, *row.LockedUntil }
	return false, time.Time{}
}

func (s *UserService) RecordLoginFailure(ctx context.Context, userID int64, maxAttempts int) (locked bool) {
	s.EnsureLoginLockColumns()
	if maxAttempts <= 0 { maxAttempts = 5 }
	s.db.Exec("UPDATE users SET failed_login_attempts = COALESCE(failed_login_attempts,0)+1, updated_at=NOW() WHERE id=?", userID)
	var attempts int
	s.db.WithContext(ctx).Raw("SELECT COALESCE(failed_login_attempts,0) FROM users WHERE id=?", userID).Scan(&attempts)
	if attempts >= maxAttempts {
		lockUntil := time.Now().Add(15 * time.Minute)
		s.db.Exec("UPDATE users SET locked_until=?, updated_at=NOW() WHERE id=?", lockUntil, userID)
		return true
	}
	return false
}

func (s *UserService) ClearLoginFailures(ctx context.Context, userID int64) {
	s.EnsureLoginLockColumns()
	s.db.Exec("UPDATE users SET failed_login_attempts=0, locked_until=NULL, updated_at=NOW() WHERE id=?", userID)
}

func IsIPAllowedByCIDR(remoteIP, cidrList string) bool {
	cidrList = strings.TrimSpace(cidrList)
	if cidrList == "" { return true }
	ipStr := strings.TrimSpace(remoteIP)
	if host, _, err := net.SplitHostPort(ipStr); err == nil { ipStr = host }
	ip := net.ParseIP(ipStr)
	if ip == nil { return false }
	for _, part := range strings.Split(cidrList, ",") {
		part = strings.TrimSpace(part)
		if part == "" { continue }
		if strings.Contains(part, "/") {
			_, nw, err := net.ParseCIDR(part)
			if err == nil && nw.Contains(ip) { return true }
		} else {
			if pip := net.ParseIP(part); pip != nil && pip.Equal(ip) { return true }
		}
	}
	return false
}
