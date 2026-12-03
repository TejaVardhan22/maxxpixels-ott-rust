package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

var sensitiveTechIndicators = []string{
	"sqlstate",
	"sql:",
	"pq:",
	"gorm",
	"postgres",
	"pgx",
	"redis",
	"dial tcp",
	"connection refused",
	"unexpected eof",
	"panic",
	"runtime error",
	"nil pointer",
	"goroutine",
	"stack trace",
	"bunny",
	"razorpay",
	"firebase",
	"fcm",
	"smtp",
	"jwt_secret",
	"secret_key",
	"client_secret",
	"signing method",
	"dsn=",
	"password_hash",
	"password=",
	"password:",
	"credential",
	"127.0.0.1",
	"localhost",
	"maxxpixels-",
	"/opt/",
	"/var/",
	"json:",
	"unmarshal",
	"strconv",
	"invalid syntax",
	"no rows",
	"record not found",
	"duplicate key",
	"foreign key",
	"violates",
	"relation \"",
	"column \"",
	"syntax error",
	"context deadline",
	"i/o timeout",
	"tls:",
	"http:",
	"gateway",
	"nginx",
	"cloudflare",
}

// NewErrorRef generates a short opaque correlation ID (e.g., ERR-7F3A9C) for user support and log lookup.
func NewErrorRef() string {
	var b [3]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "ERR-000000"
	}
	return "ERR-" + strings.ToUpper(hex.EncodeToString(b[:]))
}

// ContainsSensitiveTechDetail returns true if msg appears to leak DB, infra, vendor, or runtime internals.
func ContainsSensitiveTechDetail(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return false
	}
	if strings.Contains(lower, "<!doctype") || strings.Contains(lower, "<html") {
		return true
	}
	for _, ind := range sensitiveTechIndicators {
		if strings.Contains(lower, ind) {
			return true
		}
	}
	return false
}

// FriendlyMessageForStatus maps HTTP status codes to plain, non-technical end-user messages.
func FriendlyMessageForStatus(status int) string {
	switch status {
	case 400, 422:
		return "Please check your input and try again."
	case 401:
		return "Please sign in to continue."
	case 403:
		return "You don't have permission to perform this action."
	case 404:
		return "The requested item could not be found."
	case 409:
		return "This request conflicts with existing data. Please refresh and try again."
	case 429:
		return "Too many requests right now. Please wait a moment and try again."
	default:
		if status >= 500 || status <= 0 {
			return "Something went wrong on our end. Please try again shortly."
		}
		return "Unable to complete your request right now. Please try again."
	}
}

// SanitizePublicError ensures internal/technical/vendor errors are never exposed to end users or producers.
// For 5xx responses, it always returns a generic friendly message.
// For 4xx responses, intentional business messages pass through unless empty or technical.
func SanitizePublicError(status int, raw string) string {
	if status >= 500 || status <= 0 {
		return FriendlyMessageForStatus(status)
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || ContainsSensitiveTechDetail(trimmed) {
		return FriendlyMessageForStatus(status)
	}
	return trimmed
}
