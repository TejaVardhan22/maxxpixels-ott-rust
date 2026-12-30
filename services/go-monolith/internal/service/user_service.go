package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/pkg/models"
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

func isProducerOnlyUserTx(ctx context.Context, tx *gorm.DB, userID int64) bool {
	if tx == nil || userID <= 0 {
		return false
	}
	var roleNames []string
	_ = tx.WithContext(ctx).Raw("SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = ?", userID).Scan(&roleNames).Error
	hasProducer := false
	hasRegularOrAdmin := false
	for _, rn := range roleNames {
		u := strings.ToUpper(strings.TrimSpace(rn))
		if strings.Contains(u, "PRODUCER") {
			hasProducer = true
		}
		switch u {
		case "USER", "ROLE_USER", "ADMIN", "ROLE_ADMIN", "SUPER_ADMIN", "ROLE_SUPER_ADMIN":
			hasRegularOrAdmin = true
		}
	}
	if !hasProducer {
		var ppCnt int64
		tx.WithContext(ctx).Table("producer_profiles").Where("user_id = ?", userID).Count(&ppCnt)
		hasProducer = ppCnt > 0
	}
	return hasProducer && !hasRegularOrAdmin
}

func ensureUserRoleAndDefaultProfileTx(ctx context.Context, tx *gorm.DB, userID int64, fullName string, now time.Time) error {
	if tx == nil || userID <= 0 {
		return fmt.Errorf("database unavailable")
	}
	var roleID int64
	tx.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID)
	if roleID == 0 {
		_ = tx.WithContext(ctx).Exec(
			"INSERT INTO roles(name, code, description, is_system_role, created_at) VALUES ('ROLE_USER', 'ROLE_USER', 'Standard Viewer User', true, ?) ON CONFLICT DO NOTHING",
			now,
		).Error
		tx.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID)
	}
	if roleID > 0 {
		if err := tx.WithContext(ctx).Exec("INSERT INTO user_roles(user_id, role_id) VALUES (?, ?) ON CONFLICT DO NOTHING", userID, roleID).Error; err != nil {
			return err
		}
	}
	profileName := strings.TrimSpace(fullName)
	if profileName == "" {
		profileName = "OTT Viewer"
	}
	var profCnt int64
	tx.WithContext(ctx).Table("profiles").Where("user_id = ?", userID).Count(&profCnt)
	if profCnt == 0 {
		_ = tx.WithContext(ctx).Exec(
			"INSERT INTO profiles(user_id, name, is_kids, is_default, created_at, updated_at) VALUES (?, ?, false, true, ?, ?)",
			userID, profileName, now, now,
		).Error
	}
	return nil
}

