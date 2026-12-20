package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
	"gorm.io/gorm"
)

type producerGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
	keys   *fieldcrypto.Ring
}

// NewProducerAdminGormRepository creates a GORM-backed ProducerAdminRepository.
func NewProducerAdminGormRepository(db *gorm.DB, schema *SchemaHelper, keys *fieldcrypto.Ring) repositories.ProducerAdminRepository {
	return &producerGormRepo{db: db, schema: schema, keys: keys}
}

func (r *producerGormRepo) ListProducers(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	if err := r.db.WithContext(ctx).Table("producer_profiles pp").
		Select("pp.*, COALESCE(NULLIF(pp.email,''), u.email, '') as resolved_email, COALESCE(NULLIF(pp.phone,''), NULLIF(u.phone,''), u.phone_number, '') as resolved_phone").
		Joins("LEFT JOIN users u ON u.id = pp.user_id").
		Order("pp.id DESC").Limit(200).Scan(&rows).Error; err != nil {
		return nil, err
	}
	seenUserIDs := map[int64]bool{}
	for i, row := range rows {
		n := NormalizeRow(row)
		if uid := ToInt64(n["userId"]); uid > 0 {
			seenUserIDs[uid] = true
		}
		if s, _ := n["email"].(string); strings.TrimSpace(s) == "" {
			if re, _ := n["resolvedEmail"].(string); strings.TrimSpace(re) != "" {
				n["email"] = re
			}
		}
		if s, _ := n["phone"].(string); strings.TrimSpace(s) == "" {
			if rp, _ := n["resolvedPhone"].(string); strings.TrimSpace(rp) != "" {
				n["phone"] = rp
			}
		}
		delete(n, "resolvedEmail")
		delete(n, "resolvedPhone")
		if s, _ := n["studioName"].(string); strings.TrimSpace(s) == "" {
			if cn, _ := n["companyName"].(string); strings.TrimSpace(cn) != "" {
				n["studioName"] = cn
			}
		}
		if s, _ := n["producerName"].(string); strings.TrimSpace(s) == "" {
			if cp, _ := n["contactPerson"].(string); strings.TrimSpace(cp) != "" {
				n["producerName"] = cp
			}
		}
		if s, _ := n["contactEmail"].(string); strings.TrimSpace(s) == "" {
			if em, _ := n["email"].(string); strings.TrimSpace(em) != "" {
				n["contactEmail"] = em
			}
		}
		if s, _ := n["contactPhone"].(string); strings.TrimSpace(s) == "" {
			if ph, _ := n["phone"].(string); strings.TrimSpace(ph) != "" {
				n["contactPhone"] = ph
			}
		}
		rows[i] = redactKYC(n, false)
	}

	extraUsers := make([]map[string]interface{}, 0)
	_ = r.db.WithContext(ctx).Raw(`
		SELECT u.id as user_id, COALESCE(u.full_name,'') as full_name, COALESCE(u.email,'') as email, COALESCE(NULLIF(u.phone,''), u.phone_number, '') as phone
		FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE UPPER(r.name) IN ('ROLE_PRODUCER','PRODUCER')
		ORDER BY u.id DESC LIMIT 200
	`).Scan(&extraUsers).Error
	for _, u := range extraUsers {
		uid := ToInt64(u["user_id"])
		if uid <= 0 || seenUserIDs[uid] {
			continue
		}
		name, _ := u["full_name"].(string)
		email, _ := u["email"].(string)
		phone, _ := u["phone"].(string)
		label := strings.TrimSpace(name)
		if label == "" {
			label = strings.TrimSpace(email)
		}
		if label == "" {
			continue
		}
		rows = append(rows, map[string]interface{}{
			"id": uid, "userId": uid, "studioName": label, "companyName": label,
			"producerName": label, "name": label, "contactPerson": label,
			"email": email, "contactEmail": email, "phone": phone, "contactPhone": phone,
			"status": "APPROVED",
		})
	}
	return rows, nil
}

