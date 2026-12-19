package newrelic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSend(t *testing.T) {
	var event ErrorLog
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Api-Key") != "test-key" {
			t.Error("missing authentication")
		}
		if r.Method != http.MethodPost {
			t.Error("wrong HTTP method")
		}
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Error(err)
		}
		return &http.Response{StatusCode: http.StatusAccepted, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	l := &Logs{key: "test-key", endpoint: "https://log-api.newrelic.com/log/v1", client: client}
	if err := l.Send(context.Background(), NewErrorLog("MOBILE", "ERROR", "POST", 500)); err != nil {
		t.Fatal(err)
	}
	if event.App != "MOBILE" || event.Status != 500 || event.Message != "MaxxPixels MOBILE reported ERROR" {
		t.Fatalf("unexpected event: %+v", event)
	}
}
func TestDisabledAndInvalidFields(t *testing.T) {
	t.Setenv("NEW_RELIC_LOGS_ENABLED", "false")
	t.Setenv("NEW_RELIC_LICENSE_KEY", "test-key")
	if FromEnv() != nil {
		t.Fatal("enabled without opt-in")
	}
	event := NewErrorLog("secret", "secret", "secret", -1)
	if event.App != "API" || event.Level != "ERROR" || event.Status != 0 || event.Method != "" {
		t.Fatalf("unsanitized event: %+v", event)
	}
}

// Test each first-party app label through the same outbound transport contract.
func TestAllApplicationLabels(t *testing.T) {
	for _, app := range []string{"API", "WEB", "ADMIN", "PRODUCER", "MOBILE"} {
		t.Run(app, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				var payload map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if payload["app"] != app || payload["level"] != "ERROR" {
					t.Fatalf("wrong app event: %v", payload)
				}
				for _, forbidden := range []string{"userEmail", "userId", "path", "stackTrace", "rawError", "extra"} {
					if _, ok := payload[forbidden]; ok {
						t.Fatalf("unexpected private field %s", forbidden)
					}
				}
				return &http.Response{StatusCode: http.StatusAccepted, Body: io.NopCloser(strings.NewReader(""))}, nil
			})}
			logs := &Logs{key: "test-key", endpoint: "https://log-api.newrelic.com/log/v1", client: client}
			if err := logs.Send(context.Background(), NewErrorLog(app, "ERROR", "GET", 500)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestServerDiagnosticPrivacyAndCorrelation(t *testing.T) {
	event := NewErrorLog("API", "ERROR", "POST", 502).WithServerDiagnostic("ERR-A1B2C3", "Unable to check payment status", "database password=private-test-value")
	if event.Code != "PAYMENT_UNAVAILABLE" || event.Category != "DATABASE" || event.ReferenceID != "ERR-A1B2C3" {
		t.Fatalf("unexpected diagnostic: %+v", event)
	}
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "private-test-value") || strings.Contains(string(payload), "password=") {
		t.Fatal("raw error leaked")
	}
	other := NewErrorLog("API", "ERROR", "GET", 500).WithServerDiagnostic("customer@example.com", "private-test-value", "panic: private-test-value")
	if other.ReferenceID != "" || other.Category != "PANIC" || other.Code != "INTERNAL_ERROR" {
		t.Fatalf("unsafe diagnostic: %+v", other)
	}
}

func TestWorkerErrorLog(t *testing.T) {
	event := NewWorkerErrorLog("notification-worker", "DATABASE")
	if event.Worker != "notification-worker" || event.Category != "DATABASE" || event.Code != "WORKER_ERROR" || event.Status != 0 {
		t.Fatalf("unexpected worker event: %+v", event)
	}
	invalid := NewWorkerErrorLog("customer@example.com", "password=private-test-value")
	payload, err := json.Marshal(invalid)
	if err != nil || strings.Contains(string(payload), "customer@example.com") || strings.Contains(string(payload), "private-test-value") {
		t.Fatalf("untrusted worker details leaked: %s", payload)
	}
}