// Register creates a new user with a bcrypt-hashed password inside a transaction,
// or activates Viewer (ROLE_USER) access for an existing Producer-only account after verifying their password.
func (s *UserService) Register(ctx context.Context, email, password, fullName, phone string) (*RegisterResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	phone = strings.TrimSpace(phone)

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

	now := time.Now().UTC()
	txRepo := repository.NewGormUserRepository(tx)

	var existing models.User
	if err := tx.WithContext(ctx).Where("LOWER(COALESCE(email,'')) = LOWER(?)", email).Order("id ASC").First(&existing).Error; err == nil && existing.ID > 0 {
		if !isProducerOnlyUserTx(ctx, tx, existing.ID) {
			tx.Rollback()
			return nil, fmt.Errorf("email already registered")
		}
		if !AccountAllowsLogin(existing.Status) {
			tx.Rollback()
			return nil, fmt.Errorf("Your account is blocked or suspended. Please contact support.")
		}
		if strings.TrimSpace(existing.PasswordHash) == "" || bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(password)) != nil {
			tx.Rollback()
			return nil, fmt.Errorf("This email belongs to a Producer account. Enter your existing Producer password or register with mobile OTP to activate Viewer (User) access.")
		}
		if err := ensureUserRoleAndDefaultProfileTx(ctx, tx, existing.ID, fullName, now); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("activate viewer role: %w", err)
		}
		upd := map[string]interface{}{"updated_at": now}
		if (existing.FullName == nil || strings.TrimSpace(*existing.FullName) == "") && fullName != "" {
			upd["full_name"] = fullName
		}
		_ = tx.WithContext(ctx).Table("users").Where("id = ?", existing.ID).Updates(upd).Error
		if err := tx.Commit().Error; err != nil {
			return nil, fmt.Errorf("commit transaction: %w", err)
		}
		return &RegisterResult{UserID: existing.ID, Email: existing.Email}, nil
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
	if err := ensureUserRoleAndDefaultProfileTx(ctx, tx, u.ID, fullName, now); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("assign user role: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	// Async welcome-email dispatch via goroutine (non-blocking).
	// Recover + bounded context so a panic or slow email/SMS call cannot crash
	// the process during long runs.
	go func() {
		defer func() { _ = recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		s.dispatchWelcomeEmail(ctx, u.ID, email)
	}()

	return &RegisterResult{UserID: u.ID, Email: email}, nil
}

// dispatchWelcomeEmail is an async background task (goroutine).
func (s *UserService) dispatchWelcomeEmail(ctx context.Context, userID int64, email string) {
	_ = ctx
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
	if !validLoginCredentials(u, password) {
		return nil, fmt.Errorf("invalid credentials")
	}
	s.recordLastLogin(u.ID)
	return u, nil
}

// AuthenticateProducer returns the matched account on password failure so the
// caller can apply the same lockout policy to all spellings of its email.
func (s *UserService) AuthenticateProducer(ctx context.Context, email, password string) (*models.User, error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if trimmed := strings.TrimSpace(email); trimmed != "" && errors.Is(err, gorm.ErrRecordNotFound) {
		if trimmed != email {
			u, err = s.userRepo.GetByEmail(ctx, trimmed)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			u, err = s.userRepo.GetByUniqueFoldedEmail(ctx, trimmed)
		}
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find producer login account: %w", err)
	}
	if !validLoginCredentials(u, password) {
		return u, UnauthorizedErr("Invalid email or password")
	}
	s.recordLastLogin(u.ID)
	return u, nil
}

func validLoginCredentials(u *models.User, password string) bool {
	return u != nil && AccountAllowsLogin(u.Status) &&
		bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

func (s *UserService) recordLastLogin(userID int64) {
	// Update last login asynchronously (does not block auth response).
	// Recover + bounded context so a panic or slow DB call cannot crash the
	// process or leak a goroutine during long runs.
	go func() {
		defer func() { _ = recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.userRepo.UpdateLastLogin(ctx, userID); err != nil {
			// Log and continue; last-login is non-critical
			_ = err
		}
	}()
}

// AccountAllowsLogin applies the same disabled-account rules to every credential flow.
func AccountAllowsLogin(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "BLOCKED", "SUSPENDED", "DEACTIVATED", "DELETED", "DISABLED", "INACTIVE", "BANNED":
		return false
	}
	return true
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
	return getUserRoles(ctx, s.db, userID)
}

func getUserRoles(ctx context.Context, db *gorm.DB, userID int64) ([]string, error) {
	var roles []string
	err := db.WithContext(ctx).
		Table("roles").
		Select("roles.name").
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Joins("JOIN users ON users.id = user_roles.user_id").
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
	if phone != nil {
		roles, err := s.GetRoles(ctx, id)
		if err != nil {
			return err
		}
		if hasPortalRole(roles) {
			phone = nil
		}
	}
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
	JWTExpirationHours         int    `json:"jwtExpirationHours"`
	RefreshTokenExpirationDays int    `json:"refreshTokenExpirationDays"`
	MaxFailedLoginAttempts     int    `json:"maxFailedLoginAttempts"`
	AllowedIPCIDRBlocks        string `json:"allowedIpCidrBlocks"`
	EnforceMFAAdmin            bool   `json:"enforceMfaAdmin"`
	EnforceMFAProducer         bool   `json:"enforceMfaProducer"`
	producerMFAOverride        *bool
}

func (s *UserService) GetSecurityPolicy(ctx context.Context) SecurityPolicy {
	return s.GetProducerSecurityPolicy(ctx, 0)
}

func (s *UserService) GetProducerSecurityPolicy(ctx context.Context, userID int64) SecurityPolicy {
	return loadSecurityPolicy(ctx, s.db, userID)
}

func loadSecurityPolicy(ctx context.Context, db *gorm.DB, userID int64) SecurityPolicy {
	p := SecurityPolicy{JWTExpirationHours: 24, RefreshTokenExpirationDays: 30, MaxFailedLoginAttempts: 5, EnforceMFAAdmin: true, EnforceMFAProducer: true}
	var row struct {
		Data     string
		Override *bool
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT data::text AS data,
		       CASE WHEN jsonb_typeof(override) = 'boolean' THEN override::text::boolean END AS override
		FROM (
			SELECT CASE WHEN jsonb_typeof(data) = 'object' THEN data - 'producerMfaOverrides' ELSE '{}'::jsonb END AS data,
			       data->'producerMfaOverrides'->?::text AS override
			FROM security_policies WHERE id=1
		) AS policy`, strconv.FormatInt(userID, 10)).Scan(&row).Error; err == nil && strings.TrimSpace(row.Data) != "" {
		if err := json.Unmarshal([]byte(row.Data), &p); err != nil {
			p.EnforceMFAProducer = true
		} else {
			p.producerMFAOverride = row.Override
		}
	}
	p.EnforceMFAAdmin = true
	if p.JWTExpirationHours <= 0 {
		p.JWTExpirationHours = 24
	}
	if p.RefreshTokenExpirationDays <= 0 {
		p.RefreshTokenExpirationDays = 30
	}
	if p.MaxFailedLoginAttempts <= 0 {
		p.MaxFailedLoginAttempts = 5
	}
	return p
}

// EnsureLoginLockColumns runs before login queries can prepare a users table read.
func (s *UserService) EnsureLoginLockColumns() error {
	rows, err := s.db.Raw("SELECT failed_login_attempts, locked_until FROM users LIMIT 0").Rows()
	if err == nil {
		return rows.Close()
	}
	return s.db.Exec(`ALTER TABLE users
		ADD COLUMN IF NOT EXISTS failed_login_attempts INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ`).Error
}

func (s *UserService) IsLoginLocked(ctx context.Context, userID int64) (bool, time.Time) {
	var row struct{ LockedUntil *time.Time }
	s.db.WithContext(ctx).Raw("SELECT locked_until FROM users WHERE id=?", userID).Scan(&row)
	if row.LockedUntil != nil && row.LockedUntil.After(time.Now()) {
		return true, *row.LockedUntil
	}
	return false, time.Time{}
}

func (s *UserService) RecordLoginFailure(ctx context.Context, userID int64, maxAttempts int) (locked bool) {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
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
	s.db.Exec("UPDATE users SET failed_login_attempts=0, locked_until=NULL, updated_at=NOW() WHERE id=?", userID)
}

func IsIPAllowedByCIDR(remoteIP, cidrList string) bool {
	cidrList = strings.TrimSpace(cidrList)
	if cidrList == "" {
		return true
	}
	ipStr := strings.TrimSpace(remoteIP)
	if host, _, err := net.SplitHostPort(ipStr); err == nil {
		ipStr = host
	}
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	for _, part := range strings.Split(cidrList, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			_, nw, err := net.ParseCIDR(part)
			if err == nil && nw.Contains(ip) {
				return true
			}
		} else {
			if pip := net.ParseIP(part); pip != nil && pip.Equal(ip) {
				return true
			}
		}
	}
	return false
}
