package service

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type producerLoginTestRepo struct {
	repositories.UserRepository
	account     *models.User
	foldedCalls int
	exactError  error
	foldedError error
}

func (r *producerLoginTestRepo) GetByEmail(_ context.Context, email string) (*models.User, error) {
	if r.exactError != nil {
		return nil, r.exactError
	}
	if email == r.account.Email {
		return r.account, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *producerLoginTestRepo) GetByUniqueFoldedEmail(context.Context, string) (*models.User, error) {
	r.foldedCalls++
	if r.foldedError != nil {
		return nil, r.foldedError
	}
	return r.account, nil
}

func (*producerLoginTestRepo) UpdateLastLogin(context.Context, int64) error { return nil }

func TestProducerLoginEmailLookup(t *testing.T) {
	const password = " Test-password-for-fixture "
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo := &producerLoginTestRepo{account: &models.User{ID: 42, Email: "Producer@example.test", PasswordHash: string(hash), Status: "ACTIVE"}}
	svc := NewUserService(repo, nil)

	if user, err := svc.AuthenticateProducer(ctx, "Producer@example.test", password); err != nil || user.ID != 42 || repo.foldedCalls != 0 {
		t.Fatalf("existing exact login failed: %v, folded calls=%d", err, repo.foldedCalls)
	}
	if user, err := svc.AuthenticateProducer(ctx, "  PRODUCER@EXAMPLE.TEST  ", password); err != nil || user.ID != 42 || repo.foldedCalls != 1 {
		t.Fatalf("normalized producer login failed: %v, folded calls=%d", err, repo.foldedCalls)
	}
	if _, err := svc.Authenticate(ctx, "PRODUCER@EXAMPLE.TEST", password); err == nil || repo.foldedCalls != 1 {
		t.Fatal("email fallback changed non-producer sign-in")
	}

	// An incorrect password still rejects the login and identifies the account for lockout.
	user, err := svc.AuthenticateProducer(ctx, "PRODUCER@EXAMPLE.TEST", "Test-password-for-fixture")
	if err == nil || user == nil || user.ID != 42 {
		t.Fatalf("expected rejected login with a lockout target, got %v", err)
	}
	if status, _, _ := ExtractServiceError(err); status != http.StatusUnauthorized {
		t.Fatalf("invalid password status = %d", status)
	}

	repo.foldedError = gorm.ErrRecordNotFound
	if user, err := svc.AuthenticateProducer(ctx, "PRODUCER@EXAMPLE.TEST", password); err == nil || user != nil {
		t.Fatal("a missing or ambiguous folded email authenticated")
	}

	repo.exactError = errors.New("database unavailable")
	attempts := repo.foldedCalls
	if _, err := svc.AuthenticateProducer(ctx, "Producer@example.test", password); !errors.Is(err, repo.exactError) || repo.foldedCalls != attempts {
		t.Fatalf("temporary lookup failure did not propagate: %v", err)
	}
}
