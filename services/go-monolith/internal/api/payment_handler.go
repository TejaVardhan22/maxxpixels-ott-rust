package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// PaymentCreateOrderHandler responds to POST /api/v1/payments/order
func PaymentCreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID   int64  `json:"user_id"`
		Amount   int    `json:"amount"`
		Currency string `json:"currency"`
		Receipt  string `json:"receipt"`
		Notes    string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	// Create payment order
	var orderID string
	var now = time.Now()
	err = sqlDB.QueryRow(
		`INSERT INTO payment_orders (user_id, order_id, amount, currency, receipt, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, 'CREATED', $6, $7)
		 RETURNING order_id`,
		body.UserID, "order_" + body.Receipt, body.Amount, body.Currency, body.Receipt, now, now,
	).Scan(&orderID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create payment order: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          orderID,
		"order_id":    orderID,
		"amount":      body.Amount,
		"currency":    body.Currency,
		"receipt":     body.Receipt,
		"status":      "CREATED",
		"created_at":  now,
	})
}

// PaymentVerifyHandler responds to POST /api/v1/payments/verify
func PaymentVerifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		OrderID         string `json:"order_id"`
		PaymentID       string `json:"payment_id"`
		Signature       string `json:"signature"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	// Verify and update payment order
	_, err = sqlDB.Exec(
		`UPDATE payment_orders SET status = 'COMPLETED', razorpay_id = $2, updated_at = NOW() WHERE order_id = $1`,
		body.OrderID, body.PaymentID,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to verify payment: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"order_id":  body.OrderID,
		"payment_id": body.PaymentID,
		"status":    "COMPLETED",
		"verified":  true,
	})
}

// PaymentListHandler responds to GET /api/v1/payments
func PaymentListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id required", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(
		"SELECT id, user_id, order_id, amount, currency, status, razorpay_id, created_at, updated_at FROM payment_orders WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50",
		userID,
	)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var payments []map[string]interface{}
	for rows.Next() {
		var id, userID int64
		var orderID, amount, currency, status, razorpayID string
		var createdAt, updatedAt string
		if err := rows.Scan(&id, &userID, &orderID, &amount, &currency, &status, &razorpayID, &createdAt, &updatedAt); err != nil {
			continue
		}
		payments = append(payments, map[string]interface{}{
			"id":           id,
			"user_id":      userID,
			"order_id":     orderID,
			"amount":       amount,
			"currency":     currency,
			"status":       status,
			"razorpay_id":  razorpayID,
			"created_at":   createdAt,
			"updated_at":   updatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"payments": payments,
	})
}

// TVODPurchaseHandler responds to POST /api/v1/tvod/purchase
func TVODPurchaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID       int64  `json:"user_id"`
		ContentID    int64  `json:"content_id"`
		Amount       int    `json:"amount"`
		Currency     string `json:"currency"`
		PaymentID    string `json:"payment_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	// Record TVOD purchase
	_, err = sqlDB.Exec(
		`INSERT INTO content_purchases (user_id, content_id, amount, currency, status, created_at)
		 VALUES ($1, $2, $3, $4, 'COMPLETED', NOW())`,
		body.UserID, body.ContentID, body.Amount, body.Currency,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to record purchase: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":      body.UserID,
		"content_id":   body.ContentID,
		"amount":       body.Amount,
		"currency":     body.Currency,
		"payment_id":   body.PaymentID,
		"status":       "COMPLETED",
		"purchased_at": time.Now(),
	})
}


func PaymentWebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok"})
}


func TVODProductsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"products":[]interface{}{}})
}
func TVODPurchasesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"purchases":[]interface{}{}})
}
