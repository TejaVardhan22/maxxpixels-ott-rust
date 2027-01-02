package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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

func (r *authAccountGormRepo) EnsureDevicesSchema() {
	if r.db == nil || !runtimeDDLAllowed() {
		return
	}
	ddls := []string{
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS device_brand TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS device_model TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS platform TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS os_name TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS os_version TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS browser_name TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS browser_version TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS app_version TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS app_build TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS app_source TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS user_agent TEXT`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS ip_address VARCHAR(100)`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS is_emulator BOOLEAN`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS is_tablet BOOLEAN`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS last_seen TIMESTAMPTZ`,
		`ALTER TABLE devices ADD COLUMN IF NOT EXISTS revoked_at TIMESTAMPTZ`,
	}
	for _, stmt := range ddls {
		_ = r.db.Exec(stmt).Error
	}
	if r.schema != nil {
		r.schema.InvalidateTable("devices")
	}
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

func (r *authAccountGormRepo) FindUserByEmail(ctx context.Context, email string) (map[string]interface{}, error) {
	if r.db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if cleanEmail == "" {
		return nil, gorm.ErrRecordNotFound
	}
	row := map[string]interface{}{}
	if err := r.db.WithContext(ctx).Table("users").
		Where("LOWER(COALESCE(email,'')) = LOWER(?)", cleanEmail).
		Order("id ASC").
		Take(&row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

func (r *authAccountGormRepo) IsProducerOnlyUser(ctx context.Context, userID int64) bool {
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

func (r *authAccountGormRepo) ensureUserRoleID(ctx context.Context, now time.Time) int64 {
	var roleID int64
	r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID)
	if roleID == 0 {
		roleRow := r.schema.FilterColumns("roles", map[string]interface{}{
			"name": "ROLE_USER", "code": "ROLE_USER", "description": "Standard Viewer User", "is_system_role": true, "created_at": now,
		})
		_ = r.db.WithContext(ctx).Table("roles").Create(roleRow).Error
		r.db.WithContext(ctx).Raw("SELECT id FROM roles WHERE UPPER(name) IN ('ROLE_USER','USER') ORDER BY CASE WHEN UPPER(name)='ROLE_USER' THEN 0 ELSE 1 END LIMIT 1").Scan(&roleID)
	}
	return roleID
}

func (r *authAccountGormRepo) GrantUserRoleAndProfile(ctx context.Context, userID int64, fullName, email, plusPhone string, now time.Time) error {
	if r.db == nil || userID <= 0 {
		return fmt.Errorf("database unavailable")
	}
	roleID := r.ensureUserRoleID(ctx, now)
	if roleID > 0 {
		if err := r.db.WithContext(ctx).Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?) ON CONFLICT DO NOTHING", userID, roleID).Error; err != nil {
			return err
		}
	}

	profileName := strings.TrimSpace(fullName)
	if profileName == "" {
		profileName = "OTT Viewer"
	}
	var profCnt int64
	r.db.WithContext(ctx).Table("profiles").Where("user_id = ?", userID).Count(&profCnt)
	if profCnt == 0 {
		_ = r.db.WithContext(ctx).Exec("INSERT INTO profiles(user_id,name,is_kids,is_default,created_at,updated_at) VALUES (?,?,false,true,?,?)", userID, profileName, now, now).Error
	}

	var cur struct {
		FullName string
		Email    string
		Phone    string
	}
	phoneSel := "COALESCE(phone,'') as phone"
	if r.schema != nil && r.schema.TableColumns("users")["phone_number"] {
		phoneSel = "COALESCE(NULLIF(phone,''), phone_number, '') as phone"
	}
	_ = r.db.WithContext(ctx).Table("users").
		Select("COALESCE(full_name,'') as full_name, COALESCE(email,'') as email, "+phoneSel).
		Where("id = ?", userID).
		Scan(&cur).Error

	upd := map[string]interface{}{
		"phone_verified": true,
		"updated_at":     now,
		"last_login_at":  now,
	}
	if strings.TrimSpace(cur.FullName) == "" && profileName != "OTT Viewer" {
		upd["full_name"] = profileName
	}
	cleanPhone := strings.TrimSpace(plusPhone)
	if strings.TrimSpace(cur.Phone) == "" && cleanPhone != "" {
		upd["phone"] = cleanPhone
		upd["phone_number"] = cleanPhone
	}
	// Preserve existing Producer Portal email; only backfill when blank and unused elsewhere.
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if strings.TrimSpace(cur.Email) == "" && cleanEmail != "" {
		var otherCnt int64
		r.db.WithContext(ctx).Table("users").Where("LOWER(COALESCE(email,'')) = LOWER(?) AND id <> ?", cleanEmail, userID).Count(&otherCnt)
		if otherCnt == 0 {
			upd["email"] = cleanEmail
		}
	}
	cleanUpd := r.schema.FilterColumns("users", upd)
	if len(cleanUpd) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Table("users").Where("id = ?", userID).Updates(cleanUpd).Error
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

func (r *authAccountGormRepo) WithUserDeviceLock(ctx context.Context, userID int64, run func(repositories.AuthAccountRepository) error) error {
	if r.db == nil {
		return errors.New("database unavailable")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var id int64
		if err := tx.Raw("SELECT id FROM users WHERE id = ? FOR UPDATE", userID).Row().Scan(&id); err != nil {
			return err
		}
		return run(&authAccountGormRepo{db: tx, schema: r.schema})
	})
}

func (r *authAccountGormRepo) UpsertUserDevice(ctx context.Context, userID int64, input repositories.DeviceUpsertInput, now time.Time) error {
	deviceID := strings.TrimSpace(input.DeviceID)
	if deviceID == "" || r.db == nil {
		return nil
	}
	var devCnt int64
	r.db.WithContext(ctx).Table("devices").Where("user_id=? AND device_id=?", userID, deviceID).Count(&devCnt)
	updRow := map[string]interface{}{
		"last_active_at": now,
		"last_seen":      now,
		"updated_at":     now,
		"is_active":      true,
	}
	plat := strings.ToUpper(strings.TrimSpace(input.Platform))
	if plat != "" {
		updRow["platform"] = plat
	}
	devType := strings.ToUpper(strings.TrimSpace(input.DeviceType))
	if devType == "" {
		devType = plat
	}
	if devType != "" {
		updRow["device_type"] = devType
	}
	if dn := strings.TrimSpace(input.DeviceName); dn != "" {
		updRow["device_name"] = dn
	}
	if dbBrand := strings.TrimSpace(input.DeviceBrand); dbBrand != "" {
		updRow["device_brand"] = dbBrand
	}
	if dm := strings.TrimSpace(input.DeviceModel); dm != "" {
		updRow["device_model"] = dm
	}
	if on := strings.TrimSpace(input.OSName); on != "" {
		updRow["os_name"] = on
	}
	if ov := strings.TrimSpace(input.OSVersion); ov != "" {
		updRow["os_version"] = ov
	}
	if bn := strings.TrimSpace(input.BrowserName); bn != "" {
		updRow["browser_name"] = bn
	}
	if bv := strings.TrimSpace(input.BrowserVersion); bv != "" {
		updRow["browser_version"] = bv
	}
	if av := strings.TrimSpace(input.AppVersion); av != "" {
		updRow["app_version"] = av
	}
	if ab := strings.TrimSpace(input.AppBuild); ab != "" {
		updRow["app_build"] = ab
	}
	if as := strings.TrimSpace(input.AppSource); as != "" {
		updRow["app_source"] = as
	}
	if ua := strings.TrimSpace(input.UserAgent); ua != "" {
		updRow["user_agent"] = ua
	}
	if ft := strings.TrimSpace(input.FCMToken); ft != "" {
		updRow["fcm_token"] = ft
	}
	if ip := strings.TrimSpace(input.IPAddress); ip != "" {
		updRow["ip_address"] = ip
	}
	if input.IsEmulator != nil {
		updRow["is_emulator"] = *input.IsEmulator
	}
	if input.IsTablet != nil {
		updRow["is_tablet"] = *input.IsTablet
	}
	if devCnt > 0 {
		cleanUpd := r.schema.FilterColumns("devices", updRow)
		if len(cleanUpd) == 0 {
			return nil
		}
		q := r.db.WithContext(ctx).Table("devices").Where("user_id=? AND device_id=?", userID, deviceID)
		if !input.AllowReactivate {
			q = q.Where("is_active = TRUE")
		}
		result := q.Updates(cleanUpd)
		if result.Error == nil && result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return result.Error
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
		return nil, gorm.ErrRecordNotFound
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
	clean := r.schema.FilterColumns("users", updates)
	for _, field := range []string{"email", "email_verified", "is_email_verified", "phone", "phone_number", "phone_verified"} {
		delete(clean, field)
	}
	if len(clean) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Table("users").Where("id = ?", userID).Updates(clean).Error
}

func (r *authAccountGormRepo) SetVerifiedUserEmail(ctx context.Context, userID int64, previous, next string) (bool, error) {
	updates := r.schema.FilterColumns("users", map[string]interface{}{
		"email": next, "email_verified": true, "is_email_verified": true, "updated_at": time.Now().UTC(),
	})
	if updates["email"] == nil {
		return false, fmt.Errorf("user email column unavailable")
	}
	result := r.db.WithContext(ctx).Table("users").Where("id = ? AND LOWER(COALESCE(email, '')) = ?", userID, previous).
		Where(`NOT EXISTS (SELECT 1 FROM users other WHERE LOWER(other.email) = ? AND other.id <> users.id)`, next).
		Updates(updates)
	if result.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(result.Error, &pgErr) && pgErr.Code == "23505" {
			return false, nil
		}
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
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
		for _, column := range []string{"fcm_token", "push_token", "ip_address", "user_agent"} {
			delete(rows[i], column)
		}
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

func (r *authAccountGormRepo) GetUserDeviceByDeviceID(ctx context.Context, userID int64, deviceID string) (exists bool, isActive bool, err error) {
	if r.db == nil || userID <= 0 || strings.TrimSpace(deviceID) == "" {
		return false, false, nil
	}
	var row struct {
		ID       int64
		IsActive bool
	}
	err = r.db.WithContext(ctx).Table("devices").
		Select("id, COALESCE(is_active, true) as is_active").
		Where("user_id = ? AND device_id = ?", userID, strings.TrimSpace(deviceID)).
		Order("id DESC").Limit(1).Scan(&row).Error
	if err != nil {
		return false, false, err
	}
	if row.ID == 0 {
		return false, false, nil
	}
	return true, row.IsActive, nil
}

func (r *authAccountGormRepo) DeviceAllowsCredential(ctx context.Context, userID int64, deviceID string, authenticatedAt time.Time) (bool, error) {
	if r.db == nil || authenticatedAt.IsZero() {
		return false, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Table("devices").
		Where("user_id = ? AND device_id = ? AND is_active = TRUE", userID, deviceID).
		Where("revoked_at IS NULL OR revoked_at < ?", authenticatedAt.UTC()).Count(&count).Error
	return count > 0, err
}

func (r *authAccountGormRepo) CountActiveUserDevices(ctx context.Context, userID int64) (int64, error) {
	if r.db == nil || userID <= 0 {
		return 0, nil
	}
	var cnt int64
	err := r.db.WithContext(ctx).Table("devices").
		Where("user_id = ? AND is_active = true", userID).
		Count(&cnt).Error
	return cnt, err
}

func (r *authAccountGormRepo) IsAdminOrProducerUser(ctx context.Context, userID int64) bool {
	if r.db == nil || userID <= 0 {
		return false
	}
	var cnt int64
	r.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = ? AND (UPPER(r.name) LIKE '%ADMIN%' OR UPPER(r.name) LIKE '%PRODUCER%')`,
		userID,
	).Scan(&cnt)
	return cnt > 0
}

