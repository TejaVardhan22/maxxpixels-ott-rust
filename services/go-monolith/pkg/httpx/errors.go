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
	case 502:
		return "A required service is temporarily unavailable. Please try again shortly."
	case 503:
		return "Service is temporarily unavailable. Please try again shortly."
	case 504:
		return "The request timed out. Please try again."
	case 429:
		return "Too many requests right now. Please wait a moment and try again."
	default:
		if status >= 500 || status <= 0 {
			return "Something went wrong on our end. Please try again shortly."
		}
		return "Unable to complete your request right now. Please try again."
	}
}

// Only exact, reviewed messages may leave the server for 5xx errors.
var publicServerErrors = map[string]string{
	"Unable to prepare playback media":                             "PLAYBACK_UNAVAILABLE",
	"Unable to prepare the playback URL":                           "PLAYBACK_UNAVAILABLE",
	"Payment verification is unavailable":                          "PAYMENT_UNAVAILABLE",
	"Unable to check payment status":                               "PAYMENT_UNAVAILABLE",
	"Unable to create payment order":                               "PAYMENT_UNAVAILABLE",
	"Refund verification delivery is unavailable":                  "REFUND_UNAVAILABLE",
	"Refund verification is unavailable":                           "REFUND_UNAVAILABLE",
	"Could not deliver the refund verification code":               "REFUND_UNAVAILABLE",
	"Unable to process refund":                                     "REFUND_UNAVAILABLE",
	"Email verification is temporarily unavailable":                "VERIFICATION_UNAVAILABLE",
	"Unable to deliver the verification code":                      "VERIFICATION_UNAVAILABLE",
	"Authenticator sign-in is temporarily unavailable":             "VERIFICATION_UNAVAILABLE",
	"Authenticator sign-in is unavailable for this session":        "VERIFICATION_UNAVAILABLE",
	"Sign-in verification is temporarily unavailable":              "VERIFICATION_UNAVAILABLE",
	"Unable to continue sign-in. Request a new verification code.": "VERIFICATION_UNAVAILABLE",
	"Unable to send the sign-in code by SMS":                       "VERIFICATION_UNAVAILABLE",
	"OTP service unavailable":                                      "VERIFICATION_UNAVAILABLE",
	"Phone verification is unavailable":                            "VERIFICATION_UNAVAILABLE",
	"OTP delivery queue is busy. Try again shortly.":               "VERIFICATION_UNAVAILABLE",
	"Verification is temporarily unavailable":                      "VERIFICATION_UNAVAILABLE",
	"Unable to send OTP":                                           "VERIFICATION_UNAVAILABLE",
	"Notification queue is busy":                                   "NOTIFICATION_UNAVAILABLE",
}

// PublicErrorCode supplies stable machine-readable codes without exposing internals.
func PublicErrorCode(status int, message string) string {
	if status >= 500 {
		if code, ok := publicServerErrors[strings.TrimSpace(message)]; ok {
			return code
		}
	}
	switch status {
	case 400, 422:
		return "VALIDATION_ERROR"
	case 401:
		return "AUTHENTICATION_REQUIRED"
	case 403:
		return "ACCESS_DENIED"
	case 404:
		return "NOT_FOUND"
	case 409:
		return "CONFLICT"
	case 429:
		return "RATE_LIMITED"
	case 502:
		return "UPSTREAM_ERROR"
	case 503:
		return "SERVICE_UNAVAILABLE"
	case 504:
		return "UPSTREAM_TIMEOUT"
	default:
		if status >= 500 || status <= 0 {
			return "INTERNAL_ERROR"
		}
		return "REQUEST_FAILED"
	}
}

// SanitizePublicError ensures internal/technical/vendor errors are never exposed to end users or producers.
// For 5xx responses, only explicitly reviewed messages or status-specific defaults pass.
// For 4xx responses, intentional business messages pass through unless empty or technical.
func SanitizePublicError(status int, raw string) string {
	if status >= 500 || status <= 0 {
		if _, ok := publicServerErrors[strings.TrimSpace(raw)]; ok {
			return strings.TrimSpace(raw)
		}
		return FriendlyMessageForStatus(status)
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || ContainsSensitiveTechDetail(trimmed) {
		return FriendlyMessageForStatus(status)
	}
	return trimmed
}
