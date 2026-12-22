package billing

import (
	"encoding/json"
	"net/http"

	"adsserver-go/internal/repository"
	"adsserver-go/internal/tenant"
	"adsserver-go/pkg/money"
	"adsserver-go/pkg/response"
)

type BillingServer struct {
	repo *repository.PostgresRepository
}

func NewBillingServer(repo *repository.PostgresRepository) *BillingServer {
	return &BillingServer{repo: repo}
}

type DepositRequest struct {
	AdvertiserID   string  `json:"advertiser_id"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	IdempotencyKey string  `json:"idempotency_key"`
}

func (s *BillingServer) HandleDeposit(w http.ResponseWriter, r *http.Request) {
	tenantID := tenant.GetTenantID(r.Context())
	if tenantID == "" {
		response.Error(w, http.StatusForbidden, "Tenant context missing")
		return
	}

	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "Deposit amount must be positive")
		return
	}

	// 1. Get Wallet
	wallet, err := s.repo.GetWalletBalance(r.Context(), tenantID, req.AdvertiserID)
	if err != nil {
		// If wallet does not exist, create it
		wallet, err = s.repo.CreateWallet(r.Context(), tenantID, req.AdvertiserID, req.Currency)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to initialize wallet")
			return
		}
	}

	amountDec := money.FromFloat(req.Amount)
	desc := "Advertiser balance deposit"

	// 2. Perform safe transaction
	err = s.repo.ExecuteWalletTransaction(
		r.Context(),
		tenantID,
		wallet.ID,
		amountDec,
		"DEPOSIT",
		nil,
		&desc,
		&req.IdempotencyKey,
	)

	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"status":   "DEPOSITED",
		"wallet":   wallet.ID,
		"currency": wallet.Currency,
	})
}

func (s *BillingServer) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	tenantID := tenant.GetTenantID(r.Context())
	advertiserID := r.URL.Query().Get("advertiser_id")

	if advertiserID == "" {
		response.Error(w, http.StatusBadRequest, "Missing advertiser_id parameter")
		return
	}

	wallet, err := s.repo.GetWalletBalance(r.Context(), tenantID, advertiserID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Wallet not found")
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"wallet_id":  wallet.ID,
		"balance":    wallet.Balance.Display(),
		"currency":   wallet.Currency,
		"updated_at": wallet.UpdatedAt,
	})
}