func (r *producerGormRepo) GetProducerByID(ctx context.Context, id int64) (map[string]interface{}, error) {
	row := map[string]interface{}{}
	if err := r.db.WithContext(ctx).Table("producer_profiles").Where("id = ?", id).Take(&row).Error; err != nil {
		uRow := map[string]interface{}{}
		if uErr := r.producerUser(ctx, id).Select("id, full_name, email, COALESCE(NULLIF(phone,''), phone_number) AS phone, created_at").Take(&uRow).Error; uErr != nil {
			return nil, fmt.Errorf("not found")
		}
		row = map[string]interface{}{
			"id": id, "user_id": id,
			"company_name": uRow["full_name"], "studio_name": uRow["full_name"],
			"contact_person": uRow["full_name"], "email": uRow["email"], "phone": uRow["phone"],
			"status": "APPROVED", "kyc_status": "PENDING", "revenue_share_percent": 70,
			"created_at": uRow["created_at"],
		}
	}
	row = NormalizeRow(row)
	if s, _ := row["studioName"].(string); strings.TrimSpace(s) == "" {
		if cn, _ := row["companyName"].(string); strings.TrimSpace(cn) != "" {
			row["studioName"] = cn
		}
	}
	if s, _ := row["producerName"].(string); strings.TrimSpace(s) == "" {
		if cp, _ := row["contactPerson"].(string); strings.TrimSpace(cp) != "" {
			row["producerName"] = cp
		}
	}
	if s, _ := row["contactEmail"].(string); strings.TrimSpace(s) == "" {
		if em, _ := row["email"].(string); strings.TrimSpace(em) != "" {
			row["contactEmail"] = em
		}
	}
	if s, _ := row["contactPhone"].(string); strings.TrimSpace(s) == "" {
		if ph, _ := row["phone"].(string); strings.TrimSpace(ph) != "" {
			row["contactPhone"] = ph
		}
	}
	var contentCount int64
	r.db.WithContext(ctx).Table("contents").Where("producer_id = ?", id).Count(&contentCount)
	row["contentCount"] = contentCount
	return redactKYC(row, true), nil
}

func (r *producerGormRepo) producerUser(ctx context.Context, id int64) *gorm.DB {
	return r.db.WithContext(ctx).Table("users").Where("id = ?", id).Where(`EXISTS (
		SELECT 1 FROM user_roles ur JOIN roles role ON role.id = ur.role_id
		WHERE ur.user_id = users.id AND UPPER(role.name) IN ('ROLE_PRODUCER','PRODUCER'))`)
}

func (r *producerGormRepo) ListProducerContent(ctx context.Context, producerID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("contents").Where("producer_id = ?", producerID).Order("id DESC").Limit(200).Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *producerGormRepo) UpdateProducerStatus(ctx context.Context, id int64, status string, now time.Time) error {
	return r.UpdateProducerStatusWithReason(ctx, id, status, "", now)
}

func (r *producerGormRepo) UpdateProducerStatusWithReason(ctx context.Context, id int64, status, reason string, now time.Time) error {
	upd := map[string]interface{}{"status": status, "updated_at": now}
	if strings.TrimSpace(reason) != "" {
		upd["rejection_reason"] = reason
		upd["notes"] = reason
	}
	clean := r.schema.FilterColumns("producer_profiles", upd)
	return r.db.WithContext(ctx).Table("producer_profiles").Where("id = ?", id).Updates(clean).Error
}

func (r *producerGormRepo) ListContentSubmissions(ctx context.Context, status string) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	// Public submissions contain their own production name and contact details;
	// they need not belong to an existing producer profile.
	q := r.db.WithContext(ctx).Table("producer_submissions ps").
		Select("ps.*, COALESCE(ps.production_name, '') AS studio_name").
		Order("ps.id DESC").Limit(200)
	if s := strings.ToUpper(strings.TrimSpace(status)); s != "" && s != "ALL" {
		q = q.Where("UPPER(COALESCE(ps.status,'')) = ?", s)
	}
	err := q.Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list producer submissions: %w", err)
	}
	for i := range rows {
		rows[i] = redactKYC(NormalizeRow(rows[i]), false)
	}
	return rows, nil
}

func (r *producerGormRepo) CountPendingSubmissions(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("producer_submissions").Where("UPPER(COALESCE(status,'')) IN ?", []string{"SUBMITTED", "KYC_SUBMITTED"}).Count(&count).Error
	return count, err
}

