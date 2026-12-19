package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ProfileEmailChangeRequest struct {
	Email     string `json:"email"`
	Challenge string `json:"challenge"`
	Code      string `json:"code"`
}

func profileEmailChallengeKey(userID int64, deviceID, previous, next, challenge string) string {
	bound := fmt.Appendf(nil, "%d:%q:%q:%q:%s", userID, deviceID, previous, next, challenge)
	return fmt.Sprintf("profile-email:%x", sha256.Sum256(bound))
}

func (s *AuthDomainService) ChangeProfileEmail(ctx context.Context, userID int64, deviceID string, in ProfileEmailChangeRequest) (map[string]interface{}, error) {
	if userID <= 0 {
		return nil, UnauthorizedErr("Sign in to update your email address")
	}
	next := strings.ToLower(strings.TrimSpace(in.Email))
	if len(next) > 254 || strings.ContainsAny(next, "\r\n") || strings.HasSuffix(next, "@studio.maxxpixels.com") {
		return nil, BadRequestErr("Enter a valid email address")
	}
	addr, err := mail.ParseAddress(next)
	if err != nil || addr.Address != next {
		return nil, BadRequestErr("Enter a valid email address")
	}
	user, err := s.repo.GetUserSummaryByID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && (user == nil || !AccountAllowsLogin(bodyStr(user, "status")))) {
		return nil, UnauthorizedErr("Account is unavailable")
	}
	if err != nil {
		return nil, err
	}
	roles, err := s.repo.GetUserRoleNames(ctx, userID)
	if err != nil {
		return nil, err
	}
	if hasPortalRole(roles) {
		return nil, ForbiddenErr("Portal sign-in addresses are managed by your administrator")
	}
	previous := strings.ToLower(bodyStr(user, "email"))
	if previous == next {
		return nil, BadRequestErr("Enter a different email address")
	}
	if s.otpStore == nil {
		return nil, NewServiceError(http.StatusServiceUnavailable, "Email verification is temporarily unavailable")
	}
	if in.Challenge != "" || in.Code != "" {
		if !portalChallengeID.MatchString(in.Challenge) || len(in.Code) != 6 {
			return nil, BadRequestErr("Enter the six-digit verification code")
		}
		result, err := s.otpStore.ConsumeLoginOTP(ctx, profileEmailChallengeKey(userID, deviceID, previous, next, in.Challenge), in.Code)
		if err != nil {
			return nil, NewServiceErrorWithCause(http.StatusServiceUnavailable, "Email verification is temporarily unavailable", err)
		}
		if result != "verified" {
			return nil, BadRequestErr("Verification code is invalid or expired")
		}
		updated, err := s.repo.SetVerifiedUserEmail(ctx, userID, previous, next)
		if err != nil {
			return nil, err
		}
		if !updated {
			return nil, ConflictErr("The email address could not be changed. Request a new code to try again.")
		}
		return map[string]interface{}{"email": next}, nil
	}

	if s.portalEmail == nil || !s.portalEmail.Enabled() {
		return nil, NewServiceError(http.StatusServiceUnavailable, "Email verification is temporarily unavailable")
	}
	for _, rateKey := range []string{fmt.Sprintf("profile-email-send:user:%d", userID), fmt.Sprintf("profile-email-send:destination:%x", sha256.Sum256([]byte(next)))} {
		allowed, _, err := s.redis.AllowRate(ctx, rateKey, 3, 10*time.Minute)
		if err != nil {
			return nil, NewServiceErrorWithCause(http.StatusServiceUnavailable, "Email verification is temporarily unavailable", err)
		}
		if !allowed {
			return nil, NewServiceError(http.StatusTooManyRequests, "Too many code requests. Try again shortly.")
		}
	}
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return nil, err
	}
	code, challenge := fmt.Sprintf("%06d", value.Int64()), rand.Text()
	key := profileEmailChallengeKey(userID, deviceID, previous, next, challenge)
	const expiry = 5 * time.Minute
	if err := s.otpStore.StoreLoginOTP(ctx, key, code, expiry); err != nil {
		return nil, NewServiceErrorWithCause(http.StatusServiceUnavailable, "Email verification is temporarily unavailable", err)
	}
	deliveryCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if err := s.portalEmail.SendSecure(deliveryCtx, next, "Verify your new MaxxPixels email address", "Your verification code is "+code+". It expires in five minutes."); err != nil {
		return nil, NewServiceErrorWithCause(http.StatusServiceUnavailable, "Unable to deliver the verification code", err)
	}
	return map[string]interface{}{"challenge": challenge, "expiresInSeconds": int(expiry.Seconds())}, nil
}
