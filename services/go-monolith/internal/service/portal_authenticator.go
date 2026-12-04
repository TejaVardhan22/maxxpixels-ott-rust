package service

import (
	"context"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/pkg/auth"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

const portalAuthenticatorIssuer = "MaxxPixels"

type portalAuthenticator struct {
	store repositories.PortalAuthenticatorStore
	box   cipher.AEAD
	limit httpx.RateLimitStore
}

type PortalAuthenticatorRequest struct {
	MFAChallenge      string `json:"mfaChallenge"`
	MFACode           string `json:"mfaCode"`
	AuthenticatorCode string `json:"authenticatorCode"`
	EnrollmentToken   string `json:"enrollmentToken"`
}

type PortalAuthenticatorStep struct {
	MFARequired      bool   `json:"mfaRequired"`
	Stage            string `json:"mfaStage"`
	Challenge        string `json:"mfaChallenge,omitempty"`
	EnrollmentToken  string `json:"enrollmentToken,omitempty"`
	AuthenticatorURI string `json:"authenticatorUri,omitempty"`
	ManualKey        string `json:"manualKey,omitempty"`
}

type portalEnrollment struct {
	Secret    []byte    `json:"s"`
	Expires   time.Time `json:"exp"`
	Challenge string    `json:"contact,omitempty"`
}

func (s *AuthDomainService) ConfigurePortalAuthenticator(store repositories.PortalAuthenticatorStore, key string) bool {
	if store == nil {
		return false
	}
	box, err := fieldcrypto.PortalCipher(key)
	if err != nil {
		return false
	}
	s.portalAuthenticator = &portalAuthenticator{store: store, box: box, limit: s.redis}
	return true
}

func authenticatorCounter(secret []byte, code string, now time.Time) (int64, bool) {
	if len(secret) != 20 || len(code) != 6 {
		return 0, false
	}
	step := now.Unix() / 30
	for _, counter := range [...]int64{step, step - 1, step + 1} {
		if counter >= 0 && subtle.ConstantTimeCompare([]byte(authenticatorCode(secret, counter)), []byte(code)) == 1 {
			return counter, true
		}
	}
	return 0, false
}

func authenticatorCode(secret []byte, counter int64) string {
	var message [8]byte
	binary.BigEndian.PutUint64(message[:], uint64(counter))
	// HMAC-SHA1 is the interoperable Google Authenticator TOTP default.
	mac := hmac.New(sha1.New, secret)
	_, _ = mac.Write(message[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(digest[offset:offset+4])&0x7fffffff)%1000000)
}

func (a *portalAuthenticator) newEnrollment(email, challenge string, aad []byte, now time.Time) (*PortalAuthenticatorStep, error) {
	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	defer clear(secret)
	pending, err := json.Marshal(portalEnrollment{Secret: secret, Expires: now.Add(5 * time.Minute), Challenge: challenge})
	if err != nil {
		return nil, err
	}
	defer clear(pending)
	manualKey := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)
	query := url.Values{"secret": {manualKey}, "issuer": {portalAuthenticatorIssuer}}
	uri := url.URL{Scheme: "otpauth", Host: "totp", Path: "/" + portalAuthenticatorIssuer + ":" + email, RawQuery: query.Encode()}
	stage := "enroll"
	if challenge != "" {
		stage = "contact"
	}
	return &PortalAuthenticatorStep{
		MFARequired:      true,
		Stage:            stage,
		Challenge:        challenge,
		ManualKey:        manualKey,
		AuthenticatorURI: uri.String(),
		EnrollmentToken:  base64.RawURLEncoding.EncodeToString(a.box.Seal(nil, nil, pending, aad)),
	}, nil
}