func (r *producerGormRepo) ReviewContentSubmission(ctx context.Context, id int64, approve bool, reason string, now time.Time) error {
	status := "APPROVED"
	if !approve {
		status = "REJECTED"
	}
	upd := map[string]interface{}{"status": status, "updated_at": now, "reviewed_at": now}
	if strings.TrimSpace(reason) != "" {
		upd["rejection_reason"] = reason
		upd["review_notes"] = reason
		upd["admin_review_notes"] = reason
	}
	clean := r.schema.FilterColumns("producer_submissions", upd)
	return r.db.WithContext(ctx).Table("producer_submissions").Where("id = ?", id).Updates(clean).Error
}

func (r *producerGormRepo) ResetProducerPassword(ctx context.Context, id int64, passwordHash string) (string, error) {
	var email string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var target struct {
			ID    int64
			Email string
		}
		if err := tx.Table("users").Select("id, COALESCE(email,'') AS email").Where(`id = COALESCE(
			(SELECT user_id FROM producer_profiles WHERE id = ?), ?)
			AND EXISTS (SELECT 1 FROM user_roles ur JOIN roles role ON role.id = ur.role_id
				WHERE ur.user_id = users.id AND UPPER(role.name) IN ('ROLE_PRODUCER','PRODUCER'))`, id, id).
			Where(nonStaffProducerAccount).Take(&target).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE users SET password_hash=?, updated_at=NOW() WHERE id=?", passwordHash, target.ID).Error; err != nil {
			return err
		}
		if err := revokeUserCredentials(tx, target.ID, time.Now().UTC()); err != nil {
			return err
		}
		email = target.Email
		return nil
	})
	return email, err
}

const nonStaffProducerAccount = `NOT EXISTS (SELECT 1 FROM user_roles ur JOIN roles role ON role.id = ur.role_id
	WHERE ur.user_id = users.id AND REGEXP_REPLACE(UPPER(role.name), '^ROLE_', '') IN
	('SUPER_ADMIN', 'ADMIN', 'CONTENT_MANAGER', 'FINANCE', 'MODERATOR', 'SUPPORT', 'OPS', 'STAFF', 'INVESTOR'))`

func (r *producerGormRepo) EmailExists(ctx context.Context, email string) bool {
	var existsID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM users WHERE LOWER(email) = LOWER(?)", email).Scan(&existsID)
	return existsID != 0
}

func (r *producerGormRepo) OnboardProducer(ctx context.Context, email, studioName, producerName, phone, passwordHash string, profile map[string]interface{}, now time.Time) (producerID, userID int64, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := *r
		repo.db = tx
		var onboardErr error
		producerID, userID, onboardErr = repo.onboardProducer(ctx, email, producerName, phone, passwordHash, profile, now)
		return onboardErr
	})
	return producerID, userID, err
}

