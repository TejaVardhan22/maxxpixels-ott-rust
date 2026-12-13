package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *commerceGormRepo) razorpaySubscriptionIDExpr() string {
	var columns []string
	schema := r.schema.TableColumns("subscriptions")
	for _, column := range []string{"razorpay_subscription_id", "razorpay_sub_id", "payment_gateway_sub_id"} {
		if schema[column] {
			columns = append(columns, "NULLIF(s."+column+",'')")
		}
	}
	if len(columns) == 0 {
		return "''"
	}
	return "COALESCE(" + strings.Join(append(columns, "''"), ",") + ")"
}

func (r *commerceGormRepo) ListRazorpaySubscriptionTargets(ctx context.Context, afterID int64, subscriptionID string, limit int) ([]repositories.RazorpaySubscriptionTarget, error) {
	var targets []repositories.RazorpaySubscriptionTarget
	q := r.db.WithContext(ctx).Table("payment_orders po").Select("po.id, po.subscription_id").
		Where("po.id > ? AND UPPER(po.provider) = 'RAZORPAY' AND po.subscription_id LIKE 'sub_%'", afterID)
	if subscriptionID != "" {
		q = q.Where("po.subscription_id = ?", subscriptionID)
	} else {
		q = q.Where("po.created_at >= NOW() - INTERVAL '7 days' OR EXISTS (SELECT 1 FROM subscriptions s WHERE " +
			r.razorpaySubscriptionIDExpr() + " = po.subscription_id AND (s.auto_renew IS TRUE OR " + r.schema.SubEndExpr("s") + " >= NOW() - INTERVAL '30 days'))")
	}
	err := q.Order("po.id").Limit(limit).Scan(&targets).Error
	return targets, err
}

