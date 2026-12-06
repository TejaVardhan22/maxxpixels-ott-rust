package service

import (
	"context"
	"testing"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/auth"
)

type testDeviceLoginStore map[string]string

func (s testDeviceLoginStore) Get(_ context.Context, key string) (string, bool) {
	value, ok := s[key]
	return value, ok
}

func (s testDeviceLoginStore) SetNX(_ context.Context, key string, value any, _ time.Duration) (bool, error) {
	if _, exists := s[key]; exists {
		return false, nil
	}
	s[key] = string(value.([]byte))
	return true, nil
}

func (s testDeviceLoginStore) GetDel(_ context.Context, key string) (string, error) {
	value := s[key]
	delete(s, key)
	return value, nil
}

type otpDeviceTestRepo struct {
	stubProducerUpgradeAuthRepo
	active map[string]bool
}

func (r *otpDeviceTestRepo) WithUserDeviceLock(_ context.Context, _ int64, run func(repositories.AuthAccountRepository) error) error {
	return run(r)
}

func (r *otpDeviceTestRepo) IsAdminOrProducerUser(context.Context, int64) bool { return false }

func (r *otpDeviceTestRepo) UpdateUserLogin(context.Context, int64, string, time.Time) error {
	return nil
}

func (r *otpDeviceTestRepo) GetUserDeviceByDeviceID(_ context.Context, _ int64, id string) (bool, bool, error) {
	active, exists := r.active[id]
	return exists, active, nil
}

func (r *otpDeviceTestRepo) GetUserActivePlanLimits(context.Context, int64) repositories.DevicePlanLimits {
	return repositories.DevicePlanLimits{Name: "Free", MaxDevices: 1}
}

func (r *otpDeviceTestRepo) CountActiveUserDevices(context.Context, int64) (int64, error) {
	var count int64
	for _, active := range r.active {
		if active {
			count++
		}
	}
	return count, nil
}

func (r *otpDeviceTestRepo) ListUserDevices(context.Context, int64) ([]map[string]interface{}, error) {
	var devices []map[string]interface{}
	for id, active := range r.active {
		devices = append(devices, map[string]interface{}{"deviceId": id, "isActive": active})
	}
	return devices, nil
}

func (r *otpDeviceTestRepo) RevokeUserDevice(_ context.Context, _ int64, id string) error {
	r.active[id] = false
	return nil
}

func (r *otpDeviceTestRepo) UpsertUserDevice(_ context.Context, _ int64, input repositories.DeviceUpsertInput, _ time.Time) error {
	r.active[input.DeviceID] = true
	return nil
}

func TestVerifiedOTPReplacesOnlySelectedDevice(t *testing.T) {
	ctx := context.Background()
	const phone = "+919876543210"
	repo := &otpDeviceTestRepo{
		stubProducerUpgradeAuthRepo: stubProducerUpgradeAuthRepo{
			usersByPhone: map[string]map[string]interface{}{phone: {"id": int64(42), "phone": phone, "status": "ACTIVE"}},
		},
		active: map[string]bool{"old-phone": true, "inactive-tablet": false},
	}
	tokens := auth.NewTokenManager("test-secret-0123456789abcdef0123456789abcdef", time.Hour, 24*time.Hour)
	tokens.SetRefreshSessions(testRefreshSessions{})
	svc := NewAuthDomainService(repo, tokens, nil, nil, nil)
	otpKey := "otp:" + phone
	otps := testLoginOTPs{otpKey: "123456"}
	svc.otpStore = otps
	svc.deviceLoginStore = testDeviceLoginStore{}
	login := map[string]interface{}{
		"phone": phone, "otp": "000000", "deviceId": "new-phone", "supportsDeviceReplacement": true,
	}
	if res, err := svc.VerifyOTP(ctx, login); err == nil || res != nil {
		t.Fatalf("invalid OTP should be rejected: %v", err)
	}
	login["otp"] = "123456"
	res, err := svc.VerifyOTP(ctx, login)
	if err == nil || res != nil {
		t.Fatal("login must pause at the device limit")
	}
	status, _, data := ExtractServiceError(err)
	token, _ := data["deviceReplacementToken"].(string)
	devices, _ := data["devices"].([]map[string]interface{})
	if status != 403 || data["code"] != "DEVICE_LIMIT_REACHED" || token == "" ||
		len(devices) != 1 || devices[0]["deviceId"] != "old-phone" || !repo.active["old-phone"] || repo.active["new-phone"] {
		t.Fatal("expected only the active device and no device mutations")
	}
	if _, exists := otps[otpKey]; exists {
		t.Fatal("the OTP should already have been consumed")
	}

	replace := map[string]interface{}{"deviceReplacementToken": token, "deviceId": "other-phone", "replaceDeviceId": "old-phone"}
	if _, err := svc.VerifyOTP(ctx, replace); err == nil {
		t.Fatal("a different incoming device must be rejected")
	}
	replace["deviceId"] = "new-phone"
	replace["replaceDeviceId"] = "inactive-tablet"
	if _, err := svc.VerifyOTP(ctx, replace); err == nil {
		t.Fatal("an unlisted replacement target must be rejected")
	}
	replace["replaceDeviceId"] = "old-phone"
	res, err = svc.VerifyOTP(ctx, replace)
	if err != nil || repo.active["old-phone"] || !repo.active["new-phone"] {
		t.Fatalf("expected the verified phone to replace the selected device: %v", err)
	}
	for _, key := range []string{"accessToken", "refreshToken"} {
		claims, err := tokens.Parse(res[key].(string))
		if err != nil || claims.DeviceID != "new-phone" {
			t.Fatalf("%s was not bound to the incoming device: %v", key, err)
		}
	}
	if _, err := svc.VerifyOTP(ctx, replace); err == nil {
		t.Fatal("replacement token cannot be replayed")
	}
}