func (r *producerGormRepo) onboardProducer(ctx context.Context, email, producerName, phone, passwordHash string, profile map[string]interface{}, now time.Time) (producerID, userID int64, err error) {
	if err := r.db.WithContext(ctx).Raw("SELECT id FROM users WHERE LOWER(email) = LOWER(?)", email).Scan(&userID).Error; err != nil {
		return 0, 0, err
	}
	if userID == 0 {
		userUUID := uuid.NewString()
		userRow := r.schema.FilterColumns("users", map[string]interface{}{
			"uuid": userUUID, "email": email, "password_hash": passwordHash,
			"full_name": producerName, "phone": NilIfEmpty(phone), "phone_number": NilIfEmpty(phone), "status": "ACTIVE",
			"created_at": now, "updated_at": now,
		})
		if err := r.db.WithContext(ctx).Table("users").Create(userRow).Error; err != nil {
			return 0, 0, fmt.Errorf("failed to create producer user: %w", err)
		}
		if err := r.db.WithContext(ctx).Table("users").Select("id").Where("LOWER(email) = LOWER(?)", email).Take(&userID).Error; err != nil {
			return 0, 0, err
		}
	} else {
		updUser := r.schema.FilterColumns("users", map[string]interface{}{
			"password_hash": passwordHash,
			"full_name":     NilIfEmpty(producerName),
			"phone":         NilIfEmpty(phone),
			"phone_number":  NilIfEmpty(phone),
			"updated_at":    now,
		})
		result := r.db.WithContext(ctx).Table("users").Where("id = ?", userID).Where(nonStaffProducerAccount).Updates(updUser)
		if result.Error != nil {
			return 0, userID, result.Error
		}
		if result.RowsAffected == 0 {
			return 0, userID, gorm.ErrRecordNotFound
		}
	}

	var prodRoleID int64
	if err := r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_PRODUCER','PRODUCER') ORDER BY CASE WHEN UPPER(name)='ROLE_PRODUCER' THEN 0 ELSE 1 END LIMIT 1").Scan(&prodRoleID).Error; err != nil {
		return 0, userID, err
	}
	if prodRoleID == 0 {
		roleRow := r.schema.FilterColumns("roles", map[string]interface{}{
			"name": "ROLE_PRODUCER", "code": "ROLE_PRODUCER", "description": "Producer", "is_system_role": true, "created_at": now,
		})
		if err := r.db.WithContext(ctx).Table("roles").Create(roleRow).Error; err != nil {
			return 0, userID, err
		}
		if err := r.db.WithContext(ctx).Table("roles").Select("id").Where("UPPER(name)='ROLE_PRODUCER'").Take(&prodRoleID).Error; err != nil {
			return 0, userID, err
		}
	}
	if err := r.db.WithContext(ctx).Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?) ON CONFLICT DO NOTHING", userID, prodRoleID).Error; err != nil {
		return 0, userID, err
	}

	r.keys.SealMap("producer_profiles", profile)
	profile["user_id"] = userID
	var existingID int64
	if err := r.db.WithContext(ctx).Raw("SELECT id FROM producer_profiles WHERE user_id = ? OR LOWER(COALESCE(email,'')) = LOWER(?) LIMIT 1", userID, email).Scan(&existingID).Error; err != nil {
		return 0, userID, err
	}
	if existingID > 0 {
		cleanProfile := r.schema.FilterColumns("producer_profiles", profile)
		if err := r.db.WithContext(ctx).Table("producer_profiles").Where("id = ?", existingID).Updates(cleanProfile).Error; err != nil {
			return 0, userID, fmt.Errorf("failed to update producer profile: %w", err)
		}
	} else {
		profile["created_at"] = now
		cleanProfile := r.schema.FilterColumns("producer_profiles", profile)
		if err := r.db.WithContext(ctx).Table("producer_profiles").Create(cleanProfile).Error; err != nil {
			return 0, userID, fmt.Errorf("failed to create producer profile: %w", err)
		}
		if err := r.db.WithContext(ctx).Table("producer_profiles").Select("id").Where("user_id = ?", userID).Take(&existingID).Error; err != nil {
			return 0, userID, err
		}
	}
	return existingID, userID, nil
}

func (r *producerGormRepo) CheckProducerUpdateTarget(ctx context.Context, id int64, newEmail string) (hasProfile bool, userID int64, conflict bool, err error) {
	existing := map[string]interface{}{}
	hasProfile = r.db.WithContext(ctx).Table("producer_profiles").Where("id = ?", id).Take(&existing).Error == nil
	if hasProfile {
		userID = ToInt64(existing["user_id"])
	} else {
		if err := r.producerUser(ctx, id).Select("id").Scan(&userID).Error; err != nil {
			return false, 0, false, err
		}
		if userID == 0 {
			return false, 0, false, fmt.Errorf("producer not found")
		}
	}
	if newEmail != "" {
		var conflictID int64
		r.db.WithContext(ctx).Raw("SELECT id FROM users WHERE LOWER(email) = LOWER(?) AND id <> ? LIMIT 1", newEmail, userID).Scan(&conflictID)
		if conflictID > 0 {
			return hasProfile, userID, true, nil
		}
	}
	return hasProfile, userID, false, nil
}

