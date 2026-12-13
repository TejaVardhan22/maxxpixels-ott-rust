package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

type ctxKey string

const claimsCtxKey ctxKey = "maxx_jwt_claims"

// Claims matches Rust's JWT claims structure so tokens minted by Rust or Go are 100% interchangeable.
type Claims struct {
	Sub            string   `json:"sub"`
	UserID         int64    `json:"userId,omitempty"`
	Email          string   `json:"email,omitempty"`
	Phone          string   `json:"phone,omitempty"`
	Roles          []string `json:"roles,omitempty"`
	TokenType      string   `json:"tokenType,omitempty"`
	SessionID      string   `json:"sid,omitempty"`
	DeviceID       string   `json:"deviceId,omitempty"`
	DeviceAuthTime int64    `json:"deviceAuthTime,omitempty"`
	LoginMethod    string   `json:"loginMethod,omitempty"`
	jwt.RegisteredClaims
}

const (
	PortalTOTP             = "portal-totp"
	PortalAdminTOTP        = "portal-admin-totp"
	PortalProducerTOTP     = "portal-producer-totp"
	PortalProducerPassword = "portal-producer-password"
	PortalAccessTTL        = 15 * time.Minute
	PortalRefreshTTL       = 12 * time.Hour
)

func IsPortalLoginMethod(method string) bool {
	return method == PortalTOTP || method == PortalAdminTOTP || IsProducerPortalLoginMethod(method)
}

func IsProducerPortalLoginMethod(method string) bool {
	return method == PortalProducerTOTP || method == PortalProducerPassword
}

func (c *Claims) ParsedUserID() (int64, error) {
	if c.UserID > 0 {
		return c.UserID, nil
	}
	return strconv.ParseInt(c.Sub, 10, 64)
}

func (c *Claims) AuthenticatedAt() time.Time {
	if c.DeviceAuthTime > 0 {
		return time.Unix(0, c.DeviceAuthTime)
	}
	if c.IssuedAt != nil {
		return c.IssuedAt.Time
	}
	return time.Time{}
}

func (c *Claims) IsAdmin() bool {
	for _, r := range c.Roles {
		up := strings.ToUpper(strings.TrimSpace(r))
		if up == "ADMIN" || up == "ROLE_ADMIN" || up == "SUPER_ADMIN" || up == "ROLE_SUPER_ADMIN" {
			return true
		}
	}
	return false
}

type RefreshSessions interface {
	CreateRefreshSession(ctx context.Context, userID int64, sessionID, tokenHash string, expiresAt time.Time) error
	RotateRefreshSession(ctx context.Context, userID int64, sessionID, previousHash, nextHash string) (bool, error)
	RevokeRefreshSession(ctx context.Context, userID int64, sessionID string) error
}

type AccessRevocations interface {
	RevokeAccessCredential(ctx context.Context, id string, ttl time.Duration) error
	AccessCredentialRevoked(ctx context.Context, id string) (bool, error)
}

var (
	ErrInvalidRefresh     = errors.New("invalid refresh session")
	ErrSessionRevoked     = errors.New("session revoked")
	ErrDeviceRevoked      = errors.New("device revoked")
	ErrAccountUnavailable = errors.New("account unavailable")
)

type TokenManager struct {
	refreshSessions   RefreshSessions
	accessRevocations AccessRevocations
	secret            []byte
	accessTTL         time.Duration
	refreshTTL        time.Duration
}

func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (tm *TokenManager) SetRefreshSessions(sessions RefreshSessions) {
	tm.refreshSessions = sessions
}

func (tm *TokenManager) SetAccessRevocations(store AccessRevocations) {
	tm.accessRevocations = store
}

func (tm *TokenManager) RevokeAccessToken(ctx context.Context, claims *Claims) error {
	if tm.accessRevocations == nil || claims.ID == "" || claims.ExpiresAt == nil {
		return nil
	}
	if ttl := time.Until(claims.ExpiresAt.Time); ttl > 0 {
		return tm.accessRevocations.RevokeAccessCredential(ctx, claims.ID, ttl)
	}
	return nil
}

func (tm *TokenManager) SignAccessToken(userID int64, email, phone string, roles []string) (string, error) {
	return tm.SignAccessTokenWithTTL(userID, email, phone, roles, tm.accessTTL)
}

