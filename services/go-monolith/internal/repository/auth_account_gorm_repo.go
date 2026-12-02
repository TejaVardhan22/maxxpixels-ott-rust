package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"gorm.io/gorm"
)

type authAccountGormRepo struct {
	db     *gorm.DB
	schema *SchemaHelper
}

// NewAuthAccountGormRepository creates a GORM-backed AuthAccountRepository.
func NewAuthAccountGormRepository(db *gorm.DB, schema *SchemaHelper) repositories.AuthAccountRepository {
	return &authAccountGormRepo{db: db, schema: schema}
}

func (r *authAccountGormRepo) FindUserByPhones(ctx context.Context, phones []string) (map[string]interface{}, error) {
	if r.db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	row := map[string]interface{}{}
	cols := r.schema.TableColumns("users")
	q := r.db.WithContext(ctx).Table("users")
	if cols["phone_number"] {
		q = q.Where("phone IN ? OR phone_number IN ?", phones, phones)
	} else {
		q = q.Where("phone IN ?", phones)
	}
	if err := q.Order("id ASC").Take(&row).Error; err != nil {
		return nil, err
	}
	if ph, _ := row["phone"].(string); strings.TrimSpace(ph) == "" {
		if pn, _ := row["phone_number"].(string); strings.TrimSpace(pn) != "" {
			row["phone"] = pn
		}
	}
	return row, nil
}

func (r *authAccountGormRepo) CreateOTPUser(ctx context.Context, uuid, email, plusPhone, fullName string, now time.Time) (int64, error) {
	if r.db == nil {
		return 0, fmt.Errorf("database unavailable")
	}
	userRow := r.schema.FilterColumns("users", map[string]interface{}{
		"uuid":           uuid,
		"email":          NilIfEmpty(email),
		"phone":          plusPhone,
		"phone_number":   plusPhone,
		"full_name":      fullName,
		"status":         "ACTIVE",
		"phone_verified": true,
		"auth_method":    "SMS_OTP",
		"created_at":     now,
		"updated_at":     now,
		"last_login_at":  now,
	})
	if err := r.db.WithContext(ctx).Table("users").Create(userRow).Error; err != nil {
		return 0, err
	}
	var userID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM users WHERE uuid=? ORDER BY id DESC LIMIT 1", uuid).Scan(&userID)
	var roleID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID)
	if roleID == 0 {
		roleRow := r.schema.FilterColumns("roles", map[string]interface{}{
			"name": "ROLE_USER", "code": "ROLE_USER", "description": "Standard Viewer User", "is_system_role": true, "created_at": now,
		})
		_ = r.db.WithContext(ctx).Table("roles").Create(roleRow).Error
		r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID)
	}
	if roleID > 0 && userID > 0 {
		r.db.WithContext(ctx).Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?) ON CONFLICT DO NOTHING", userID, roleID)
	}
	if userID > 0 {
		r.db.WithContext(ctx).Exec("INSERT INTO profiles(user_id,name,is_kids,is_default,created_at,updated_at) VALUES (?,?,false,true,?,?)", userID, fullName, now, now)
	}
	return userID, nil
}

func (r *authAccountGormRepo) UpdateUserLogin(ctx context.Context, userID int64, email string, now time.Time) error {
	upd := map[string]interface{}{"phone_verified": true, "updated_at": now, "last_login_at": now}
	if email != "" {
		upd["email"] = email
	}
	return r.db.WithContext(ctx).Table("users").Where("id=?", userID).Updates(upd).Error
}

func (r *authAccountGormRepo) UpsertUserDevice(ctx context.Context, userID int64, deviceID, deviceName, fcmToken, platform string, now time.Time) error {
	if deviceID == "" || r.db == nil {
		return nil
	}
	var devCnt int64
	r.db.WithContext(ctx).Table("devices").Where("user_id=? AND device_id=?", userID, deviceID).Count(&devCnt)
	updRow := map[string]interface{}{
		"last_active_at": now,
		"updated_at":     now,
		"is_active":      true,
		"platform":       platform,
	}
	if dn := strings.TrimSpace(deviceName); dn != "" {
		updRow["device_name"] = dn
	}
	if ft := strings.TrimSpace(fcmToken); ft != "" {
		updRow["fcm_token"] = ft
	}
	if devCnt > 0 {
		cleanUpd := r.schema.FilterColumns("devices", updRow)
		if len(cleanUpd) == 0 {
			return nil
		}
		return r.db.WithContext(ctx).Table("devices").Where("user_id=? AND device_id=?", userID, deviceID).Updates(cleanUpd).Error
	}
	updRow["user_id"] = userID
	updRow["device_id"] = deviceID
	updRow["created_at"] = now
	cleanIns := r.schema.FilterColumns("devices", updRow)
	return r.db.WithContext(ctx).Table("devices").Create(cleanIns).Error
}

func (r *authAccountGormRepo) GetUserRoleNames(ctx context.Context, userID int64) ([]string, error) {
	if r.db == nil {
		return []string{"ROLE_USER"}, nil
	}
	var roleNames []string
	err := r.db.WithContext(ctx).Raw("SELECT r.name FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=?", userID).Scan(&roleNames).Error
	if len(roleNames) == 0 {
		roleNames = []string{"ROLE_USER"}
	}
	return roleNames, err
}

