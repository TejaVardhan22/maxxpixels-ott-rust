package repository

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type commerceGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
}

// NewCommerceAdminGormRepository creates a GORM-backed CommerceAdminRepository.
func NewCommerceAdminGormRepository(db *gorm.DB, schema *SchemaHelper) repositories.CommerceAdminRepository {
	return &commerceGormRepo{db: db, schema: schema}
}

func (r *commerceGormRepo) HasActiveSubscription(ctx context.Context, userID int64) (bool, map[string]interface{}) {
	return hasActiveSubscriptionQuery(ctx, r.db, r.schema, userID)
}

func (r *commerceGormRepo) LookupActiveSubscription(ctx context.Context, userID int64) (map[string]interface{}, error) {
	return lookupActiveSubscription(ctx, r.db, r.schema, userID)
}

func (r *commerceGormRepo) ListActivePlans(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("plans").Where("COALESCE(is_active,true)=true").Order("id ASC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *commerceGormRepo) ListSubscriptionsForUser(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("subscriptions s").
		Select("s.*, COALESCE(p.name,'') as plan_name, COALESCE(p.price,0) as plan_price, COALESCE(p.currency,'INR') as plan_currency, COALESCE(p.billing_period,'') as billing_period").
		Joins("LEFT JOIN plans p ON p.id = s.plan_id").Order("s.id DESC").Limit(50)
	if userID > 0 {
		q = q.Where("s.user_id = ?", userID)
	}
	err := q.Scan(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *commerceGormRepo) ListPaymentsForUser(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("payments").
		Select("id,user_id,order_id,transaction_id,provider,provider_payment_id,provider_order_id,amount,currency,status,payment_method,refunded_amount,created_at,paid_at").
		Order("id DESC").Limit(100)
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	err := q.Scan(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

// tvodOffers resolves the same configured terms for the store, title detail and checkout.
func tvodOffers(db *gorm.DB) *gorm.DB {
	return db.Table("contents c").
		Select(`tp.id, c.id AS content_id, c.title AS content_title, c.slug, c.poster_url,
			COALESCE(c.landscape_image_url, c.backdrop_url, c.poster_url) AS landscape_image_url,
			c.description, c.content_type, c.original_language_code, c.duration_seconds,
			` + seriesPredicate("c") + ` AS catalog_is_series,
			(CASE WHEN c.rent_price = 0 AND ` + seriesPredicate("c") + ` THEN 0 ELSE COALESCE(NULLIF(c.rent_price, 0), tp.price) END)::double precision AS price,
			CASE WHEN c.rent_price = 0 AND ` + seriesPredicate("c") + ` THEN 0 ELSE COALESCE(NULLIF(c.validity_hours, 0), NULLIF(tp.validity_hours, 0), tp.rental_duration_hours) END AS validity_hours,
			COALESCE(NULLIF(tp.currency, ''), 'INR') AS currency, tp.purchase_type`).
		Joins(`LEFT JOIN LATERAL (
			SELECT p.id, p.price, p.validity_hours, (to_jsonb(p)->>'rental_duration_hours')::integer AS rental_duration_hours,
				p.currency, to_jsonb(p)->>'purchase_type' AS purchase_type
			FROM tvod_products p WHERE p.content_id = c.id AND COALESCE(p.is_active, true)
			ORDER BY p.id DESC LIMIT 1
		) tp ON true`).
		Where("UPPER(COALESCE(NULLIF(c.monetization, ''), c.access_type, '')) = 'TVOD'").
		Where("UPPER(c.status) = 'PUBLISHED'")
}

func configuredTVODOffer(db *gorm.DB, contentID int64) (map[string]interface{}, error) {
	var row map[string]interface{}
	err := tvodOffers(db).Where("c.id = ?", contentID).Take(&row).Error
	return NormalizeRow(row), err
}

func (r *commerceGormRepo) GetTVODOffer(ctx context.Context, contentID int64) (map[string]interface{}, error) {
	return configuredTVODOffer(r.db.WithContext(ctx), contentID)
}

// Prices for individual episodes are explicit, and the episode must belong to
// a published TVOD series. Never accept a client-supplied price or duration.
func (r *commerceGormRepo) GetEpisodeTVODOffer(ctx context.Context, contentID, episodeID int64) (map[string]interface{}, error) {
	var row map[string]interface{}
	err := r.db.WithContext(ctx).Table("episodes e").
		Select("e.rent_price::double precision AS price, e.validity_hours, e.title AS content_title, 'INR' AS currency").
		Joins("JOIN seasons s ON s.id = e.season_id").
		Joins("LEFT JOIN series sr ON sr.id = s.series_id").
		Joins("JOIN contents c ON c.id = COALESCE(sr.content_id, s.series_id)").
		Where("c.id = ? AND e.id = ? AND UPPER(c.status) = 'PUBLISHED'", contentID, episodeID).
		Where("UPPER(COALESCE(NULLIF(c.monetization, ''), c.access_type, '')) = 'TVOD'").
		Where("UPPER(COALESCE(NULLIF(to_jsonb(e)->>'status',''), 'PUBLISHED')) = 'PUBLISHED'").
		Where("e.rent_price >= 1 AND e.validity_hours > 0").
		Take(&row).Error
	return NormalizeRow(row), err
}

func (r *commerceGormRepo) GetActiveEpisodeTVODRental(ctx context.Context, userID, contentID, episodeID int64) (bool, *time.Time, error) {
	return findActiveTVODRental(r.db.WithContext(ctx), userID, contentID, episodeID)
}

func (r *commerceGormRepo) ListTVODProducts(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := tvodOffers(r.db.WithContext(ctx)).Order("c.id DESC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *commerceGormRepo) ListActiveUserTVODPurchases(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("content_purchases cp").
		Select("cp.*, COALESCE(c.title,'') as title, COALESCE(c.slug,'') as slug, COALESCE(c.poster_url,'') as poster_url, COALESCE(c.landscape_image_url, c.backdrop_url, c.poster_url, '') as landscape_image_url, COALESCE(c.description,'') as description, COALESCE(c.content_type,'MOVIE') as content_type, COALESCE(c.duration_seconds,0) as duration_seconds").
		Joins("LEFT JOIN contents c ON c.id = cp.content_id").
		Where("cp.user_id=? AND "+activeRentalCondition+" AND "+wholeRentalScope, userID).Order("cp.purchased_at DESC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *commerceGormRepo) GetActiveTVODRental(ctx context.Context, userID, contentID int64) (bool, *time.Time, error) {
	return findActiveTVODRental(r.db.WithContext(ctx), userID, contentID)
}

func (r *commerceGormRepo) GetContentByID(ctx context.Context, contentID int64) (map[string]interface{}, error) {
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table("contents").Where("id=?", contentID).Take(&row).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(row), nil
}

func (r *commerceGormRepo) GetActiveTVODProductByContent(ctx context.Context, contentID int64) (int64, int64) {
	var tvod struct {
		ID            int64
		ValidityHours int64
	}
	r.db.WithContext(ctx).Table("tvod_products").Select("id, COALESCE(validity_hours,0) as validity_hours").Where("content_id=? AND COALESCE(is_active,true)=true", contentID).Order("id DESC").Limit(1).Scan(&tvod)
	return tvod.ID, tvod.ValidityHours
}

func (r *commerceGormRepo) CreateContentPurchase(ctx context.Context, row map[string]interface{}) (int64, error) {
	clean := r.schema.FilterColumns("content_purchases", row)
	if len(clean) == 0 {
		return 0, fmt.Errorf("table columns unavailable")
	}
	if err := r.db.WithContext(ctx).Table("content_purchases").Create(clean).Error; err != nil {
		return 0, err
	}
	var id int64
	_ = r.db.WithContext(ctx).Table("content_purchases").Select("id").Where("user_id=? AND content_id=?", row["user_id"], row["content_id"]).Order("id DESC").Limit(1).Scan(&id).Error
	return id, nil
}

func (r *commerceGormRepo) GetPlanByID(ctx context.Context, planID int64) (map[string]interface{}, error) {
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table("plans").Where("id = ? AND COALESCE(is_active, true)", planID).Take(&row).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(row), nil
}

func (r *commerceGormRepo) HasUserUsedSingleUsePlan(ctx context.Context, userID, planID int64) bool {
	if userID <= 0 || planID <= 0 {
		return false
	}
	var cnt int64
	r.db.WithContext(ctx).Table("subscriptions").Where("user_id=? AND plan_id=?", userID, planID).Count(&cnt)
	var poCnt int64
	r.db.WithContext(ctx).Table("payment_orders").Where("user_id=? AND plan_id=? AND UPPER(COALESCE(status,'')) IN ('PAID','CAPTURED','SUCCESS')", userID, planID).Count(&poCnt)
	return cnt > 0 || poCnt > 0
}

func (r *commerceGormRepo) GetActiveCouponByCode(ctx context.Context, code string) (map[string]interface{}, error) {
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table("coupons").Where("UPPER(code)=? AND (is_active=true OR is_active IS NULL)", strings.ToUpper(strings.TrimSpace(code))).Take(&row).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(row), nil
}

func (r *commerceGormRepo) CountUserCouponRedemptions(ctx context.Context, userID int64, code string) int64 {
	var used int64
	r.db.WithContext(ctx).Table("payment_orders").Where("user_id=? AND UPPER(coupon_code)=? AND status='PAID'", userID, strings.ToUpper(code)).Count(&used)
	return used
}

func (r *commerceGormRepo) CreatePaymentOrder(ctx context.Context, row map[string]interface{}) (int64, error) {
	if err := r.db.WithContext(ctx).Table("payment_orders").Create(&row).Error; err != nil {
		return 0, err
	}
	var dbOrderID int64
	r.db.WithContext(ctx).Table("payment_orders").Select("id").Where("provider_order_id=? AND user_id=?", row["provider_order_id"], row["user_id"]).Order("id DESC").Limit(1).Scan(&dbOrderID)
	return dbOrderID, nil
}

func (r *commerceGormRepo) FindPaymentOrderByIdentifiers(ctx context.Context, ids []string) (map[string]interface{}, error) {
	for _, id := range ids {
		var row map[string]interface{}
		err := r.db.WithContext(ctx).Table("payment_orders").Where("order_id=? OR provider_order_id=? OR subscription_id=?", id, id, id).Take(&row).Error
		if err != nil {
			if n, e2 := strconv.ParseInt(id, 10, 64); e2 == nil {
				err = r.db.WithContext(ctx).Table("payment_orders").Where("id=?", n).Take(&row).Error
			}
		}
		if err == nil && row != nil {
			return NormalizeRow(row), nil
		}
	}
	return nil, fmt.Errorf("payment order not found")
}

func (r *commerceGormRepo) GetPaymentOrderByID(ctx context.Context, dbOrderID int64) (map[string]interface{}, error) {
	var ord map[string]interface{}
	if err := r.db.WithContext(ctx).Table("payment_orders").Where("id=?", dbOrderID).Take(&ord).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(ord), nil
}

func (r *commerceGormRepo) FulfillPaymentOrder(ctx context.Context, dbOrderID, userID int64, providerPaymentID, signature string, _ map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		txn := commerceGormRepo{db: tx, schema: r.schema}
		result, err = txn.fulfillPaymentOrder(ctx, dbOrderID, userID, providerPaymentID, signature)
		return err
	})
	return result, err
}

func (r *commerceGormRepo) fulfillPaymentOrder(ctx context.Context, dbOrderID, userID int64, providerPaymentID, signature string) (map[string]interface{}, error) {
	var order map[string]interface{}
	if err := r.db.WithContext(ctx).Table("payment_orders").Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND user_id = ?", dbOrderID, userID).Take(&order).Error; err != nil {
		return nil, err
	}
	n := NormalizeRow(order)
	if strings.ToUpper(fmt.Sprintf("%v", n["status"])) == "PAID" {
		return map[string]interface{}{"verified": true, "idempotent": true, "status": "SUCCESS", "orderId": dbOrderID}, nil
	}
	now := time.Now().UTC()
	providerOrderID := fmt.Sprintf("%v", n["providerOrderId"])
	if providerOrderID == "<nil>" || providerOrderID == "" {
		providerOrderID = fmt.Sprintf("%v", n["orderId"])
	}
	if providerOrderID == "<nil>" {
		providerOrderID = ""
	}
	currency := fmt.Sprintf("%v", n["currency"])
	if currency == "<nil>" || currency == "" {
		currency = "INR"
	}
	finalAmount := ToFloat64Any(n["finalAmount"])
	if finalAmount == 0 {
		finalAmount = ToFloat64Any(n["amount"])
	}
	provider := fmt.Sprintf("%v", n["provider"])
	if provider == "<nil>" {
		provider = "RAZORPAY"
	}
	orderType := fmt.Sprintf("%v", n["orderType"])
	if orderType == "<nil>" || orderType == "" {
		orderType = "SUBSCRIPTION"
	}
	planID := ToInt64(n["planId"])
	contentID := ToInt64(n["contentId"])
	episodeID := ToInt64(n["episodeId"])

	isSub := orderType == "SUBSCRIPTION" && planID > 0
	isRental := orderType == "TVOD" && contentID > 0
	if !isSub && !isRental {
		return nil, fmt.Errorf("payment order has no valid purchase target")
	}
	if err := r.db.WithContext(ctx).Table("users").Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id").Where("id = ?", userID).Take(&map[string]interface{}{}).Error; err != nil {
		return nil, err
	}

	couponCode, _ := n["couponCode"].(string)
	if couponCode != "" {
		if err := r.redeemPaymentCoupon(ctx, couponCode, userID, planID, ToFloat64Any(n["originalAmount"]), now); err != nil {
			return nil, err
		}
	}

	taxVal := math.Round((finalAmount*18.0/118.0)*100) / 100
	subID := StrVal(n, "subscriptionId")
	billingType := "DIRECT"
	if subID != "" {
		billingType = "AUTOPAY_INITIAL"
	}
	payRow := map[string]interface{}{
		"user_id": userID, "payment_id": providerPaymentID, "order_id": providerOrderID, "payment_order_id": dbOrderID,
		"provider": provider, "provider_order_id": providerOrderID, "transaction_id": providerPaymentID, "provider_payment_id": providerPaymentID,
		"provider_signature": NilIfEmpty(signature), "payment_method": "ONLINE", "amount": finalAmount, "tax_amount": taxVal,
		"currency": currency, "status": "SUCCESS", "created_at": now, "paid_at": now,
		"billing_type": billingType, "provider_subscription_id": NilIfEmpty(subID),
	}
	var paymentID int64
	if err := r.db.WithContext(ctx).Table("payments").Select("id").Where("provider_payment_id = ?", providerPaymentID).Limit(1).Scan(&paymentID).Error; err != nil {
		return nil, err
	}
	if paymentID > 0 {
		if err := r.db.WithContext(ctx).Table("payments").Where("id = ? AND (payment_order_id IS NULL OR payment_order_id = ?)", paymentID, dbOrderID).
			Updates(payRow); err.Error != nil || err.RowsAffected != 1 {
			return nil, fmt.Errorf("could not reconcile payment with its local order")
		}
	} else {
		if err := r.db.WithContext(ctx).Table("payments").Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).Create(&payRow).Error; err != nil {
			return nil, err
		}
		paymentID = ToInt64(payRow["id"])
		if paymentID <= 0 {
			return nil, fmt.Errorf("payment could not be recorded")
		}
	}

	var subResult map[string]interface{}
	var purchaseResult map[string]interface{}
	if isSub {
		var plan struct{ DurationDays int }
		if err := r.db.WithContext(ctx).Table("plans").Select("COALESCE(duration_days,30) as duration_days").Where("id=?", planID).Take(&plan).Error; err != nil {
			return nil, err
		}
		if plan.DurationDays <= 0 {
			plan.DurationDays = 30
		}
		endDate := now.Add(time.Duration(plan.DurationDays) * 24 * time.Hour)
		if err := r.db.WithContext(ctx).Table("subscriptions").Where("user_id=? AND UPPER(status)='ACTIVE'", userID).Updates(map[string]interface{}{"status": "SUPERSEDED", "updated_at": now}).Error; err != nil {
			return nil, err
		}
		subRow := map[string]interface{}{
			"user_id": userID, "plan_id": planID, "status": "ACTIVE",
			"auto_renew": subID != "", "created_at": now, "updated_at": now,
		}
		r.schema.SubWriteDates(subRow, now, endDate)
		r.schema.SubWriteRzpID(subRow, subID)
		if err := r.db.WithContext(ctx).Table("subscriptions").Create(&subRow).Error; err != nil {
			return nil, err
		}
		subResult = subRow
	} else {
		tvodID, legacyHours := r.GetActiveTVODProductByContent(ctx, contentID)
		hours := ToInt64(n["validityHours"])
		if hours <= 0 {
			hours = legacyHours
			if hours <= 0 {
				var content struct{ ValidityHours int64 }
				if err := r.db.WithContext(ctx).Table("contents").Select("COALESCE(validity_hours,0) AS validity_hours").Where("id = ?", contentID).Take(&content).Error; err != nil {
					return nil, err
				}
				hours = content.ValidityHours
			}
			if hours <= 0 {
				return nil, fmt.Errorf("rental duration is not configured for payment order %d", dbOrderID)
			}
		}
		expiresAt := now.Add(time.Duration(hours) * time.Hour)
		purch := map[string]interface{}{
			"user_id": userID, "content_id": contentID, "price": finalAmount, "purchase_type": "RENT",
			"amount_paid": finalAmount, "currency": currency, "payment_id": fmt.Sprintf("%d", paymentID),
			"status": "ACTIVE", "purchased_at": now, "expires_at": expiresAt, "valid_until": expiresAt,
		}
		if episodeID > 0 {
			purch["episode_id"] = episodeID
		} else if tvodID > 0 {
			purch["tvod_product_id"] = tvodID
		}
		if err := r.db.WithContext(ctx).Table("content_purchases").Create(&purch).Error; err != nil {
			return nil, err
		}
		purchaseResult = purch
	}

	var profCnt int64
	if err := r.db.WithContext(ctx).Table("profiles").Where("user_id = ?", userID).Count(&profCnt).Error; err != nil {
		return nil, err
	}
	if profCnt == 0 {
		var uName string
		if err := r.db.WithContext(ctx).Table("users").Select("COALESCE(NULLIF(full_name,''), email, 'Viewer')").Where("id = ?", userID).Scan(&uName).Error; err != nil {
			return nil, err
		}
		if strings.TrimSpace(uName) == "" {
			uName = "Viewer"
		}
		if err := r.db.WithContext(ctx).Exec("INSERT INTO profiles(user_id,name,is_kids,is_default,created_at,updated_at) VALUES (?,?,false,true,?,?)", userID, uName, now, now).Error; err != nil {
			return nil, err
		}
	}
	var totalRoleCnt int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM user_roles WHERE user_id = ?", userID).Scan(&totalRoleCnt).Error; err != nil {
		return nil, err
	}
	if totalRoleCnt == 0 {
		var roleID int64
		if err := r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID).Error; err != nil {
			return nil, err
		}
		if roleID > 0 {
			if err := r.db.WithContext(ctx).Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?) ON CONFLICT DO NOTHING", userID, roleID).Error; err != nil {
				return nil, err
			}
		}
	}

	if err := r.db.WithContext(ctx).Table("payment_orders").Where("id = ?", dbOrderID).
		Updates(map[string]interface{}{"status": "PAID", "updated_at": now}).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"verified": true, "status": 200, "paymentStatus": "SUCCESS", "success": true,
		"subscription_active": subResult != nil, "subscription": subResult,
		"purchase": purchaseResult, "paymentId": paymentID, "orderId": dbOrderID,
	}, nil
}