func (tm *TokenManager) SignAccessTokenWithTTL(userID int64, email, phone string, roles []string, ttl time.Duration) (string, error) {
	return tm.SignDeviceAccessToken(userID, email, phone, roles, "", ttl)
}

func (tm *TokenManager) SignDeviceAccessToken(userID int64, email, phone string, roles []string, deviceID string, ttl time.Duration) (string, error) {
	return tm.SignDeviceAccessTokenAt(userID, email, phone, roles, deviceID, ttl, time.Now())
}

func (tm *TokenManager) SignDeviceAccessTokenAt(userID int64, email, phone string, roles []string, deviceID string, ttl time.Duration, authenticatedAt time.Time, loginMethod ...string) (string, error) {
	if len(tm.secret) == 0 {
		return "", errors.New("JWT signing secret missing")
	}
	if ttl <= 0 {
		ttl = tm.accessTTL
	}
	now := time.Now().UTC()
	claims := Claims{
		Sub:            strconv.FormatInt(userID, 10),
		UserID:         userID,
		Email:          email,
		Phone:          phone,
		Roles:          roles,
		TokenType:      "access",
		DeviceID:       deviceID,
		DeviceAuthTime: authenticatedAt.UnixNano(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			ID:        rand.Text(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	if len(loginMethod) != 0 {
		claims.LoginMethod = loginMethod[0]
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(tm.secret)
}

func (tm *TokenManager) IssueRefreshToken(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	return tm.IssueDeviceRefreshToken(ctx, userID, "", ttl)
}

func (tm *TokenManager) IssueDeviceRefreshToken(ctx context.Context, userID int64, deviceID string, ttl time.Duration, loginMethod ...string) (string, error) {
	if tm.refreshSessions == nil || len(tm.secret) == 0 {
		return "", errors.New("refresh sessions unavailable")
	}
	if ttl <= 0 {
		ttl = tm.refreshTTL
	}
	expiry := time.Now().Add(ttl).Truncate(time.Second)
	sessionID := rand.Text()
	method := ""
	if len(loginMethod) != 0 {
		method = loginMethod[0]
	}
	token, err := tm.signRefresh(userID, sessionID, deviceID, expiry, time.Now(), method)
	if err != nil {
		return "", err
	}
	if err := tm.refreshSessions.CreateRefreshSession(ctx, userID, sessionID, refreshHash(token), expiry); err != nil {
		return "", err
	}
	return token, nil
}

func (tm *TokenManager) signRefresh(userID int64, sessionID, deviceID string, expiry, authenticatedAt time.Time, loginMethod string) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		Sub: strconv.FormatInt(userID, 10), UserID: userID, TokenType: "refresh", SessionID: sessionID, DeviceID: deviceID, DeviceAuthTime: authenticatedAt.UnixNano(), LoginMethod: loginMethod,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: strconv.FormatInt(userID, 10), ID: rand.Text(),
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expiry),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(tm.secret)
}

func refreshHash(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func (tm *TokenManager) RotateRefreshToken(ctx context.Context, raw string) (string, error) {
	claims, err := tm.Parse(raw)
	if err != nil || claims.TokenType != "refresh" || claims.SessionID == "" {
		return "", ErrInvalidRefresh
	}
	uid, err := claims.ParsedUserID()
	if err != nil || uid <= 0 {
		return "", ErrInvalidRefresh
	}
	if tm.refreshSessions == nil {
		return "", errors.New("refresh sessions unavailable")
	}
	token, err := tm.signRefresh(uid, claims.SessionID, claims.DeviceID, claims.ExpiresAt.Time, claims.AuthenticatedAt(), claims.LoginMethod)
	if err != nil {
		return "", err
	}
	rotated, err := tm.refreshSessions.RotateRefreshSession(ctx, uid, claims.SessionID, refreshHash(raw), refreshHash(token))
	if err != nil {
		return "", err
	}
	if !rotated {
		return "", ErrInvalidRefresh
	}
	return token, nil
}

func (tm *TokenManager) RevokeRefreshToken(ctx context.Context, raw string) error {
	claims, err := tm.Parse(raw)
	if err != nil || claims.TokenType != "refresh" || claims.SessionID == "" {
		return nil
	}
	uid, err := claims.ParsedUserID()
	if err != nil || uid <= 0 {
		return nil
	}
	if tm.refreshSessions == nil {
		return errors.New("refresh sessions unavailable")
	}
	return tm.refreshSessions.RevokeRefreshSession(ctx, uid, claims.SessionID)
}

func (tm *TokenManager) Parse(tokenStr string) (*Claims, error) {
	if len(tm.secret) == 0 {
		return nil, errors.New("JWT signing secret missing")
	}
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		return tm.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.Sub == "" {
		claims.Sub = claims.Subject
	}
	return claims, nil
}

func (tm *TokenManager) ParseAccess(tokenStr string) (*Claims, error) {
	claims, err := tm.Parse(tokenStr)
	if err != nil || claims.TokenType != "access" {
		return nil, errors.New("invalid access token")
	}
	return claims, nil
}

func FromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(claimsCtxKey).(*Claims)
	return c, ok && c != nil
}

func extractBearer(r *http.Request) string {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	header := strings.TrimSpace(r.Header.Get("User-Token"))
	if len(header) > 7 && strings.EqualFold(header[:7], "Bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return header
}

func (tm *TokenManager) RequestAccessClaims(r *http.Request) (*Claims, error) {
	return tm.ParseAccess(extractBearer(r))
}

// CheckDeviceAccess validates the device associated with a signed access token.
func (tm *TokenManager) CheckDeviceAccess(check func(context.Context, int64, string, time.Time) error, account ...func(context.Context, int64, time.Time) error) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if httpx.IsCredentialRoute(r) {
				next.ServeHTTP(w, r)
				return
			}
			if raw := extractBearer(r); raw != "" {
				claims, err := tm.ParseAccess(raw)
				if err == nil {
					if tm.accessRevocations != nil && claims.ID != "" {
						revoked, err := tm.accessRevocations.AccessCredentialRevoked(r.Context(), claims.ID)
						if revoked {
							httpx.Error(w, http.StatusUnauthorized, "This session has been signed out", "SESSION_REVOKED")
							return
						}
						if err != nil && claims.DeviceID == "" {
							httpx.Error(w, http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable", "AUTH_UNAVAILABLE")
							return
						}
					}
					uid, subjectErr := claims.ParsedUserID()
					if subjectErr != nil || uid <= 0 {
						httpx.Error(w, http.StatusUnauthorized, "This account is unavailable", "ACCOUNT_UNAVAILABLE")
						return
					}
					if len(account) != 0 {
						if err := account[0](r.Context(), uid, claims.AuthenticatedAt()); errors.Is(err, ErrSessionRevoked) {
							httpx.Error(w, http.StatusUnauthorized, "This session has been signed out", "SESSION_REVOKED")
							return
						} else if errors.Is(err, ErrAccountUnavailable) {
							httpx.Error(w, http.StatusUnauthorized, "This account is unavailable", "ACCOUNT_UNAVAILABLE")
							return
						} else if err != nil {
							httpx.Error(w, http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable", "AUTH_UNAVAILABLE")
							return
						}
					}
					if claims.DeviceID != "" {
						err := check(r.Context(), uid, claims.DeviceID, time.Unix(0, claims.DeviceAuthTime))
						if errors.Is(err, ErrDeviceRevoked) {
							httpx.Error(w, http.StatusUnauthorized, "This device has been signed out", "DEVICE_REVOKED")
							return
						}
						if err != nil {
							httpx.Error(w, http.StatusServiceUnavailable, "Sign-in verification is temporarily unavailable", "AUTH_UNAVAILABLE")
							return
						}
					}
					r = r.WithContext(context.WithValue(r.Context(), claimsCtxKey, claims))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (tm *TokenManager) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := extractBearer(r)
		if raw == "" {
			httpx.Error(w, http.StatusUnauthorized, "Missing Authorization header", "UNAUTHORIZED")
			return
		}
		claims, err := tm.ParseAccess(raw)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "Invalid or expired token", "UNAUTHORIZED")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsCtxKey, claims)))
	})
}

func (tm *TokenManager) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if raw := extractBearer(r); raw != "" {
			if claims, err := tm.ParseAccess(raw); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), claimsCtxKey, claims))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := FromContext(r.Context())
		if !ok || !claims.IsAdmin() {
			httpx.Error(w, http.StatusForbidden, "Admin access required", "FORBIDDEN")
			return
		}
		next.ServeHTTP(w, r)
	})
}