func (r *authAccountGormRepo) GetUserSummaryByID(ctx context.Context, userID int64) (map[string]interface{}, error) {
	if r.db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	cols := r.schema.TableColumns("users")
	phoneSel := "COALESCE(phone,'') as phone"
	if cols["phone_number"] {
		phoneSel = "COALESCE(NULLIF(phone,''), phone_number, '') as phone"
	}
	selectCols := "id, COALESCE(uuid,'') as uuid, COALESCE(email,'') as email, COALESCE(full_name,'') as full_name, " + phoneSel + ", COALESCE(status,'') as status, COALESCE(avatar_url,'') as avatar_url"
	if cols["date_of_birth"] {
		selectCols += ", COALESCE(date_of_birth,'') as date_of_birth"
	} else {
		selectCols += ", '' as date_of_birth"
	}
	if cols["profession"] {
		selectCols += ", COALESCE(profession,'') as profession"
	} else {
		selectCols += ", '' as profession"
	}
	if cols["pincode"] {
		selectCols += ", COALESCE(pincode,'') as pincode"
	} else {
		selectCols += ", '' as pincode"
	}
	var u struct {
		ID          int64
		UUID        string
		Email       string
		FullName    string
		Phone       string
		Status      string
		AvatarURL   string
		DateOfBirth string
		Profession  string
		Pincode     string
	}
	err := r.db.WithContext(ctx).Table("users").
		Select(selectCols).
		Where("id = ?", userID).Scan(&u).Error
	if err != nil {
		return nil, err
	}
	if u.ID == 0 {
		return nil, fmt.Errorf("user not found")
	}
	return map[string]interface{}{
		"id":            u.ID,
		"uuid":          u.UUID,
		"email":         u.Email,
		"full_name":     u.FullName,
		"phone":         u.Phone,
		"status":        u.Status,
		"avatar_url":    u.AvatarURL,
		"date_of_birth": u.DateOfBirth,
		"profession":    u.Profession,
		"pincode":       u.Pincode,
	}, nil
}

func (r *authAccountGormRepo) GetUserAuthSecrets(ctx context.Context, userID int64) (passwordHash, parentalPIN string, err error) {
	if r.db == nil || userID <= 0 {
		return "", "", fmt.Errorf("database unavailable")
	}
	cols := r.schema.TableColumns("users")
	selectCols := "COALESCE(password_hash,'') as password_hash"
	if cols["parental_pin"] {
		selectCols += ", COALESCE(parental_pin,'') as parental_pin"
	} else {
		selectCols += ", '' as parental_pin"
	}
	var row struct {
		PasswordHash string
		ParentalPIN  string
	}
	if err := r.db.WithContext(ctx).Table("users").Select(selectCols).Where("id = ?", userID).Scan(&row).Error; err != nil {
		return "", "", err
	}
	return row.PasswordHash, row.ParentalPIN, nil
}

func (r *authAccountGormRepo) GetDefaultProfileAvatar(ctx context.Context, userID int64) string {
	var pAvatar string
	r.db.WithContext(ctx).Table("profiles").Select("COALESCE(avatar_url,'')").Where("user_id = ? AND is_default = true", userID).Limit(1).Scan(&pAvatar)
	return strings.TrimSpace(pAvatar)
}

func (r *authAccountGormRepo) UpdateUserProfileFields(ctx context.Context, userID int64, updates map[string]interface{}) error {
	if ph, ok := updates["phone"].(string); ok && strings.TrimSpace(ph) != "" {
		updates["phone_number"] = strings.TrimSpace(ph)
	}
	clean := r.schema.FilterColumns("users", updates)
	if len(clean) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Table("users").Where("id = ?", userID).Updates(clean).Error
}

func (r *authAccountGormRepo) UpdateDefaultProfileFields(ctx context.Context, userID int64, updates map[string]interface{}) error {
	clean := r.schema.FilterColumns("profiles", updates)
	if len(clean) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Table("profiles").Where("user_id = ? AND is_default = true", userID).Updates(clean).Error
}

func (r *authAccountGormRepo) HasActiveSubscription(ctx context.Context, userID int64) (bool, map[string]interface{}) {
	return hasActiveSubscriptionQuery(ctx, r.db, r.schema, userID)
}

func (r *authAccountGormRepo) ListUserDevices(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Table("devices").Where("user_id=?", userID).Order("last_active_at DESC NULLS LAST, id DESC").Find(&rows).Error
	for i := range rows {
		rows[i] = NormalizeRow(rows[i])
	}
	return rows, err
}

func (r *authAccountGormRepo) CountUserProfiles(ctx context.Context, userID int64) int64 {
	var profileCount int64
	r.db.WithContext(ctx).Table("profiles").Where("user_id=?", userID).Count(&profileCount)
	return profileCount
}

