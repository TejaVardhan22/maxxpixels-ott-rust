package httpx

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"sync"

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

type monitoringResponseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	capturedErr error
	errBuf      bytes.Buffer
}

func (w *monitoringResponseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.status = code
	w.wroteHeader = true
	if code >= 500 && w.Header().Get("X-Error-Reference") == "" {
		w.Header().Set("X-Error-Reference", NewErrorRef())
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *monitoringResponseWriter) Write(b []byte) (int, error) {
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

func (w *monitoringResponseWriter) SetCapturedError(err error) {
	if err != nil && w.capturedErr == nil {
		w.capturedErr = err
	}
}

func (w *monitoringResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		if !w.wroteHeader {
			w.WriteHeader(http.StatusOK)
		}
		f.Flush()
	}
}

func (w *monitoringResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := w.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, fmt.Errorf("hijack not supported")
}

func (w *monitoringResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

type capturedErrorSetter interface {
	SetCapturedError(error)
}

type responseWriterUnwrapper interface {
	Unwrap() http.ResponseWriter
}

// AttachError records the underlying Go error onto the active MonitoringMiddleware response writer.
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

type monitoringUser struct{ ID, Email, IPAddress string }

func extractMonitoringUser(r *http.Request, configuredSecret string) monitoringUser {
	user := monitoringUser{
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

// MonitoringMiddleware captures JWT user context locally, recovers panics, and reports HTTP 5xx responses through the server recorder.
func MonitoringMiddleware(jwtSecret ...string) func(http.Handler) http.Handler {
	secret := ""
	if len(jwtSecret) > 0 {
		secret = jwtSecret[0]
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reportedPath := r.URL.Path
			if strings.HasPrefix(reportedPath, "/api/v1/playback/media/") {
				reportedPath = "/api/v1/playback/media/"
			} else if base, _, ok := strings.Cut(reportedPath, "/producer/collect/"); ok {
				reportedPath = base + "/producer/collect/"
			}
			reqUser := extractMonitoringUser(r, secret)
			rw := &monitoringResponseWriter{ResponseWriter: w, status: http.StatusOK}

			defer func() {
				if rec := recover(); rec != nil {
					ref := NewErrorRef()
					slog.Error("http handler panicked", "method", r.Method, "path", reportedPath, "ref", ref, "recover", rec)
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
						StackTrace:  string(debug.Stack()),
					})
					if !rw.wroteHeader {
						rw.Header().Set("Content-Type", "application/json")
						rw.Header().Set("X-Error-Reference", ref)
						rw.WriteHeader(http.StatusInternalServerError)
						_ = json.NewEncoder(rw).Encode(map[string]interface{}{
							"status":      http.StatusInternalServerError,
							"error":       friendly,
							"message":     friendly,
							"referenceId": ref,
							"code":        "INTERNAL_ERROR",
							"success":     false,
						})
					}
				}
			}()

			next.ServeHTTP(rw, r)

			if rw.status >= http.StatusInternalServerError {
				bodyStr := strings.TrimSpace(rw.errBuf.String())
				ref := rw.Header().Get("X-Error-Reference")
				if ref == "" {
					ref = extractRefFromBody(bodyStr)
				}
				if ref == "" {
					ref = NewErrorRef()
				}
				rawErrStr := bodyStr
				if rw.capturedErr != nil {
					rawErrStr = rw.capturedErr.Error()
				}
				if rw.capturedErr == nil {
					slog.Error("http server error", "status", rw.status, "ref", ref, "method", r.Method, "path", reportedPath)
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

			}
		})
	}
}