func (r *commerceGormRepo) redeemPaymentCoupon(ctx context.Context, code string, userID, planID int64, baseAmount float64, now time.Time) error {
	var row map[string]interface{}
	if err := r.db.WithContext(ctx).Table("coupons").Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("UPPER(code) = ? AND COALESCE(is_active, TRUE)", strings.ToUpper(code)).Take(&row).Error; err != nil {
		return err
	}
	limit, used := ToInt64(row["usage_limit"]), ToInt64(row["used_count"])
	perUser := ToInt64(row["usage_per_user"])
	if perUser <= 0 {
		perUser = 1
	}
	var redemptions int64
	if err := r.db.WithContext(ctx).Table("payment_orders").
		Where("user_id = ? AND UPPER(coupon_code) = ? AND status = 'PAID'", userID, strings.ToUpper(code)).Count(&redemptions).Error; err != nil {
		return err
	}
	applicablePlan := ToInt64(FirstNonNil(row["applicable_plan_id"], row["plan_id"]))
	minimum := ToFloat64Any(FirstNonNil(row["min_order_amount"], row["minimum_amount"]))
	validFrom, _ := row["valid_from"].(time.Time)
	validUntil, _ := row["valid_until"].(time.Time)
	if (limit > 0 && used >= limit) || redemptions >= perUser ||
		(applicablePlan > 0 && applicablePlan != planID) || baseAmount < minimum ||
		(!validFrom.IsZero() && now.Before(validFrom)) || (!validUntil.IsZero() && now.After(validUntil)) {
		return fmt.Errorf("coupon is no longer eligible for redemption")
	}
	return r.db.WithContext(ctx).Table("coupons").Where("id = ?", row["id"]).Update("used_count", used+1).Error
}

