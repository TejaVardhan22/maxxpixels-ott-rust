package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

const deviceReplacementTTL = 5 * time.Minute

type deviceLoginStore interface {
	Get(context.Context, string) (string, bool)
	SetNX(context.Context, string, any, time.Duration) (bool, error)
	GetDel(context.Context, string) (string, error)
}

type otpDeviceReplacement struct {
	UserID    int64
	Device    repositories.DeviceUpsertInput
	DeviceIDs []string
}

func expiredDeviceReplacement() error {
	return NewServiceJSONError(409, map[string]interface{}{
		"code":    "DEVICE_REPLACEMENT_EXPIRED",
		"message": "Request a new code to continue signing in.",
	})
}

func (s *AuthDomainService) offerOTPDeviceReplacement(ctx context.Context, userID int64, input repositories.DeviceUpsertInput, deviceErr error) error {
	status, _, payload := ExtractServiceError(deviceErr)
	if payload["code"] != "DEVICE_LIMIT_REACHED" || s.deviceLoginStore == nil {
		return deviceErr
	}
	devices, _ := payload["devices"].([]map[string]interface{})
	challenge := otpDeviceReplacement{UserID: userID, Device: input}
	for _, device := range devices {
		if id := bodyStr(device, "deviceId"); id != "" && id != input.DeviceID {
			challenge.DeviceIDs = append(challenge.DeviceIDs, id)
		}
	}
	if len(challenge.DeviceIDs) == 0 {
		return deviceErr
	}

	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(random[:])
	data, err := json.Marshal(challenge)
	if err != nil {
		return err
	}
	if stored, err := s.deviceLoginStore.SetNX(ctx, "otp-device:"+token, data, deviceReplacementTTL); err != nil || !stored {
		return NewServiceError(503, "Unable to continue sign-in. Request a new verification code.")
	}
	payload["deviceReplacementToken"] = token
	return NewServiceJSONError(status, payload)
}

func (s *AuthDomainService) completeOTPDeviceReplacement(ctx context.Context, token string, body map[string]interface{}) (map[string]interface{}, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 || s.deviceLoginStore == nil {
		return nil, expiredDeviceReplacement()
	}
	key := "otp-device:" + token
	raw, ok := s.deviceLoginStore.Get(ctx, key)
	var challenge otpDeviceReplacement
	if !ok || json.Unmarshal([]byte(raw), &challenge) != nil {
		return nil, expiredDeviceReplacement()
	}
	replaceID := bodyStr(body, "replaceDeviceId")
	if bodyStr(body, "deviceId") != challenge.Device.DeviceID || !slices.Contains(challenge.DeviceIDs, replaceID) {
		return nil, BadRequestErr("Choose a listed device to sign out.")
	}

	now := time.Now().UTC()
	err = s.repo.WithUserDeviceLock(ctx, challenge.UserID, func(repo repositories.AuthAccountRepository) error {
		user, err := repo.GetUserSummaryByID(ctx, challenge.UserID)
		if err != nil {
			return err
		}
		if !AccountAllowsLogin(bodyStr(user, "status")) || repo.IsProducerOnlyUser(ctx, challenge.UserID) {
			return UnauthorizedErr("This account cannot sign in.")
		}
		consumed, err := s.deviceLoginStore.GetDel(ctx, key)
		if err != nil {
			return fmt.Errorf("consume OTP device replacement: %w", err)
		}
		if consumed != raw {
			return expiredDeviceReplacement()
		}
		return upsertLoginDevice(ctx, repo, challenge.UserID, challenge.Device, now, true, replaceID)
	})
	if err != nil {
		status, _, payload := ExtractServiceError(err)
		if status == 403 && payload["code"] == "DEVICE_LIMIT_REACHED" {
			return nil, expiredDeviceReplacement()
		}
		return nil, err
	}
	return s.issueViewerOTPSession(ctx, challenge.UserID, challenge.Device.DeviceID, false, false)
}
