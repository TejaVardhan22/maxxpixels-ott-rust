package httpx

import (
	"strings"
	"testing"
)

func TestSanitizePublicError_Masks5xxAndTechLeaks(t *testing.T) {
	// 5xx must ALWAYS mask regardless of message content
	if got := SanitizePublicError(500, `pq: duplicate key value violates unique constraint "users_email_key"`); got != FriendlyMessageForStatus(500) {
		t.Fatalf("expected friendly 500 message, got %q", got)
	}
	if got := SanitizePublicError(502, `Bunny upstream failed at 127.0.0.1:8080`); got != FriendlyMessageForStatus(502) {
		t.Fatalf("expected friendly 502 message, got %q", got)
	}

	// 4xx with DB/Redis/stack leaks must also be masked
	for _, leak := range []string{
		`ERROR: relation "devices" does not exist (SQLSTATE 42P01)`,
		`dial tcp 127.0.0.1:6379: connect: connection refused`,
		`json: cannot unmarshal string into Go struct field Req.id`,
		`Razorpay secret key mismatch`,
		`goroutine 1 [running]: runtime error: invalid memory address`,
	} {
		got := SanitizePublicError(400, leak)
		if got != FriendlyMessageForStatus(400) {
			t.Fatalf("expected 400 tech leak %q masked, got %q", leak, got)
		}
	}

	// Safe business/validation messages on 4xx must pass through untouched
	safeMsgs := []string{
		"Your Basic plan allows 1 concurrent stream(s). Stop playback on another screen to watch here.",
		"Invalid email or password",
		"This coupon has already been redeemed.",
		"An active subscription is required to watch this content",
	}
	for _, m := range safeMsgs {
		if got := SanitizePublicError(409, m); got != m {
			t.Fatalf("expected safe message preserved, got %q want %q", got, m)
		}
	}
}

func TestNewErrorRef(t *testing.T) {
	ref := NewErrorRef()
	if !strings.HasPrefix(ref, "ERR-") || len(ref) != 10 {
		t.Fatalf("unexpected error ref format: %q", ref)
	}
}