func (r *commerceGormRepo) UserExists(ctx context.Context, userID int64) bool {
	if r.db == nil {
		return true
	}
	if userID <= 0 {
		return false
	}
	var cnt int64
	r.db.WithContext(ctx).Table("users").Where("id = ?", userID).Count(&cnt)
	return cnt > 0
}

func (r *commerceGormRepo) IsProducerOnlyUser(ctx context.Context, userID int64) bool {
	if r.db == nil || userID <= 0 {
		return false
	}
	var roleNames []string
	_ = r.db.WithContext(ctx).Raw("SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = ?", userID).Scan(&roleNames).Error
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
		r.db.WithContext(ctx).Table("producer_profiles").Where("user_id = ?", userID).Count(&ppCnt)
		hasProducer = ppCnt > 0
	}
	return hasProducer && !hasRegularOrAdmin
}

func (r *commerceGormRepo) AdminListPlans(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("plans").Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
		if v, ok := rows[i]["isActive"]; ok {
			rows[i]["active"] = v
		}
		if v, ok := rows[i]["isAutopayEligible"]; ok {
			rows[i]["autopayEnabled"] = v
		}
		if v, ok := rows[i]["maxVideoQuality"]; ok && rows[i]["maxResolution"] == nil {
			rows[i]["maxResolution"] = v
		}
	}
	return rows, nil
}

