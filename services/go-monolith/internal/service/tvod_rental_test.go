package service

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type tvodRentalTestRepo struct {
	repositories.CommerceAdminRepository
	expiry time.Time
	err    error
}

func (*tvodRentalTestRepo) UserExists(context.Context, int64) bool         { return true }
func (*tvodRentalTestRepo) IsProducerOnlyUser(context.Context, int64) bool { return false }
func (r *tvodRentalTestRepo) GetActiveTVODRental(_ context.Context, userID, contentID int64) (bool, *time.Time, error) {
	if r.err != nil {
		return false, nil, r.err
	}
	if userID != 42 || contentID != 7 {
		return false, nil, nil
	}
	return true, &r.expiry, nil
}

func TestExistingTVODRentalBlocksNewCheckout(t *testing.T) {
	ctx := context.Background()
	repo := &tvodRentalTestRepo{expiry: time.Now().Add(time.Hour)}
	svc := &CommerceDomainService{repo: repo}
	result, err := svc.TVODRentalStatus(ctx, 42, 7)
	if err != nil || result["active"] != true || result["expiresAt"] != &repo.expiry {
		t.Fatalf("expected active rental status, got %v, %v", result, err)
	}
	result, err = svc.TVODRentalStatus(ctx, 43, 7)
	if err != nil || result["active"] != false {
		t.Fatalf("other viewer received this rental: %v, %v", result, err)
	}
	body := map[string]interface{}{"transaction_type": "rent", "content_id": 7}
	if _, err := svc.CreatePaymentOrder(ctx, 42, body); err == nil {
		t.Fatal("attempt to rent an active title created an order")
	} else if status, _, payload := ExtractServiceError(err); status != http.StatusConflict || payload["code"] != "TVOD_ALREADY_RENTED" {
		t.Fatalf("unexpected duplicate rental error: %v", err)
	}
	repo.err = errors.New("rental lookup unavailable")
	if _, err := svc.CreatePaymentOrder(ctx, 42, body); !errors.Is(err, repo.err) {
		t.Fatalf("checkout continued after a rental lookup failure: %v", err)
	}
}

// Zero whole-series pricing is not a free entitlement and must never reach payment creation.
type episodeOnlyRentalTestRepo struct{ tvodRentalTestRepo }

func (*episodeOnlyRentalTestRepo) GetTVODOffer(context.Context, int64) (map[string]interface{}, error) {
	return map[string]interface{}{"price": float64(0), "validityHours": 0}, nil
}
func TestEpisodeOnlySeriesBlocksWholeSeriesCheckout(t *testing.T) {
	svc := &CommerceDomainService{repo: &episodeOnlyRentalTestRepo{}}
	_, err := svc.CreatePaymentOrder(context.Background(), 43, map[string]interface{}{"transaction_type": "rent", "content_id": 7})
	if err == nil {
		t.Fatal("zero-price full series created an order")
	}
	if status, _, _ := ExtractServiceError(err); status != http.StatusBadRequest {
		t.Fatalf("unexpected error %v", err)
	}
}
