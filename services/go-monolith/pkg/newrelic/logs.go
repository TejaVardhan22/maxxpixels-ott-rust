// Package newrelic provides opt-in, privacy-minimized delivery to New Relic Logs.
package newrelic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// ErrorLog deliberately omits customer identifiers, arbitrary messages, URLs,
// request bodies, payment data, stack traces and user-supplied attributes.
type ErrorLog struct {
	Timestamp   int64  `json:"timestamp"`
	Message     string `json:"message"`
	App         string `json:"app"`
	Level       string `json:"level"`
	Service     string `json:"service.name"`
	Method      string `json:"http.method,omitempty"`
	Status      int64  `json:"http.statusCode,omitempty"`
	Code        string `json:"error.code,omitempty"`
	ReferenceID string `json:"error.referenceId,omitempty"`
	Category    string `json:"error.category,omitempty"`
	Worker      string `json:"worker.name,omitempty"`
}

// NewWorkerErrorLog identifies a background failure without exporting raw SQL,
// network addresses, credentials, campaign text or other customer data.
func NewWorkerErrorLog(worker, category string) ErrorLog {
	switch worker {
	case "notification-worker", "dashboard-events":
	default:
		worker = "background-worker"
	}
	switch category {
	case "DATABASE", "KAFKA", "TIMEOUT", "INTERNAL":
	default:
		category = "INTERNAL"
	}
	event := NewErrorLog("API", "ERROR", "", 0)
	event.Worker, event.Category, event.Code = worker, category, "WORKER_ERROR"
	event.Message = "MaxxPixels background error: " + worker + " (" + category + ")"
	return event
}

// ReportWorkerError uses a bounded request and never forwards raw error text.
func ReportWorkerError(ctx context.Context, worker, category string) error {
	logs := FromEnv()
	if logs == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return logs.Send(ctx, NewWorkerErrorLog(worker, category))
}

func NewErrorLog(app, level, method string, status int64) ErrorLog {
	switch app {
	case "API", "WEB", "MOBILE", "PRODUCER", "ADMIN":
	default:
		app = "API"
	}
	switch level {
	case "INFO", "WARN", "ERROR":
	default:
		level = "ERROR"
	}
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
	default:
		method = ""
	}
	if status < 100 || status > 599 {
		status = 0
	}
	return ErrorLog{Timestamp: time.Now().UnixMilli(), Message: "MaxxPixels " + app + " reported " + level, App: app, Level: level, Service: "maxx-monolith", Method: method, Status: status}
}

var errorReference = regexp.MustCompile(`^ERR-[0-9A-F]{6}$`)

// WithServerDiagnostic enriches events with fixed categories, never raw error content.
func (event ErrorLog) WithServerDiagnostic(ref, publicMessage, raw string) ErrorLog {
	if errorReference.MatchString(ref) {
		event.ReferenceID = ref
	}
	event.Code = httpx.PublicErrorCode(int(event.Status), publicMessage)
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "panic:"):
		event.Category = "PANIC"
	case strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "timeout"):
		event.Category = "TIMEOUT"
	case strings.Contains(lower, "sqlstate") || strings.Contains(lower, "postgres") || strings.Contains(lower, "database") || strings.Contains(lower, "db connection") || strings.Contains(lower, "pq:"):
		event.Category = "DATABASE"
	case strings.Contains(lower, "redis"):
		event.Category = "CACHE"
	case event.Status == 502 || event.Status == 504:
		event.Category = "UPSTREAM"
	case event.Status == 503:
		event.Category = "UNAVAILABLE"
	default:
		event.Category = "INTERNAL"
	}
	event.Message = "MaxxPixels API error: " + event.Code + " (" + event.Category + ")"
	return event
}

type Logs struct {
	key, endpoint string
	client        *http.Client
}

// FromEnv leaves logging disabled by default. Region is explicitly restricted to
// official ingest endpoints so the server license cannot be redirected.
func FromEnv() *Logs {
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("NEW_RELIC_LOGS_ENABLED")), "true") {
		return nil
	}
	key := strings.TrimSpace(os.Getenv("NEW_RELIC_LICENSE_KEY"))
	if key == "" {
		return nil
	}
	endpoint := "https://log-api.newrelic.com/log/v1"
	switch strings.ToUpper(strings.TrimSpace(os.Getenv("NEW_RELIC_REGION"))) {
	case "", "US":
	case "EU":
		endpoint = "https://log-api.eu.newrelic.com/log/v1"
	default:
		return nil
	}
	return &Logs{key: key, endpoint: endpoint, client: &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (l *Logs) Send(ctx context.Context, event ErrorLog) error {
	if l == nil {
		return nil
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Api-Key", l.key)
	res, err := l.client.Do(req)
	if err != nil {
		return fmt.Errorf("New Relic log delivery failed")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("New Relic log delivery returned HTTP %d", res.StatusCode)
	}
	return nil
}