func (r *commerceGormRepo) AdminCreatePlan(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	now := time.Now().UTC()
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = now
	}
	body["updated_at"] = now
	err := r.db.WithContext(ctx).Table("plans").Create(&body).Error
	return NormalizeRow(body), err
}

func (r *commerceGormRepo) AdminTogglePlanStatus(ctx context.Context, id int64) (bool, error) {
	var cur struct {
		IsActive bool `gorm:"column:is_active"`
	}
	if err := r.db.WithContext(ctx).Table("plans").Select("is_active").Where("id = ?", id).Scan(&cur).Error; err != nil {
		return false, err
	}
	next := !cur.IsActive
	if err := r.db.WithContext(ctx).Table("plans").Where("id = ?", id).Updates(map[string]interface{}{"is_active": next, "updated_at": time.Now().UTC()}).Error; err != nil {
		return false, err
	}
	return next, nil
}

func (r *commerceGormRepo) AdminUpdatePlan(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	body["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Table("plans").Where("id = ?", id).Updates(body).Error
}

func (r *commerceGormRepo) AdminDeletePlan(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("plans").Where("id = ?", id).Delete(nil).Error
}

func (r *commerceGormRepo) AdminGetPaymentAnalytics(ctx context.Context) (totalRevenue float64, activeSubs, txCount int64) {
	r.db.WithContext(ctx).Table("payments").Select("COALESCE(SUM(CASE WHEN UPPER(COALESCE(status,'')) IN ('SUCCESS','CAPTURED','PAID','COMPLETED') THEN COALESCE(amount,0) ELSE 0 END),0)").Scan(&totalRevenue)
	r.db.WithContext(ctx).Table("subscriptions").Where("UPPER(COALESCE(status,'')) IN ('ACTIVE','TRIALING','AUTHENTICATED')").Count(&activeSubs)
	r.db.WithContext(ctx).Table("payments").Count(&txCount)
	return totalRevenue, activeSubs, txCount
}

func (r *commerceGormRepo) AdminListPayments(ctx context.Context, search, billingType string) ([]map[string]interface{}, error) {
	const subscriptionID = `COALESCE(NULLIF(p.provider_subscription_id,''), NULLIF(po.subscription_id,''))`
	const paymentType = `COALESCE(NULLIF(p.billing_type,''), CASE
		WHEN NULLIF(po.subscription_id,'') IS NOT NULL THEN 'AUTOPAY_INITIAL'
		WHEN po.id IS NOT NULL THEN 'DIRECT'
		ELSE 'UNKNOWN' END)`
	rows := make([]map[string]interface{}, 0)
	q := r.db.WithContext(ctx).Table("payments p").
		Select(`p.id, p.user_id, p.order_id, p.transaction_id, p.provider, p.provider_payment_id, p.provider_order_id, p.amount, p.currency, p.status, p.payment_method, p.refunded_amount, p.created_at, p.paid_at, p.failure_reason,
			COALESCE(u.full_name,'') AS user_name, COALESCE(NULLIF(u.phone,''), u.phone_number, '') AS user_phone, COALESCE(u.email,'') AS user_email, ` +
			subscriptionID + ` AS provider_subscription_id, ` + paymentType + ` AS billing_type`).
		Joins("LEFT JOIN users u ON u.id = p.user_id").
		Joins("LEFT JOIN payment_orders po ON po.id = p.payment_order_id").
		Order("COALESCE(p.paid_at,p.created_at) DESC NULLS LAST, p.id DESC").Limit(200)
	if billingType != "" && billingType != "ALL" {
		q = q.Where(paymentType+" = ?", billingType)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("COALESCE(p.transaction_id,'') ILIKE ? OR COALESCE(p.provider_payment_id,'') ILIKE ? OR COALESCE(p.order_id,'') ILIKE ? OR COALESCE(u.full_name,'') ILIKE ? OR COALESCE(u.phone,'') ILIKE ? OR COALESCE(u.phone_number,'') ILIKE ? OR "+subscriptionID+" ILIKE ?", like, like, like, like, like, like, like)
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
		rows[i]["userName"] = rows[i]["user_name"]
		rows[i]["userPhone"] = rows[i]["user_phone"]
		rows[i]["userEmail"] = rows[i]["user_email"]
		rows[i]["billingType"] = rows[i]["billing_type"]
		rows[i]["providerSubscriptionId"] = rows[i]["provider_subscription_id"]
	}
	return rows, nil
}

const tvodProductionHouse = `COALESCE(NULLIF(BTRIM(c.production_name), ''),
	NULLIF(BTRIM(to_jsonb(pp)->>'studio_name'), ''), NULLIF(BTRIM(pp.company_name), ''),
	NULLIF(BTRIM(m.production_house), ''), '')`
const tvodProducerName = `COALESCE(NULLIF(BTRIM(pp.contact_person), ''), NULLIF(BTRIM(producer.full_name), ''),
	CASE WHEN pp.id IS NULL THEN NULLIF(BTRIM(m.production_house), '') END, '')`

func (r *commerceGormRepo) adminTVODPurchases(ctx context.Context, filter repositories.TVODPurchaseFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Table("content_purchases cp").
		Joins("LEFT JOIN contents c ON c.id = cp.content_id").
		Joins("LEFT JOIN episodes ep ON ep.id = (to_jsonb(cp)->>'episode_id')::bigint").
		Joins("LEFT JOIN users u ON u.id = cp.user_id").
		Joins("LEFT JOIN producer_profiles pp ON pp.id = c.producer_id").
		Joins("LEFT JOIN users producer ON producer.id = pp.user_id").
		Joins(`LEFT JOIN LATERAL (
			SELECT m.production_house FROM movies m
			WHERE m.content_id = c.id OR (m.content_id IS NULL AND m.id = c.id)
			ORDER BY (m.content_id IS NOT NULL) DESC, m.id DESC LIMIT 1
		) m ON true`)
	if search := filter.Search; search != "" {
		q = q.Where(`STRPOS(LOWER(COALESCE(c.title, '')), LOWER(?)) > 0
			OR STRPOS(LOWER(COALESCE(u.full_name, '')), LOWER(?)) > 0
			OR STRPOS(LOWER(COALESCE(u.email, '')), LOWER(?)) > 0
			OR cp.content_id::text = ? OR cp.user_id::text = ?`, search, search, search, search, search)
	}
	if filter.Title != "" {
		q = q.Where("STRPOS(LOWER(COALESCE(c.title, '')), LOWER(?)) > 0", filter.Title)
	}
	if filter.ProductionHouse != "" {
		q = q.Where("STRPOS(LOWER("+tvodProductionHouse+"), LOWER(?)) > 0", filter.ProductionHouse)
	}
	if filter.ProducerName != "" {
		q = q.Where("STRPOS(LOWER("+tvodProducerName+"), LOWER(?)) > 0", filter.ProducerName)
	}
	if !filter.From.IsZero() {
		q = q.Where("cp.purchased_at >= ?", filter.From)
	}
	if !filter.Before.IsZero() {
		q = q.Where("cp.purchased_at < ?", filter.Before)
	}
	return q
}

func selectAdminTVODPurchases(q *gorm.DB) *gorm.DB {
	return q.Select(`cp.id, cp.content_id, COALESCE(c.title,'') || CASE WHEN (to_jsonb(cp)->>'episode_id') IS NOT NULL
		THEN ' · Episode: ' || COALESCE(ep.title, to_jsonb(cp)->>'episode_id') ELSE '' END AS content_title, cp.user_id,
		COALESCE(u.full_name,'') AS user_name, COALESCE(u.email,'') AS user_email, cp.purchased_at,
		COALESCE(cp.expires_at, cp.valid_until) AS expires_at,
		COALESCE(cp.amount_paid, cp.price)::double precision AS amount_paid, COALESCE(cp.currency,'') AS currency,
		CASE WHEN UPPER(cp.status) = 'ACTIVE' AND COALESCE(cp.expires_at, cp.valid_until) <= NOW()
			THEN 'EXPIRED' ELSE COALESCE(cp.status,'') END AS status,
		` + tvodProductionHouse + ` AS production_house, ` + tvodProducerName + ` AS producer_name`).
		Order("cp.purchased_at DESC NULLS LAST, cp.id DESC")
}

func (r *commerceGormRepo) AdminListTVODPurchases(ctx context.Context, filter repositories.TVODPurchaseFilter, offset, limit int) ([]map[string]interface{}, int64, error) {
	q := r.adminTVODPurchases(ctx, filter)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := make([]map[string]interface{}, 0)
	err := selectAdminTVODPurchases(q).Offset(offset).Limit(limit).Scan(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, total, err
}

func (r *commerceGormRepo) VisitAdminTVODPurchases(ctx context.Context, filter repositories.TVODPurchaseFilter, visit func(repositories.TVODPurchaseExportRow) error) error {
	rows, err := selectAdminTVODPurchases(r.adminTVODPurchases(ctx, filter)).Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var entry repositories.TVODPurchaseExportRow
		if err := rows.Scan(&entry.ID, &entry.ContentID, &entry.ContentTitle, &entry.UserID, &entry.UserName,
			&entry.UserEmail, &entry.PurchasedAt, &entry.ExpiresAt, &entry.AmountPaid, &entry.Currency, &entry.Status,
			&entry.ProductionHouse, &entry.ProducerName); err != nil {
			return err
		}
		if err := visit(entry); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (r *commerceGormRepo) AdminGetPaymentByID(ctx context.Context, id int64) (map[string]interface{}, error) {
	var pay map[string]interface{}
	if err := r.db.WithContext(ctx).Table("payments").Where("id=?", id).Take(&pay).Error; err != nil {
		return nil, err
	}
	return NormalizeRow(pay), nil
}

func (r *commerceGormRepo) AdminMarkPaymentRefunded(ctx context.Context, id int64, paymentOrderID int64, reason string, now time.Time) error {
	r.db.WithContext(ctx).Exec("UPDATE payments SET refunded_amount = COALESCE(amount,0) WHERE id = ? AND (refunded_amount IS NULL OR refunded_amount = 0)", id)
	r.db.WithContext(ctx).Table("payments").Where("id = ?", id).Updates(map[string]interface{}{"status": "REFUNDED", "failure_reason": reason, "error_description": reason})
	if paymentOrderID > 0 {
		r.db.WithContext(ctx).Table("payment_orders").Where("id=?", paymentOrderID).Updates(map[string]interface{}{"status": "REFUNDED", "updated_at": now})
	}
	payIDStr := fmt.Sprintf("%d", id)
	r.db.WithContext(ctx).Table("subscriptions").Where("payment_id=?", payIDStr).Updates(map[string]interface{}{"status": "CANCELLED", "cancelled_at": now, "auto_renew": false, "updated_at": now})
	r.db.WithContext(ctx).Table("content_purchases").Where("payment_id=?", payIDStr).Updates(map[string]interface{}{"status": "REFUNDED"})
	return nil
}

func decorateCouponRow(row map[string]interface{}) map[string]interface{} {
	row = NormalizeRow(row)
	if v, ok := row["usageLimit"]; ok {
		row["maxUses"] = v
	}
	if v, ok := row["isActive"]; ok {
		row["active"] = v
	}
	return row
}

func (r *commerceGormRepo) AdminListCoupons(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("coupons").Order("id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i] = decorateCouponRow(rows[i])
	}
	return rows, nil
}

func (r *commerceGormRepo) AdminCreateCoupon(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	delete(body, "id")
	if _, ok := body["created_at"]; !ok {
		body["created_at"] = time.Now().UTC()
	}
	delete(body, "updated_at")
	err := r.db.WithContext(ctx).Table("coupons").Create(&body).Error
	return decorateCouponRow(body), err
}

func (r *commerceGormRepo) AdminUpdateCoupon(ctx context.Context, id int64, body map[string]interface{}) error {
	delete(body, "id")
	delete(body, "updated_at")
	return r.db.WithContext(ctx).Table("coupons").Where("id = ?", id).Updates(body).Error
}

func (r *commerceGormRepo) AdminDeleteCoupon(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Table("coupons").Where("id = ?", id).Delete(nil).Error
}

func (r *commerceGormRepo) EnsureWebhookEventsTable() {
	if r.db == nil {
		return
	}
	if !runtimeDDLAllowed() {
		checkRuntimeIndex(r.db, "idx_webhook_events_provider_event")
		return
	}
	_ = r.db.Exec(`CREATE TABLE IF NOT EXISTS webhook_events (
		id BIGSERIAL PRIMARY KEY,
		provider TEXT NOT NULL,
		event_id TEXT,
		event_type TEXT,
		payload TEXT,
		status TEXT,
		error TEXT,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`).Error
	_ = r.db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_webhook_events_provider_event ON webhook_events(provider, event_id) WHERE event_id IS NOT NULL AND event_id <> ''`).Error
	// Remove legacy placeholder description created by older admin portal builds.
	_ = r.db.Exec(`UPDATE plans SET description = NULL WHERE LOWER(COALESCE(description, '')) LIKE '%updated from admin portal%'`).Error
}

func (r *commerceGormRepo) ClaimWebhookEvent(ctx context.Context, provider, eventID, eventType string) (bool, error) {
	if r.db == nil {
		return false, fmt.Errorf("database unavailable")
	}
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO webhook_events(provider, event_id, event_type, payload, status, created_at)
		VALUES (?, ?, ?, '{}', 'received', NOW())
		ON CONFLICT (provider, event_id) WHERE event_id IS NOT NULL AND event_id <> ''
		DO UPDATE SET status = 'received', error = NULL, created_at = NOW()
		WHERE webhook_events.status = 'failed'
		   OR (webhook_events.status = 'received' AND webhook_events.created_at < NOW() - INTERVAL '5 minutes')
	`, provider, eventID, eventType)
	return result.RowsAffected == 1, result.Error
}

func (r *commerceGormRepo) UpdateWebhookStatus(provider, eventID, status, errMsg string) {
	if errMsg != "" {
		r.db.Exec("UPDATE webhook_events SET status=?, error=? WHERE provider=? AND event_id=?", status, errMsg, provider, eventID)
	} else {
		r.db.Exec("UPDATE webhook_events SET status=? WHERE provider=? AND event_id=?", status, provider, eventID)
	}
}

func (r *commerceGormRepo) UpsertRazorpayPayment(ctx context.Context, payment, order map[string]interface{}, status string, now time.Time) (isNewCaptured bool, userID, planID int64, amount float64, currency, providerPaymentID string, err error) {
	if payment == nil {
		return false, 0, 0, 0, "", "", nil
	}
	providerPaymentID = StrVal(payment, "id")
	providerOrderID := StrVal(payment, "order_id")
	if providerOrderID == "" && order != nil {
		providerOrderID = StrVal(order, "id")
	}
	amountPaise := Int64Val(payment, "amount")
	amount = float64(amountPaise) / 100.0
	currency = StrVal(payment, "currency")
	if currency == "" {
		currency = "INR"
	}
	method := strings.ToUpper(StrVal(payment, "method"))
	if card, ok := payment["card"].(map[string]interface{}); ok {
		network := strings.ToUpper(StrVal(card, "network"))
		if network != "" {
			method = "CARD " + network
		} else {
			method = "CARD"
		}
	}
	if bank, ok := payment["bank"].(string); ok && bank != "" && method == "NETBANKING" {
		method = "NETBANKING " + strings.ToUpper(bank)
	}
	if wallet, ok := payment["wallet"].(string); ok && wallet != "" && method == "WALLET" {
		method = "WALLET " + strings.ToUpper(wallet)
	}
	if providerPaymentID == "" || providerOrderID == "" || StrVal(payment, "subscription_id") != "" || StrVal(order, "subscription_id") != "" {
		return false, 0, 0, amount, currency, providerPaymentID, nil
	}
	if status == "CAPTURED" && (Int64Val(payment, "amount_refunded") > 0 ||
		(StrVal(payment, "status") != "" && !strings.EqualFold(StrVal(payment, "status"), "captured"))) {
		return false, 0, 0, amount, currency, providerPaymentID, nil
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var localOrder map[string]interface{}
		err := tx.Table("payment_orders").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("UPPER(provider) = 'RAZORPAY' AND COALESCE(subscription_id,'') = ''").
			Where("(provider_order_id = ? OR order_id = ?)", providerOrderID, providerOrderID).Take(&localOrder).Error
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		if err != nil {
			return err
		}
		userID, planID = ToInt64(localOrder["user_id"]), ToInt64(localOrder["plan_id"])
		localOrderID := ToInt64(localOrder["id"])
		if status == "CAPTURED" {
			amount := ToFloat64Any(localOrder["final_amount"])
			if amount == 0 {
				amount = ToFloat64Any(localOrder["amount"])
			}
			expected := max(100, int64(math.Round(amount*100)))
			if amountPaise != expected || !strings.EqualFold(currency, StrVal(localOrder, "currency")) {
				return fmt.Errorf("captured payment does not match local order")
			}
			if strings.EqualFold(StrVal(localOrder, "status"), "CREATED") {
				repo := commerceGormRepo{db: tx, schema: r.schema}
				_, err := repo.fulfillPaymentOrder(ctx, localOrderID, userID, providerPaymentID, "")
				isNewCaptured = err == nil
				return err
			}
		}
		var existing map[string]interface{}
		err = tx.Table("payments").Where("provider_payment_id = ?", providerPaymentID).
			Clauses(clause.Locking{Strength: "UPDATE"}).Order("id").Take(&existing).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}
		if existing != nil {
			if ToInt64(existing["user_id"]) != userID {
				return fmt.Errorf("direct payment belongs to another account")
			}
			if method == "" {
				return nil
			}
			return tx.Table("payments").Where("id = ?", existing["id"]).Update("payment_method", method).Error
		}
		if status != "FAILED" {
			return nil
		}
		if created := Int64Val(payment, "created_at"); created > 0 {
			now = time.Unix(created, 0).UTC()
		}
		row := map[string]interface{}{
			"provider": "RAZORPAY", "provider_payment_id": providerPaymentID, "provider_order_id": providerOrderID,
			"payment_id": providerPaymentID, "order_id": providerOrderID, "transaction_id": providerPaymentID,
			"amount": amount, "currency": currency, "status": status, "payment_method": method,
			"user_id": userID, "payment_order_id": localOrderID, "billing_type": "DIRECT",
			"created_at": now, "paid_at": nil,
		}
		return tx.Table("payments").Create(row).Error
	})
	return isNewCaptured && err == nil, userID, planID, amount, currency, providerPaymentID, err
}