func (r *authAccountGormRepo) GetUserActivePlanLimits(ctx context.Context, userID int64) repositories.DevicePlanLimits {
	var plan repositories.DevicePlanLimits
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(p.name,'Free') as name,
		       COALESCE(p.max_devices,5) as max_devices,
		       COALESCE(p.max_concurrent_streams,2) as max_concurrent_streams,
		       COALESCE(p.max_profiles,5) as max_profiles,
		       COALESCE(p.max_resolution,'HD') as max_resolution
		FROM subscriptions s JOIN plans p ON p.id=s.plan_id
		WHERE s.user_id=? AND `+r.schema.SubActiveWhere("s")+`
		ORDER BY s.id DESC LIMIT 1
	`, userID).Scan(&plan)
	if plan.MaxDevices <= 0 {
		plan.Name = "Free"
		plan.MaxDevices = 1
		plan.MaxConcurrentStreams = 1
		plan.MaxProfiles = 1
		plan.MaxResolution = "HD"
	}
	return plan
}

func (r *authAccountGormRepo) LogoutOtherDevices(ctx context.Context, userID int64, currentDeviceID string) error {
	q := r.db.WithContext(ctx).Table("devices").Where("user_id=? AND is_active=true", userID)
	if strings.TrimSpace(currentDeviceID) != "" {
		q = q.Where("device_id <> ?", currentDeviceID)
	}
	return q.Updates(map[string]interface{}{"is_active": false}).Error
}

func (r *authAccountGormRepo) RevokeUserDevice(ctx context.Context, userID int64, deviceID string) error {
	return r.db.WithContext(ctx).Table("devices").Where("user_id=? AND device_id=?", userID, deviceID).Updates(map[string]interface{}{"is_active": false}).Error
}

func (r *authAccountGormRepo) GetReferralStats(ctx context.Context, userID int64) (totalInvited, pendingCount, rewardedCount, totalRewardDays int64, err error) {
	r.db.WithContext(ctx).Table("user_referrals").Where("referrer_user_id=?", userID).Count(&totalInvited)
	r.db.WithContext(ctx).Table("user_referrals").Where("referrer_user_id=? AND UPPER(COALESCE(status,''))='PENDING'", userID).Count(&pendingCount)
	r.db.WithContext(ctx).Table("user_referrals").Where("referrer_user_id=? AND UPPER(COALESCE(status,'')) IN ('REWARDED','CREDITED','COMPLETED')", userID).Count(&rewardedCount)
	var sum float64
	r.db.WithContext(ctx).Table("user_referrals").Where("referrer_user_id=?", userID).Select("COALESCE(SUM(COALESCE(reward_days,0)),0)").Scan(&sum)
	totalRewardDays = int64(sum)
	return totalInvited, pendingCount, rewardedCount, totalRewardDays, nil
}

func (r *authAccountGormRepo) ListReferralHistory(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	history := make([]map[string]interface{}, 0)
	err := r.db.WithContext(ctx).Raw(
		`SELECT ur.id, ur.status, ur.reward_days, ur.created_at, COALESCE(u.full_name,u.email,'User') as referred_name
		 FROM user_referrals ur LEFT JOIN users u ON u.id=ur.referred_user_id
		 WHERE ur.referrer_user_id=? ORDER BY ur.id DESC LIMIT 50`,
		userID,
	).Scan(&history).Error
	for i := range history {
		history[i] = NormalizeRow(history[i])
	}
	return history, err
}

func (r *authAccountGormRepo) GetAppliedReferral(ctx context.Context, userID int64) (map[string]interface{}, error) {
	var ar struct {
		ReferralCode string
		Status       string
		RewardDays   int64
		ReferrerName string
	}
	err := r.db.WithContext(ctx).Raw(
		`SELECT COALESCE(ur.referral_code,'') as referral_code, COALESCE(ur.status,'') as status, COALESCE(ur.reward_days,0) as reward_days, COALESCE(u.full_name,u.email,'') as referrer_name
		 FROM user_referrals ur LEFT JOIN users u ON u.id=ur.referrer_user_id
		 WHERE ur.referred_user_id=? ORDER BY ur.id DESC LIMIT 1`,
		userID,
	).Scan(&ar).Error
	if err != nil || (ar.ReferralCode == "" && ar.ReferrerName == "") {
		return nil, err
	}
	return map[string]interface{}{
		"referralCode": ar.ReferralCode,
		"status":       ar.Status,
		"rewardDays":   ar.RewardDays,
		"referrerName": ar.ReferrerName,
	}, nil
}

func (r *authAccountGormRepo) CountUserReferralsAsReferred(ctx context.Context, userID int64) (int64, error) {
	var exists int64
	err := r.db.WithContext(ctx).Table("user_referrals").Where("referred_user_id=?", userID).Count(&exists).Error
	return exists, err
}

func (r *authAccountGormRepo) CreateReferral(ctx context.Context, referrerID, referredID int64, code string, now time.Time) error {
	return r.db.WithContext(ctx).Exec(
		"INSERT INTO user_referrals(referrer_user_id,referred_user_id,referral_code,status,reward_days,created_at,updated_at) VALUES (?,?,?,'PENDING',7,?,?)",
		referrerID, referredID, strings.ToUpper(code), now, now,
	).Error
}