func (r *authAccountGormRepo) ListActiveStreamingDeviceIDs(ctx context.Context, userID int64, staleWindow time.Duration) ([]string, int64, error) {
	if r.db == nil || userID <= 0 {
		return nil, 0, nil
	}
	cutoff := time.Now().UTC().Add(-staleWindow)
	var devIDs []string
	err := r.db.WithContext(ctx).Table("playback_sessions").
		Where("user_id = ? AND UPPER(COALESCE(status,'')) = 'ACTIVE' AND COALESCE(is_active, true) = true AND COALESCE(last_heartbeat, last_heartbeat_at, started_at) >= ?", userID, cutoff).
		Pluck("COALESCE(device_id,'')", &devIDs).Error
	if err != nil {
		return nil, 0, err
	}
	distinct := make([]string, 0, len(devIDs))
	seen := make(map[string]bool, len(devIDs))
	for _, id := range devIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed != "" && !seen[trimmed] {
			seen[trimmed] = true
			distinct = append(distinct, trimmed)
		}
	}
	return distinct, int64(len(devIDs)), nil
}

func (r *authAccountGormRepo) LogoutOtherDevices(ctx context.Context, userID int64, currentDeviceID string) error {
	now := time.Now().UTC()
	q := r.db.WithContext(ctx).Table("devices").Where("user_id=? AND is_active=true", userID)
	psQ := r.db.WithContext(ctx).Table("playback_sessions").Where("user_id=? AND UPPER(COALESCE(status,''))='ACTIVE'", userID)
	if strings.TrimSpace(currentDeviceID) != "" {
		q = q.Where("device_id <> ?", currentDeviceID)
		psQ = psQ.Where("COALESCE(device_id,'') <> ?", currentDeviceID)
	}
	_ = psQ.Updates(map[string]interface{}{"status": "STOPPED", "is_active": false}).Error
	return q.Updates(map[string]interface{}{"is_active": false, "updated_at": now, "revoked_at": now}).Error
}

func (r *authAccountGormRepo) RevokeUserDevice(ctx context.Context, userID int64, deviceID string) error {
	now := time.Now().UTC()
	_ = r.db.WithContext(ctx).Table("playback_sessions").
		Where("user_id=? AND device_id=? AND UPPER(COALESCE(status,''))='ACTIVE'", userID, deviceID).
		Updates(map[string]interface{}{"status": "STOPPED", "is_active": false}).Error
	return r.db.WithContext(ctx).Table("devices").Where("user_id=? AND device_id=?", userID, deviceID).Updates(map[string]interface{}{"is_active": false, "updated_at": now, "revoked_at": now}).Error
}

func revokeUserCredentials(tx *gorm.DB, userID int64, now time.Time) error {
	if err := tx.Exec("DELETE FROM refresh_tokens WHERE user_id = ?", userID).Error; err != nil {
		return err
	}
	return tx.Table("devices").Where("user_id = ?", userID).Updates(map[string]interface{}{
		"is_active": false, "updated_at": now, "revoked_at": now,
	}).Error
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