func (r *commerceGormRepo) GetUserAndPlanForEmail(ctx context.Context, userID, planID int64) (string, string, string) {
	var u struct {
		Email    string
		FullName string
	}
	r.db.WithContext(ctx).Table("users").Select("email, COALESCE(full_name,'') as full_name").Where("id = ?", userID).Scan(&u)
	planName := "Subscription"
	if planID > 0 {
		r.db.WithContext(ctx).Table("plans").Select("COALESCE(name,'Subscription')").Where("id = ?", planID).Scan(&planName)
	}
	return u.Email, u.FullName, planName
}

func (r *commerceGormRepo) UpsertRazorpaySubscription(ctx context.Context, subEnt map[string]interface{}, status string, now time.Time) error {
	rzpSubID := StrVal(subEnt, "id")
	if rzpSubID == "" {
		return nil
	}
	// Lifecycle events stop auto-renewal. Access still follows the last paid period.
	end := r.schema.SubEndExpr("s")
	return r.db.WithContext(ctx).Table("subscriptions AS s").
		Where(r.razorpaySubscriptionIDExpr()+" = ? AND UPPER(COALESCE(s.status,'')) <> 'SUPERSEDED'", rzpSubID).
		Updates(map[string]interface{}{
			"auto_renew": false,
			"status":     gorm.Expr("CASE WHEN "+end+" > ? THEN s.status ELSE ? END", now, status),
			"updated_at": now,
		}).Error
}

func (r *commerceGormRepo) RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string) {
	recordNotificationHistoryRow(ctx, r.db, channel, target, title, body, status, response)
}