// VerifyPortalAuthenticator checks the portal authenticator after the handler validates the password and role.
func (s *AuthDomainService) VerifyPortalAuthenticator(ctx context.Context, userID int64, email, phone, deviceID, passwordHash, loginMethod string, in PortalAuthenticatorRequest) (*PortalAuthenticatorStep, error) {
	a := s.portalAuthenticator
	if a == nil || deviceID == "" || len(deviceID) > 256 {
		return nil, NewServiceError(http.StatusServiceUnavailable, "Authenticator sign-in is unavailable for this session")
	}
	sealed, err := a.store.GetPortalAuthenticator(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("read portal authenticator: %w", err)
	}
	adminEnrollment := loginMethod == auth.PortalAdminTOTP
	if sealed == nil && !adminEnrollment && phone == "" && s.repo != nil {
		// The account summary also resolves the legacy phone_number column.
		user, err := s.repo.GetUserSummaryByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		phone = bodyStr(user, "phone")
	}
	credentialAAD := fieldcrypto.PortalCredentialAAD(userID)
	enrollmentAAD := fmt.Appendf(nil, "portal-totp:enroll:%d:%q:%q:%q:%q", userID, email, phone, deviceID, passwordHash)
	if adminEnrollment {
		// Admin enrollment uses its own token scope because it has no contact challenge.
		enrollmentAAD = append(enrollmentAAD, ":admin"...)
	}
	now := time.Now().UTC()
	if sealed == nil && in.EnrollmentToken == "" {
		if adminEnrollment {
			return a.newEnrollment(email, "", enrollmentAAD, now)
		}
		challenge, err := s.PortalChallenge(ctx, userID, email, phone, deviceID, in.MFAChallenge, in.MFACode)
		if err != nil {
			return nil, err
		}
		return a.newEnrollment(email, challenge, enrollmentAAD, now)
	}
	if in.AuthenticatorCode == "" {
		if sealed != nil {
			return &PortalAuthenticatorStep{MFARequired: true, Stage: "authenticator"}, nil
		}
		return nil, BadRequestErr("Enter the code from your authenticator")
	}
	allowed, _, err := a.limit.AllowRate(ctx, fmt.Sprintf("portal-totp:%d", userID), 8, 5*time.Minute)
	if err != nil {
		return nil, NewServiceError(http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable")
	}
	if !allowed {
		return nil, NewServiceError(http.StatusTooManyRequests, "Too many authenticator attempts. Try again shortly.")
	}
	var secret []byte
	var contactChallenge string
	if sealed == nil {
		if len(in.EnrollmentToken) > 2048 {
			return nil, BadRequestErr("Enrollment expired. Start sign-in again.")
		}
		blob, err := base64.RawURLEncoding.DecodeString(in.EnrollmentToken)
		if err != nil {
			return nil, BadRequestErr("Enrollment expired. Start sign-in again.")
		}
		pending, err := a.box.Open(nil, nil, blob, enrollmentAAD)
		defer clear(pending)
		var enrollment portalEnrollment
		if err != nil || json.Unmarshal(pending, &enrollment) != nil || !now.Before(enrollment.Expires) {
			return nil, BadRequestErr("Enrollment expired. Start sign-in again.")
		}
		secret = enrollment.Secret
		contactChallenge = enrollment.Challenge
	} else {
		secret, err = a.box.Open(nil, nil, sealed, credentialAAD)
		if err != nil {
			return nil, NewServiceError(http.StatusServiceUnavailable, "Authenticator sign-in is temporarily unavailable")
		}
	}
	defer clear(secret)
	counter, ok := authenticatorCounter(secret, in.AuthenticatorCode, now)
	if !ok {
		return nil, UnauthorizedErr("Invalid or expired authenticator code")
	}
	if sealed == nil {
		if contactChallenge != "" {
			if in.MFAChallenge != contactChallenge {
				return nil, BadRequestErr("Enter the verification code sent to your account contact")
			}
			if _, err := s.PortalChallenge(ctx, userID, email, phone, deviceID, contactChallenge, in.MFACode); err != nil {
				return nil, err
			}
		}
		ok, err = a.store.EnrollPortalAuthenticator(ctx, userID, a.box.Seal(nil, nil, secret, credentialAAD), counter)
	} else {
		ok, err = a.store.ConsumePortalAuthenticatorCounter(ctx, userID, counter)
	}
	if err != nil {
		return nil, fmt.Errorf("commit portal authenticator verification: %w", err)
	}
	if !ok {
		return nil, UnauthorizedErr("Use a new authenticator code")
	}
	return nil, nil
}