// ApplyRazorpaySubscriptionCharge records a confirmed charge and advances its paid-through date in one transaction.
func (r *commerceGormRepo) ApplyRazorpaySubscriptionCharge(ctx context.Context, charge repositories.RazorpaySubscriptionCharge) (repositories.RazorpayChargeResult, error) {
	var result repositories.RazorpayChargeResult
	if !strings.HasPrefix(charge.SubscriptionID, "sub_") || !strings.HasPrefix(charge.PaymentID, "pay_") || charge.AmountPaise <= 0 || charge.Currency == "" || charge.PaidAt.IsZero() {
		return result, errors.New("invalid Razorpay subscription charge")
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order map[string]interface{}
		orderErr := tx.Table("payment_orders").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("subscription_id = ? AND UPPER(provider) = 'RAZORPAY'", charge.SubscriptionID).Order("id").Take(&order).Error
		if orderErr != nil && !errors.Is(orderErr, gorm.ErrRecordNotFound) {
			return orderErr
		}
		orderID, userID := ToInt64(order["id"]), ToInt64(order["user_id"])
		currency := StrVal(order, "currency")
		createdSubscription := false
		if orderID > 0 && !charge.Failed && strings.EqualFold(StrVal(order, "status"), "CREATED") {
			if !charge.Initial || charge.PeriodEnd.IsZero() {
				return errors.New("initial Razorpay subscription charge must be reconciled first")
			}
			amount := ToFloat64Any(order["final_amount"])
			if amount == 0 {
				amount = ToFloat64Any(order["amount"])
			}
			expected := max(100, int64(math.Round(amount*100)))
			if charge.AmountPaise != expected || !strings.EqualFold(currency, charge.Currency) {
				return errors.New("initial Razorpay charge does not match its checkout order")
			}
			txn := commerceGormRepo{db: tx, schema: r.schema}
			if _, err := txn.fulfillPaymentOrder(ctx, orderID, userID, charge.PaymentID, ""); err != nil {
				return err
			}
			createdSubscription, result.Recorded = true, true
		}

		var sub struct {
			ID, UserID, PlanID int64
			Status             string
			PeriodEnd          *time.Time
		}
		err := tx.Table("subscriptions s").Select("s.id, s.user_id, s.plan_id, s.status, "+r.schema.SubEndExpr("s")+" AS period_end").
			Where(r.razorpaySubscriptionIDExpr()+" = ?", charge.SubscriptionID).Clauses(clause.Locking{Strength: "UPDATE"}).Order("s.id DESC").Take(&sub).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if orderID == 0 && sub.ID == 0 {
			return nil // The mandate belongs to another integration on this Razorpay account.
		}
		if userID == 0 {
			userID = sub.UserID
			if err := tx.Table("plans").Select("currency").Where("id = ?", sub.PlanID).Scan(&currency).Error; err != nil {
				return err
			}
		}
		if (sub.ID > 0 && sub.UserID != userID) || !strings.EqualFold(charge.Currency, currency) {
			return errors.New("Razorpay subscription charge does not match its local mandate")
		}
		planID := sub.PlanID
		if planID == 0 {
			planID = ToInt64(order["plan_id"])
		}
		result.UserID, result.PlanID = userID, planID

		var payment map[string]interface{}
		err = tx.Table("payments").Where("provider_payment_id = ? OR (provider_payment_id IS NULL AND payment_id = ?)", charge.PaymentID, charge.PaymentID).
			Clauses(clause.Locking{Strength: "UPDATE"}).Order("id").Take(&payment).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if ToInt64(payment["id"]) > 0 && (ToInt64(payment["user_id"]) != userID ||
			(StrVal(payment, "provider_subscription_id") != "" && StrVal(payment, "provider_subscription_id") != charge.SubscriptionID)) {
			return errors.New("Razorpay payment already belongs to another account or mandate")
		}
		billingType := "AUTOPAY_RENEWAL"
		if charge.Initial || (orderID > 0 && ToInt64(payment["payment_order_id"]) == orderID) {
			billingType = "AUTOPAY_INITIAL"
		}
		row := map[string]interface{}{
			"provider_subscription_id": charge.SubscriptionID, "billing_type": billingType,
			"provider_payment_id": charge.PaymentID, "payment_id": charge.PaymentID, "transaction_id": charge.PaymentID,
		}
		if !charge.Failed {
			row["paid_at"] = charge.PaidAt
		}
		if charge.OrderID != "" {
			row["order_id"], row["provider_order_id"] = charge.OrderID, charge.OrderID
		}
		if charge.Method != "" {
			row["payment_method"] = strings.ToUpper(charge.Method)
		}
		amount := float64(charge.AmountPaise) / 100
		chargeOrderKey := "razorpay_charge_" + charge.PaymentID
		if payment == nil {
			localOrderID := orderID
			if !charge.Initial || localOrderID == 0 {
				// Give each renewal its own order so refunds and retries cannot change the checkout order.
				// Keep the provider order/subscription IDs on the payment so this order isn't selected as a checkout.
				status := "PAID"
				if charge.Failed {
					status = "FAILED"
				}
				chargeOrder := map[string]interface{}{
					"order_id": chargeOrderKey, "user_id": userID, "plan_id": planID,
					"order_type": "SUBSCRIPTION", "provider": "RAZORPAY", "status": status,
					"amount": amount, "original_amount": amount, "final_amount": amount, "discount_amount": 0,
					"currency": charge.Currency, "created_at": charge.PaidAt, "updated_at": charge.PaidAt,
				}
				if err := tx.Table("payment_orders").Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).Create(&chargeOrder).Error; err != nil {
					return fmt.Errorf("create local Razorpay charge order: %w", err)
				}
				localOrderID = ToInt64(chargeOrder["id"])
				if localOrderID <= 0 {
					return errors.New("Razorpay charge order is missing its local ID")
				}
			}
			row["user_id"], row["provider"] = userID, "RAZORPAY"
			row["payment_order_id"] = localOrderID
			row["amount"], row["currency"], row["status"] = amount, charge.Currency, "CAPTURED"
			row["created_at"] = charge.PaidAt
			if charge.Failed {
				row["status"], row["paid_at"] = "FAILED", nil
			}
			if err := tx.Table("payments").Create(row).Error; err != nil {
				return err
			}
			result.Recorded = true
		} else {
			if charge.Failed {
				return nil
			}
			switch strings.ToUpper(StrVal(payment, "status")) {
			case "REFUNDED":
				charge.PeriodEnd = time.Time{}
			case "CAPTURED", "PAID", "SUCCESS", "COMPLETED":
			default:
				row["amount"], row["currency"], row["status"] = amount, charge.Currency, "CAPTURED"
				result.Recorded = true
				if localOrderID := ToInt64(payment["payment_order_id"]); localOrderID > 0 {
					if err := tx.Table("payment_orders").Where("id = ? AND order_id = ? AND status = 'FAILED'", localOrderID, chargeOrderKey).
						Updates(map[string]interface{}{"status": "PAID", "updated_at": time.Now().UTC()}).Error; err != nil {
						return err
					}
				}
			}
			// Repeated invoice scans should only write fields that changed.
			for key, value := range row {
				if old, ok := payment[key].(time.Time); ok {
					if updated, ok := value.(time.Time); ok && updated.Equal(old) {
						delete(row, key)
					}
				} else if payment[key] == value {
					delete(row, key)
				}
			}
			if len(row) > 0 {
				if err := tx.Table("payments").Where("id = ?", payment["id"]).Updates(row).Error; err != nil {
					return err
				}
			}
		}
		if charge.Failed || sub.ID == 0 || charge.PeriodEnd.IsZero() || (!createdSubscription && sub.PeriodEnd != nil && !charge.PeriodEnd.After(*sub.PeriodEnd)) {
			return nil
		}
		switch strings.ToUpper(sub.Status) {
		case "CANCELLED", "SUPERSEDED":
			return nil
		}
		updates := map[string]interface{}{"updated_at": time.Now().UTC()}
		if charge.PeriodEnd.After(time.Now()) {
			updates["status"] = "ACTIVE"
		} else {
			updates["status"] = "EXPIRED"
		}
		schema := r.schema.SubSchema()
		if schema.HasEndDate {
			updates["end_date"] = charge.PeriodEnd
		}
		if schema.HasCurrentEndAt {
			updates["current_end_at"] = charge.PeriodEnd
		}
		return tx.Table("subscriptions").Where("id = ?", sub.ID).Updates(updates).Error
	})
	if err != nil {
		return repositories.RazorpayChargeResult{}, fmt.Errorf("apply Razorpay charge: %w", err)
	}
	return result, nil
}
