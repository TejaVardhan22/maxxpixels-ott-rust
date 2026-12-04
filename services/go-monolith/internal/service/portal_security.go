package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"golang.org/x/crypto/bcrypt"
)

func portalPasswordHash(password string) ([]byte, error) {
	if utf8.RuneCountInString(password) < 15 || len(password) > 72 {
		return nil, BadRequestErr("Use at least 15 characters and at most 72 bytes for portal passwords")
	}
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

func ViewerLoginRoles(roles []string) []string {
	viewer := make([]string, 0, len(roles))
	for _, role := range roles {
		if !httpx.PortalRole(role) {
			viewer = append(viewer, role)
		}
	}
	return viewer
}

func hasPortalRole(roles []string) bool {
	for _, role := range roles {
		if httpx.PortalRole(role) {
			return true
		}
	}
	return false
}

func (s *UserService) IsActiveAccount(ctx context.Context, userID int64) bool {
	u, err := s.GetProfile(ctx, userID)
	return err == nil && u != nil && AccountAllowsLogin(u.Status)
}

func (p SecurityPolicy) PortalIPRestricted(roles []string) bool {
	for _, role := range roles {
		if !httpx.PortalRole(role) {
			continue
		}
		if strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(role)), "ROLE_") != "PRODUCER" {
			return true
		}
	}
	return false
}

func (p SecurityPolicy) AllowsProducerPassword(roles []string) bool {
	return httpx.IsProducerOnlyPortalAccount(roles) && !p.producerMFARequired()
}

func (p SecurityPolicy) producerMFARequired() bool {
	if p.producerMFAOverride != nil {
		return *p.producerMFAOverride
	}
	return p.EnforceMFAProducer
}

// CheckPortalAccess rechecks current account and role state for existing portal sessions.
func (s *UserService) CheckPortalAccess(r *http.Request, claims jwt.MapClaims) ([]string, bool) {
	method, _ := claims["loginMethod"].(string)
	if !auth.IsPortalLoginMethod(method) {
		return nil, false
	}
	sub, err := claims.GetSubject()
	if err != nil {
		return nil, false
	}
	id, err := strconv.ParseInt(sub, 10, 64)
	if err != nil || id <= 0 {
		return nil, false
	}
	u, err := s.GetProfile(r.Context(), id)
	if err != nil || u == nil || !AccountAllowsLogin(u.Status) {
		return nil, false
	}
	roles, err := s.GetRoles(r.Context(), id)
	if err != nil {
		return nil, false
	}
	var policyUserID int64
	if method == auth.PortalProducerPassword {
		policyUserID = id
	}
	policy := s.GetProducerSecurityPolicy(r.Context(), policyUserID)
	if method == auth.PortalProducerPassword && !policy.AllowsProducerPassword(roles) {
		return nil, false
	}
	if policy.PortalIPRestricted(roles) && !IsIPAllowedByCIDR(httpx.ClientIP(r), policy.AllowedIPCIDRBlocks) {
		return nil, false
	}
	switch method {
	case auth.PortalProducerTOTP, auth.PortalProducerPassword:
		roles = httpx.ProducerSessionRoles(roles)
	case auth.PortalTOTP:
		roles = httpx.LegacyPortalRoles(roles)
	}
	return roles, true
}

var portalChallengeID = regexp.MustCompile(`^[A-Z2-7]{26,128}$`)

// PortalChallenge requires a second factor after password authentication.
func (s *AuthDomainService) PortalChallenge(ctx context.Context, userID int64, email, phone, deviceID, challenge, code string) (string, error) {
	if s.otpStore == nil {
		return "", NewServiceError(http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable")
	}
	if challenge != "" {
		if !portalChallengeID.MatchString(challenge) || len(code) != 6 {
			return "", BadRequestErr("Enter the six-digit sign-in code")
		}
		result, err := s.otpStore.ConsumeLoginOTP(ctx, portalChallengeKey(userID, email, deviceID, challenge), code)
		if err != nil {
			return "", NewServiceError(http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable")
		}
		if result != "verified" {
			return "", UnauthorizedErr("Invalid or expired sign-in code")
		}
		return "", nil
	}
	allowed, _, err := s.redis.AllowRate(ctx, fmt.Sprintf("portal-mfa:%d", userID), 3, 5*time.Minute)
	if err != nil {
		return "", NewServiceError(http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable")
	}
	if !allowed {
		return "", NewServiceError(http.StatusTooManyRequests, "Too many sign-in code requests. Try again shortly.")
	}
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code = fmt.Sprintf("%06d", value.Int64())
	challenge = rand.Text()
	if err := s.otpStore.StoreLoginOTP(ctx, portalChallengeKey(userID, email, deviceID, challenge), code, 5*time.Minute); err != nil {
		return "", NewServiceError(http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable")
	}
	address, err := mail.ParseAddress(email)
	if err == nil && address.Address == email && s.portalEmail != nil && s.portalEmail.Enabled() && !strings.HasSuffix(email, "@studio.maxxpixels.com") {
		deliveryCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		if s.portalEmail.SendSecure(deliveryCtx, email, "Your MaxxPixels sign-in code", "Your sign-in code is "+code+". It expires in five minutes.") == nil {
			return challenge, nil
		}
	} else if strings.HasSuffix(email, "@studio.maxxpixels.com") {
		// Studio login aliases have no mailbox. Existing studio accounts use their provisioned number.
		if _, digits, ok := NormalizeIndianPhone(phone); ok && s.sendSmsOTPMsg91(ctx, digits, code) == "MSG91" {
			return challenge, nil
		}
	}
	return "", NewServiceError(http.StatusServiceUnavailable, "Unable to deliver the sign-in code to the account's contact")
}

func portalChallengeKey(userID int64, email, deviceID, challenge string) string {
	return fmt.Sprintf("portal-otp:%d:%s:%s:%s", userID, email, deviceID, challenge)
}
