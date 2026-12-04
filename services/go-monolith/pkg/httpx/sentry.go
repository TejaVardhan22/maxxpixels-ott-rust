package httpx

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/golang-jwt/jwt/v5"
)

// ServerErrorRecord carries sanitized & internal telemetry for unified DB error logging.
type ServerErrorRecord struct {
	App         string
	Level       string
	ReferenceID string
	Method      string
	Path        string
	Status      int
	UserID      string
	UserEmail   string
	IPAddress   string
	Message     string
	RawError    string
	StackTrace  string
}

var (
	serverErrorRecorderMu sync.RWMutex
	serverErrorRecorder   func(ServerErrorRecord)
)

// SetServerErrorRecorder registers a callback invoked asynchronously on API 5xx errors and panics.
func SetServerErrorRecorder(fn func(ServerErrorRecord)) {
	serverErrorRecorderMu.Lock()
	serverErrorRecorder = fn
	serverErrorRecorderMu.Unlock()
}

func emitServerErrorRecord(rec ServerErrorRecord) {
	serverErrorRecorderMu.RLock()
	fn := serverErrorRecorder
	serverErrorRecorderMu.RUnlock()
	if fn != nil {
		fn(rec)
	}
}

const maxCapturedErrorBodyBytes = 4096

// InitSentry initializes the global Sentry client when dsn is non-empty.
func InitSentry(dsn, environment, release string, tracesSampleRate float64) error {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return nil
	}
	return sentry.Init(sentry.ClientOptions{
		Dsn:              trimmed,
		Environment:      strings.TrimSpace(environment),
		Release:          strings.TrimSpace(release),
		AttachStacktrace: true,
		EnableTracing:    tracesSampleRate > 0,
		TracesSampleRate: tracesSampleRate,
		BeforeSend: func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
			if event != nil && event.Request != nil {
				filterSentryRequest(event.Request)
			}
			return event
		},
	})
}

func filterSentryRequest(req *sentry.Request) {
	req.Cookies = ""
	for key := range req.Headers {
		switch strings.ToLower(key) {
		case "authorization", "proxy-authorization", "cookie", "set-cookie", "user-token", "x-api-key", "x-csrf-token",
			"accesskey", "x-razorpay-signature", "x-playforfun-signature", "x-pff-secret":
			req.Headers[key] = "[Filtered]"
		}
	}
	query, err := url.ParseQuery(req.QueryString)
	if err == nil {
		for key := range query {
			name := strings.ToLower(key)
			switch {
			case name == "code", name == "state", name == "email", name == "phone", name == "otp",
				strings.Contains(name, "token"), strings.Contains(name, "secret"), strings.Contains(name, "password"), strings.Contains(name, "signature"):
				query.Del(key)
			}
		}
		req.QueryString = query.Encode()
	} else {
		req.QueryString = ""
	}
	if u, err := url.Parse(req.URL); err == nil {
		u.RawQuery, u.Fragment = "", ""
		req.URL = u.String()
		p := strings.ToLower(u.Path)
		if strings.Contains(p, "/auth/") || strings.Contains(p, "/producer/collect/") || strings.Contains(p, "/admin/producers") {
			req.Data = ""
		}
	}
}

// FlushSentry waits for buffered Sentry events to flush on shutdown.
func FlushSentry(timeout time.Duration) {
	sentry.Flush(timeout)
}

type sentryResponseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	capturedErr error
	errBuf      bytes.Buffer
}

func (w *sentryResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.status = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *sentryResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.status = http.StatusOK
		w.wroteHeader = true
	}
	if w.status >= http.StatusInternalServerError && w.errBuf.Len() < maxCapturedErrorBodyBytes {
		rem := maxCapturedErrorBodyBytes - w.errBuf.Len()
		if len(b) > rem {
			_, _ = w.errBuf.Write(b[:rem])
		} else {
			_, _ = w.errBuf.Write(b)
		}
	}
	return w.ResponseWriter.Write(b)
}

func (w *sentryResponseWriter) SetCapturedError(err error) {
	if err != nil && w.capturedErr == nil {
		w.capturedErr = err
	}
}

func (w *sentryResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *sentryResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := w.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, fmt.Errorf("hijack not supported")
}

func (w *sentryResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

type capturedErrorSetter interface {
	SetCapturedError(error)
}

type responseWriterUnwrapper interface {
	Unwrap() http.ResponseWriter
}

// AttachError records the underlying Go error onto the active SentryMiddleware response writer.
func AttachError(w http.ResponseWriter, err error) {
	if w == nil || err == nil {
		return
	}
	cur := w
	for cur != nil {
		if setter, ok := cur.(capturedErrorSetter); ok {
			setter.SetCapturedError(err)
			return
		}
		unwrapper, ok := cur.(responseWriterUnwrapper)
		if !ok {
			return
		}
		cur = unwrapper.Unwrap()
	}
}

func extractSentryUser(r *http.Request, configuredSecret string) sentry.User {
	user := sentry.User{
		IPAddress: clientIP(r),
	}
	tokStr := ""
	if authz := strings.TrimSpace(r.Header.Get("Authorization")); len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		tokStr = strings.TrimSpace(authz[7:])
	} else if ut := strings.TrimSpace(r.Header.Get("User-Token")); ut != "" {
		if len(ut) > 7 && strings.EqualFold(ut[:7], "Bearer ") {
			tokStr = strings.TrimSpace(ut[7:])
		} else {
			tokStr = ut
		}
	}
	if tokStr == "" {
		return user
	}
	secret := strings.TrimSpace(configuredSecret)
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	}
	if secret == "" {
		return user
	}
	tok, err := jwt.Parse(tokStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || tok == nil || !tok.Valid {
		return user
	}
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return user
	}
	for _, k := range []string{"user_id", "userId", "uid", "sub", "id"} {
		if v, exists := claims[k]; exists && v != nil {
			s := strings.TrimSpace(fmt.Sprintf("%v", v))
			if s != "" && s != "<nil>" && s != "0" {
				user.ID = s
				break
			}
		}
	}
	if em, ok := claims["email"].(string); ok && strings.TrimSpace(em) != "" {
		user.Email = strings.TrimSpace(em)
	}
	return user
}

