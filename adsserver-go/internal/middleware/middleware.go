package middleware

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"adsserver-go/internal/auth"
	"adsserver-go/internal/tenant"
	"adsserver-go/pkg/logger"
	"adsserver-go/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// AuthMiddleware validates the JWT token from the Authorization header.
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "Missing Authorization header")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				response.Error(w, http.StatusUnauthorized, "Invalid Authorization header format")
				return
			}

			claims, err := auth.ValidateToken(parts[1], jwtSecret)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid or expired token")
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(ctx, tenant.TenantIDKey, claims.TenantID)
			ctx = context.WithValue(ctx, tenant.UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, tenant.UserRoleKey, string(claims.Role))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles enforces RBAC.
func RequireRoles(allowedRoles ...auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRoleStr := tenant.GetUserRole(r.Context())
			if userRoleStr == "" {
				response.Error(w, http.StatusForbidden, "Role not identified")
				return
			}

			role := auth.Role(userRoleStr)
			isAllowed := false
			for _, allowed := range allowedRoles {
				if role == allowed {
					isAllowed = true
					break
				}
			}

			if !isAllowed {
				response.Error(w, http.StatusForbidden, "Insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// APIKeyMiddleware authenticates server-to-server requests using an API Key.
func APIKeyMiddleware(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				response.Error(w, http.StatusUnauthorized, "Missing API Key")
				return
			}

			// Hash the key using SHA-256 (matches DB hashed_key)
			hasher := sha256.New()
			hasher.Write([]byte(apiKey))
			hashedKey := hex.EncodeToString(hasher.Sum(nil))

			var dbTenantID string
			var roles []string

			err := pool.QueryRow(r.Context(),
				"SELECT tenant_id, roles FROM api_keys WHERE hashed_key = $1 AND (expires_at IS NULL OR expires_at > NOW())",
				hashedKey,
			).Scan(&dbTenantID, &roles)

			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid or expired API Key")
				return
			}

			// Inject tenant and role
			ctx := r.Context()
			ctx = context.WithValue(ctx, tenant.TenantIDKey, dbTenantID)
			ctx = context.WithValue(ctx, tenant.UserRoleKey, strings.Join(roles, ","))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// HMACVerificationMiddleware verifies request payload signature.
func HMACVerificationMiddleware(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			signature := r.Header.Get("X-Signature")
			if signature == "" {
				response.Error(w, http.StatusUnauthorized, "Missing signature header")
				return
			}

			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				response.Error(w, http.StatusBadRequest, "Failed to read request body")
				return
			}
			// Restore request body for subsequent readers
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			mac := hmac.New(sha256.New, secret)
			mac.Write(bodyBytes)
			expectedSig := hex.EncodeToString(mac.Sum(nil))

			if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
				response.Error(w, http.StatusUnauthorized, "Invalid HMAC signature")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RateLimiterMiddleware implements a sliding window rate limiter in Redis.
func RateLimiterMiddleware(rdb *redis.Client, rateLimit int, windowSecs int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rdb == nil {
				next.ServeHTTP(w, r)
				return
			}

			// Create a rate limiting key based on IP or Tenant ID
			identifier := r.RemoteAddr
			if tenantID := tenant.GetTenantID(r.Context()); tenantID != "" {
				identifier = tenantID
			}

			key := "rate:" + identifier + ":" + r.URL.Path
			now := time.Now().UnixNano()
			windowStart := now - int64(windowSecs)*int64(time.Second)

			// Clean expired log members and add the new member
			pipe := rdb.TxPipeline()
			pipe.ZRemRangeByScore(r.Context(), key, "0", strconv.FormatInt(windowStart, 10))
			pipe.ZAdd(r.Context(), key, redis.Z{Score: float64(now), Member: strconv.FormatInt(now, 10)})
			pipe.ZCard(r.Context(), key)
			pipe.Expire(r.Context(), key, time.Duration(windowSecs)*time.Second)

			cmds, err := pipe.Exec(r.Context())
			if err != nil {
				logger.Error("Rate limiter redis failure", err)
				next.ServeHTTP(w, r)
				return
			}

			card, ok := cmds[2].(*redis.IntCmd)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			if card.Val() > int64(rateLimit) {
				response.Error(w, http.StatusTooManyRequests, "Rate limit exceeded")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// CORSMiddleware handles cross-origin requests.
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Tenant-ID, X-API-Key, X-Signature")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
