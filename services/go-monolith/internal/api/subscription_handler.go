package api

import (
	"strings"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// SubscriptionListHandler responds to GET /api/v1/subscriptions
func SubscriptionListHandler(w http.ResponseWriter, r *http.Request) {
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
		`SELECT s.id, s.user_id, s.plan_id, COALESCE(s.status,''), COALESCE(s.razorpay_sub_id,''), s.current_start_at, s.current_end_at, s.created_at, s.updated_at,
		        COALESCE(p.name,''), COALESCE(p.price,0), COALESCE(p.currency,'INR'), COALESCE(p.billing_period,'')
		 FROM subscriptions s JOIN plans p ON s.plan_id = p.id WHERE s.user_id = $1 ORDER BY s.created_at DESC`,
		userID,
	)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	subs := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, uid, planID int64
		var status, razorpaySubID string
		var currentStartAt, currentEndAt, createdAt, updatedAt sql.NullTime
		var planName, planCurrency, planBillingPeriod string
		var planPrice float64
		if err := rows.Scan(&id, &uid, &planID, &status, &razorpaySubID, &currentStartAt, &currentEndAt, &createdAt, &updatedAt, &planName, &planPrice, &planCurrency, &planBillingPeriod); err != nil {
			continue
		}
		subs = append(subs, map[string]interface{}{
			"id": id, "user_id": uid, "plan_id": planID, "status": status, "razorpay_sub_id": razorpaySubID,
			"current_start_at": currentStartAt.Time, "current_end_at": currentEndAt.Time, "created_at": createdAt.Time, "updated_at": updatedAt.Time,
			"plan_name": planName, "plan_price": planPrice, "plan_currency": planCurrency, "plan_billing_period": planBillingPeriod,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"subscriptions": subs,
	})
}

// SubscriptionCreateHandler responds to POST /api/v1/subscriptions
func SubscriptionCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		UserID    int64  `json:"user_id"`
		PlanID    int64  `json:"plan_id"`
		PaymentMethod string `json:"payment_method"`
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

	// Get plan details
	var planPrice int
	var planCycle string
	err = sqlDB.QueryRow("SELECT price_in_paise, billing_cycle FROM plans WHERE id = $1 AND is_active = true", body.PlanID).Scan(&planPrice, &planCycle)
	if err != nil {
		http.Error(w, "plan not found or inactive", 404)
		return
	}

	// Create subscription
	var subID int64
	var now = time.Now()
	var endAt time.Time
	switch planCycle {
	case "monthly":
		endAt = now.AddDate(0, 1, 0)
	case "quarterly":
		endAt = now.AddDate(0, 3, 0)
	case "yearly":
		endAt = now.AddDate(1, 0, 0)
	default:
		endAt = now.AddDate(0, 1, 0)
	}

	err = sqlDB.QueryRow(
		`INSERT INTO subscriptions (user_id, plan_id, status, razorpay_sub_id, current_start_at, current_end_at, created_at, updated_at)
		 VALUES ($1, $2, 'ACTIVE', $3, $4, $5, $6, $7)
		 RETURNING id`,
		body.UserID, body.PlanID, "rzp_sub_" + body.PaymentMethod, now, endAt, now, now,
	).Scan(&subID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create subscription: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":                subID,
		"user_id":           body.UserID,
		"plan_id":           body.PlanID,
		"status":            "ACTIVE",
		"razorpay_sub_id":   "rzp_sub_" + body.PaymentMethod,
		"current_start_at":  now,
		"current_end_at":    endAt,
		"price_in_paise":    planPrice,
		"billing_cycle":     planCycle,
	})
}

// SubscriptionCancelHandler responds to POST /api/v1/subscriptions/:id/cancel
func SubscriptionCancelHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	idStr := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	if idStr == "cancel" {
		// /subscriptions/:id/cancel
		p := strings.Trim(r.URL.Path, "/")
		parts := strings.Split(p, "/")
		for i, part := range parts { if part == "cancel" && i > 0 { idStr = parts[i-1] } }
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid subscription id", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	_, err = sqlDB.Exec(
		"UPDATE subscriptions SET status = 'CANCELLED', updated_at = NOW() WHERE id = $1",
		id,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to cancel subscription: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "CANCELLED",
	})
}

// SubscriptionPlansHandler responds to GET /api/v1/subscription-plans
func SubscriptionPlansHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query(`SELECT id, code, name, COALESCE(description,''), billing_period, COALESCE(duration_days,30), price, COALESCE(currency,'INR'),
		COALESCE(max_concurrent_streams,2), COALESCE(max_devices,4), COALESCE(max_resolution,'FHD_1080P'),
		COALESCE(downloads_enabled,true), COALESCE(is_active,true), COALESCE(is_autopay_eligible,false), COALESCE(razorpay_plan_id,'')
		FROM plans WHERE is_active = true ORDER BY id`)
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	plans := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var code, name, description, billingPeriod, currency, maxResolution, razorpayPlanID string
		var durationDays, maxStreams, maxDevices int
		var price float64
		var downloadsEnabled, isActive, isAutopayEligible bool
		if err := rows.Scan(&id, &code, &name, &description, &billingPeriod, &durationDays, &price, &currency, &maxStreams, &maxDevices, &maxResolution, &downloadsEnabled, &isActive, &isAutopayEligible, &razorpayPlanID); err != nil {
			continue
		}
		plans = append(plans, map[string]interface{}{
			"id": id, "code": code, "name": name, "description": description,
			"billing_period": billingPeriod, "duration_days": durationDays, "price": price, "currency": currency,
			"max_concurrent_streams": maxStreams, "max_devices": maxDevices, "max_resolution": maxResolution,
			"downloads_enabled": downloadsEnabled, "is_active": isActive, "is_autopay_eligible": isAutopayEligible, "razorpay_plan_id": razorpayPlanID,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"plans": plans,
	})
}


func SubscriptionItemHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/cancel") { SubscriptionCancelHandler(w,r); return }
	SubscriptionCreateHandler(w,r)
}