func (r *producerGormRepo) UpdateProducerProfile(ctx context.Context, id int64, hasProfile bool, userID int64, updates, userUpdates map[string]interface{}, now time.Time) (map[string]interface{}, error) {
	r.keys.SealMap("producer_profiles", updates)
	targetProfileID := id
	if hasProfile {
		cleanUpdates := r.schema.FilterColumns("producer_profiles", updates)
		if err := r.db.WithContext(ctx).Table("producer_profiles").Where("id = ?", id).Updates(cleanUpdates).Error; err != nil {
			return nil, fmt.Errorf("failed to update producer: %w", err)
		}
	} else {
		updates["user_id"] = userID
		if _, ok := updates["status"]; !ok {
			updates["status"] = "APPROVED"
		}
		if _, ok := updates["kyc_status"]; !ok {
			updates["kyc_status"] = "PENDING"
		}
		updates["onboarding_status"] = "COMPLETED"
		updates["is_active"] = true
		updates["created_at"] = now
		cleanProfile := r.schema.FilterColumns("producer_profiles", updates)
		if err := r.db.WithContext(ctx).Table("producer_profiles").Create(cleanProfile).Error; err != nil {
			return nil, fmt.Errorf("failed to create producer profile: %w", err)
		}
		r.db.WithContext(ctx).Raw("SELECT id FROM producer_profiles WHERE user_id = ? ORDER BY id DESC LIMIT 1", userID).Scan(&targetProfileID)
	}

	if userID > 0 && len(userUpdates) > 1 {
		if ph, ok := userUpdates["phone"].(string); ok && strings.TrimSpace(ph) != "" {
			userUpdates["phone_number"] = strings.TrimSpace(ph)
		}
		cleanUserUpdates := r.schema.FilterColumns("users", userUpdates)
		if err := r.db.WithContext(ctx).Table("users").Where("id = ?", userID).Where(nonStaffProducerAccount).Updates(cleanUserUpdates).Error; err != nil {
			return nil, err
		}
	}

	updated := map[string]interface{}{}
	_ = r.db.WithContext(ctx).Table("producer_profiles").Where("id = ?", targetProfileID).Take(&updated).Error
	return redactKYC(NormalizeRow(updated), true), nil
}

func (r *producerGormRepo) GetProducerByRequestUser(ctx context.Context, userID int64) (map[string]interface{}, int64, error) {
	if userID <= 0 || r.db == nil {
		return nil, 0, gorm.ErrRecordNotFound
	}
	var row map[string]interface{}
	err := r.db.WithContext(ctx).Table("producer_profiles p").
		Select("p.id, p.user_id, to_jsonb(p)->>'studio_name' AS studio_name, p.company_name, p.email, to_jsonb(p)->>'status' AS status").
		Joins("JOIN users u ON u.id = p.user_id").
		Where("p.user_id = ? AND p.is_active = TRUE", userID).
		Where(`CASE
			WHEN NULLIF(BTRIM(to_jsonb(p)->>'status'), '') IS NOT NULL
				THEN UPPER(BTRIM(to_jsonb(p)->>'status')) IN ('APPROVED', 'ACTIVE')
			ELSE UPPER(BTRIM(COALESCE(to_jsonb(p)->>'kyc_status', ''))) = 'APPROVED'
		END`).
		Where("UPPER(COALESCE(u.status, '')) NOT IN ('BLOCKED', 'SUSPENDED', 'DEACTIVATED', 'DELETED')").
		Where(`EXISTS (
			SELECT 1 FROM user_roles ur JOIN roles role ON role.id = ur.role_id
			WHERE ur.user_id = p.user_id AND UPPER(role.name) IN ('ROLE_PRODUCER', 'PRODUCER')
		)`).Take(&row).Error
	if err != nil {
		return nil, 0, err
	}
	return NormalizeRow(row), ToInt64(row["id"]), nil
}