func extractMessageFromBody(raw string) string {
	if raw == "" {
		return ""
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &payload); err == nil {
		for _, k := range []string{"message", "error", "detail"} {
			if s, ok := payload[k].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) > 200 {
		return trimmed[:200]
	}
	return trimmed
}

func extractRefFromBody(raw string) string {
	if raw == "" {
		return ""
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &payload); err == nil {
		if r, ok := payload["referenceId"].(string); ok && strings.TrimSpace(r) != "" {
			return strings.TrimSpace(r)
		}
	}
	return ""
}

// SentryMiddleware binds a per-request Sentry hub, captures JWT user context, recovers panics, and reports HTTP 5xx responses with the underlying Go error and response payload.
func SentryMiddleware(jwtSecret ...string) func(http.Handler) http.Handler {
	secret := ""
	if len(jwtSecret) > 0 {
		secret = jwtSecret[0]
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hub := sentry.CurrentHub().Clone()
			reportedPath := r.URL.Path
			reportedRequest := r
			if strings.HasPrefix(reportedPath, "/api/v1/playback/media/") {
				reportedPath = "/api/v1/playback/media/"
			} else if base, _, ok := strings.Cut(reportedPath, "/producer/collect/"); ok {
				reportedPath = base + "/producer/collect/"
			}
			if reportedPath != r.URL.Path {
				reportedRequest = r.Clone(r.Context())
				reportedRequest.URL.Path, reportedRequest.URL.RawPath, reportedRequest.URL.RawQuery = reportedPath, "", ""
				reportedRequest.RequestURI = reportedPath
			}
			hub.Scope().SetRequest(reportedRequest)
			reqUser := extractSentryUser(r, secret)
			if reqUser.ID != "" || reqUser.Email != "" || reqUser.IPAddress != "" {
				hub.Scope().SetUser(reqUser)
			}
			ctx := sentry.SetHubOnContext(r.Context(), hub)
			rw := &sentryResponseWriter{ResponseWriter: w, status: http.StatusOK}

			defer func() {
				if rec := recover(); rec != nil {
					ref := NewErrorRef()
					slog.Error("http handler panicked", "method", r.Method, "path", reportedPath, "ref", ref, "recover", rec)
					hub.RecoverWithContext(ctx, rec)
					friendly := FriendlyMessageForStatus(http.StatusInternalServerError)
					emitServerErrorRecord(ServerErrorRecord{
						App:         "API",
						Level:       "ERROR",
						ReferenceID: ref,
						Method:      r.Method,
						Path:        reportedPath,
						Status:      http.StatusInternalServerError,
						UserID:      reqUser.ID,
						UserEmail:   reqUser.Email,
						IPAddress:   reqUser.IPAddress,
						Message:     friendly,
						RawError:    fmt.Sprintf("panic: %v", rec),
					})
					if !rw.wroteHeader {
						rw.Header().Set("Content-Type", "application/json")
						rw.WriteHeader(http.StatusInternalServerError)
						_ = json.NewEncoder(rw).Encode(map[string]interface{}{
							"status":      http.StatusInternalServerError,
							"error":       friendly,
							"message":     friendly,
							"referenceId": ref,
						})
					}
				}
			}()

			next.ServeHTTP(rw, r.WithContext(ctx))

			if rw.status >= http.StatusInternalServerError {
				bodyStr := strings.TrimSpace(rw.errBuf.String())
				ref := extractRefFromBody(bodyStr)
				rawErrStr := bodyStr
				if rw.capturedErr != nil {
					rawErrStr = rw.capturedErr.Error()
				}
				detail := extractMessageFromBody(bodyStr)
				if detail == "" {
					detail = FriendlyMessageForStatus(rw.status)
				}
				emitServerErrorRecord(ServerErrorRecord{
					App:         "API",
					Level:       "ERROR",
					ReferenceID: ref,
					Method:      r.Method,
					Path:        reportedPath,
					Status:      rw.status,
					UserID:      reqUser.ID,
					UserEmail:   reqUser.Email,
					IPAddress:   reqUser.IPAddress,
					Message:     detail,
					RawError:    rawErrStr,
				})
				hub.WithScope(func(scope *sentry.Scope) {
					scope.SetLevel(sentry.LevelError)
					scope.SetTag("http.method", r.Method)
					scope.SetTag("http.path", reportedPath)
					scope.SetTag("http.status_code", fmt.Sprintf("%d", rw.status))
					if ref != "" {
						scope.SetTag("error.ref", ref)
					}
					errCtx := sentry.Context{
						"endpoint": fmt.Sprintf("%s %s", r.Method, reportedPath),
					}
					if bodyStr != "" {
						errCtx["response_body"] = bodyStr
					}
					scope.SetContext("http_error", errCtx)
					if rw.capturedErr != nil {
						hub.CaptureException(rw.capturedErr)
						return
					}
					msg := fmt.Sprintf("HTTP %d: %s %s", rw.status, r.Method, reportedPath)
					if detail != "" {
						msg = fmt.Sprintf("%s — %s", msg, detail)
					}
					hub.CaptureMessage(msg)
				})
			}
		})
	}
}
