package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Role string

const (
	RoleSuperAdmin        Role = "SUPER_ADMIN"
	RoleTenantAdmin       Role = "TENANT_ADMIN"
	RoleAdvertiserAdmin   Role = "ADVERTISER_ADMIN"
	RoleAdvertiserAnalyst Role = "ADVERTISER_ANALYST"
	RolePublisherAdmin    Role = "PUBLISHER_ADMIN"
	RolePublisherAnalyst  Role = "PUBLISHER_ANALYST"
	RoleCampaignManager   Role = "CAMPAIGN_MANAGER"
	RoleAdOps             Role = "AD_OPS"
	RoleFinance           Role = "FINANCE"
	RoleReviewer          Role = "REVIEWER"
	RoleViewer            Role = "VIEWER"
)

type Claims struct {
	UserID   string `json:"uid"`
	TenantID string `json:"tid"`
	Role     Role   `json:"role"`
	jwt.RegisteredClaims
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateToken(userID, tenantID string, role Role, secret string, duration time.Duration) (string, error) {
	claims := &Claims{
		UserID:   userID,
		TenantID: tenantID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