func (r *producerGormRepo) ListProducerAnalyticsContent(ctx context.Context, producerID int64) ([]repositories.ProducerPerfItem, error) {
	rows := make([]repositories.ProducerPerfItem, 0)
	viewCountExpr := `COALESCE(c.view_count,0)`
	if cols := r.schema.TableColumns("content_view_events"); cols["content_id"] && cols["created_at"] && cols["event_type"] {
		viewCountExpr = `GREATEST(COALESCE(c.view_count,0), COALESCE((SELECT COUNT(*) FROM content_view_events cve WHERE cve.content_id=c.id AND cve.event_type IN ('playback','start')),0))`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.id, c.title, COALESCE(c.content_type,'MOVIE') as content_type, COALESCE(c.status,'') as status,
		       `+viewCountExpr+` as total_views,
		       COALESCE((SELECT COUNT(DISTINCT COALESCE(NULLIF(wh.user_id::text,'0'), NULLIF(wh.profile_id::text,'0'), 'wh-'||wh.id::text)) FROM watch_history wh WHERE wh.content_id=c.id),0) as unique_views,
		       COALESCE((SELECT SUM(GREATEST(COALESCE(wh.watched_seconds,0), COALESCE(wh.watched_duration_seconds,0), COALESCE(wh.position_seconds,0)))/3600.0 FROM watch_history wh WHERE wh.content_id=c.id),0) as watch_hours,
		       COALESCE((SELECT COUNT(*) FROM ad_events ae WHERE ae.content_id=c.id AND UPPER(COALESCE(ae.event_type,'')) IN ('IMPRESSION','START','PLAY')),0) as ad_impressions,
		       COALESCE((SELECT COUNT(*) FROM ad_events ae WHERE ae.content_id=c.id AND UPPER(COALESCE(ae.event_type,'')) IN ('IMPRESSION','START','PLAY','VAST','VAST_START')),0) as vast_ads_played,
		       COALESCE((SELECT COUNT(*) FROM ad_events ae WHERE ae.content_id=c.id),0) as ads_run
		FROM contents c WHERE c.producer_id = ? ORDER BY c.id DESC LIMIT 200`, producerID).Scan(&rows).Error
	return rows, err
}

func (r *producerGormRepo) GetProducerMonthlyViews(ctx context.Context, producerID int64, start, end time.Time) int64 {
	var views int64
	if cols := r.schema.TableColumns("content_view_events"); cols["content_id"] && cols["created_at"] && cols["event_type"] {
		r.db.WithContext(ctx).Raw(`
			SELECT COUNT(*) FROM content_view_events cve
			JOIN contents c ON c.id = cve.content_id
			WHERE c.producer_id = ? AND cve.event_type IN ('playback','start') AND cve.created_at >= ? AND cve.created_at < ?`,
			producerID, start, end).Scan(&views)
		return views
	}
	return views
}

func (r *producerGormRepo) GetProducerDailySeriesPoint(ctx context.Context, contentID int64, start, end time.Time) (views, uniq, ads int64, watchHours float64) {
	whTime := r.schema.WatchHistoryTimeExpr("")
	if cols := r.schema.TableColumns("content_view_events"); cols["content_id"] && cols["created_at"] && cols["event_type"] {
		r.db.WithContext(ctx).Table("content_view_events").Where("content_id=? AND event_type IN ('playback','start') AND created_at>=? AND created_at<?", contentID, start, end).Count(&views)
		r.db.WithContext(ctx).Raw("SELECT COUNT(DISTINCT viewer_key) FROM content_view_events WHERE content_id=? AND event_type IN ('playback','start') AND created_at>=? AND created_at<?", contentID, start, end).Scan(&uniq)
	}
	r.db.WithContext(ctx).Raw("SELECT COALESCE(SUM(GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0))),0)/3600.0 FROM watch_history WHERE content_id=? AND "+whTime+">=? AND "+whTime+"<?", contentID, start, end).Scan(&watchHours)
	r.db.WithContext(ctx).Table("ad_events").Where("content_id=? AND created_at>=? AND created_at<?", contentID, start, end).Count(&ads)
	return views, uniq, ads, math.Round(watchHours*100) / 100
}

func (r *producerGormRepo) GetProducerContentPerformance(ctx context.Context, contentID int64) (totalViews, uniqueViews, adImpressions, adsRun int64, watchHours float64) {
	viewCountExpr := `COALESCE(c.view_count,0)`
	if cols := r.schema.TableColumns("content_view_events"); cols["content_id"] && cols["event_type"] {
		viewCountExpr = `GREATEST(COALESCE(c.view_count,0), COALESCE((SELECT COUNT(*) FROM content_view_events cve WHERE cve.content_id=c.id AND cve.event_type IN ('playback','start')),0))`
	}
	r.db.WithContext(ctx).Raw("SELECT "+viewCountExpr+" FROM contents c WHERE c.id = ?", contentID).Scan(&totalViews)
	r.db.WithContext(ctx).Raw("SELECT COUNT(DISTINCT COALESCE(NULLIF(user_id::text,'0'), NULLIF(profile_id::text,'0'), 'wh-'||id::text)) FROM watch_history WHERE content_id=?", contentID).Scan(&uniqueViews)
	r.db.WithContext(ctx).Raw("SELECT COALESCE(SUM(GREATEST(COALESCE(watched_seconds,0), COALESCE(watched_duration_seconds,0), COALESCE(position_seconds,0))),0)/3600.0 FROM watch_history WHERE content_id=?", contentID).Scan(&watchHours)
	r.db.WithContext(ctx).Table("ad_events").Where("content_id=? AND UPPER(COALESCE(event_type,'')) IN ('IMPRESSION','START','PLAY','VAST','VAST_START')", contentID).Count(&adImpressions)
	r.db.WithContext(ctx).Table("ad_events").Where("content_id=?", contentID).Count(&adsRun)
	return totalViews, uniqueViews, adImpressions, adsRun, math.Round(watchHours*100) / 100
}

func (r *producerGormRepo) IsContentOwnedByProducer(ctx context.Context, producerID, contentID int64) bool {
	if producerID <= 0 || contentID <= 0 {
		return false
	}
	var cnt int64
	r.db.WithContext(ctx).Table("contents").Where("id = ? AND producer_id = ?", contentID, producerID).Count(&cnt)
	return cnt > 0
}

func (r *producerGormRepo) RecordNotificationHistory(ctx context.Context, channel, target, title, body, status, response string) {
	recordNotificationHistoryRow(ctx, r.db, channel, target, title, body, status, response)
}

func (r *producerGormRepo) CreateCollectSubmission(ctx context.Context, row map[string]interface{}) (int64, error) {
	if r.db == nil {
		return 0, fmt.Errorf("database unavailable")
	}
	clean := r.schema.FilterColumns("producer_submissions", row)
	if len(clean) == 0 {
		return 0, fmt.Errorf("no valid submission columns")
	}
	token, _ := clean["kyc_token"].(string)
	if token == "" {
		return 0, fmt.Errorf("missing submission token")
	}
	r.keys.SealMap("producer_submissions", clean)
	storedToken := collectTokenDigest(token)
	clean["kyc_token"] = storedToken
	if err := r.db.WithContext(ctx).Table("producer_submissions").Create(clean).Error; err != nil {
		return 0, err
	}
	var id int64
	err := r.db.WithContext(ctx).Table("producer_submissions").Select("id").Where("kyc_token = ?", storedToken).Order("id DESC").Limit(1).Scan(&id).Error
	return id, err
}

const collectTokenHashPrefix = "sha256:"

func collectTokenDigest(token string) string {
	digest := sha256.Sum256([]byte(token))
	return collectTokenHashPrefix + hex.EncodeToString(digest[:])
}

func (r *producerGormRepo) collectSubmission(ctx context.Context, token string) *gorm.DB {
	q := r.db.WithContext(ctx).Table("producer_submissions").Where("created_at >= ?", time.Now().UTC().Add(-7*24*time.Hour))
	if token == "" || len(token) > 128 || strings.HasPrefix(token, collectTokenHashPrefix) {
		return q.Where("1 = 0")
	}
	// The second match keeps unexpired links issued before digest storage valid.
	return q.Where("kyc_token IN (?, ?)", collectTokenDigest(token), token)
}

func (r *producerGormRepo) GetCollectSubmissionByToken(ctx context.Context, token string) (map[string]interface{}, error) {
	if r.db == nil {
		return nil, gorm.ErrRecordNotFound
	}
	var row map[string]interface{}
	if err := r.collectSubmission(ctx, token).Take(&row).Error; err != nil {
		return nil, err
	}
	n := NormalizeRow(row)
	if n["posterUrl"] == nil || n["posterUrl"] == "" {
		n["posterUrl"] = n["poster1Url"]
	}
	if n["bannerUrl"] == nil || n["bannerUrl"] == "" {
		n["bannerUrl"] = n["poster2Url"]
	}
	if n["reviewNotes"] == nil || n["reviewNotes"] == "" {
		n["reviewNotes"] = n["adminReviewNotes"]
	}
	return n, nil
}

func (r *producerGormRepo) UpdateCollectSubmissionKYC(ctx context.Context, token string, updates map[string]interface{}) error {
	if r.db == nil {
		return fmt.Errorf("database unavailable")
	}
	clean := r.schema.FilterColumns("producer_submissions", updates)
	r.keys.SealMap("producer_submissions", clean)
	if len(clean) == 0 {
		return nil
	}
	result := r.collectSubmission(ctx, token).
		Where("UPPER(status) IN ('PENDING', 'KYC_PENDING')").
		Updates(clean)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
