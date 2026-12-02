package httpx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}
func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func AuditMiddleware(db *gorm.DB) func(http.Handler) http.Handler {
	_ = db.Exec(`CREATE TABLE IF NOT EXISTS admin_activity_logs (
		id BIGSERIAL PRIMARY KEY,
		action TEXT, module TEXT, method TEXT, path TEXT, status INT,
		latency_ms BIGINT, actor_email TEXT, actor_id TEXT, ip TEXT,
		user_agent TEXT, request_body TEXT, created_at TIMESTAMPTZ DEFAULT NOW()
	)`).Error
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.Contains(r.URL.Path, "/admin") || (r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch && r.Method != http.MethodDelete) {
				next.ServeHTTP(w, r)
				return
			}
			start := time.Now()
			var body []byte
			if r.Body != nil {
				body, _ = io.ReadAll(io.LimitReader(r.Body, 64*1024))
				r.Body = io.NopCloser(bytes.NewReader(body))
			}
			sw := &statusWriter{ResponseWriter: w, status: 200}
			next.ServeHTTP(sw, r)
			action := "UPDATE"
			if r.Method == http.MethodPost { action = "CREATE" }
			if r.Method == http.MethodDelete { action = "DELETE" }
			module := "admin"
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			for i, p := range parts {
				if p == "admin" && i+1 < len(parts) { module = parts[i+1]; break }
			}
			actor := r.Header.Get("X-Admin-Email")
			if actor == "" {
				actor = r.Header.Get("X-User-Email")
			}
			actorID := ""
			if authz := strings.TrimSpace(r.Header.Get("Authorization")); len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
				tokStr := strings.TrimSpace(authz[7:])
				secret := os.Getenv("JWT_SECRET")
				if secret == "" {
					secret = "maxxpixels-dev-secret"
				}
				tok, err := jwt.Parse(tokStr, func(t *jwt.Token) (interface{}, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, fmt.Errorf("unexpected signing method")
					}
					return []byte(secret), nil
				})
				if err == nil && tok != nil && tok.Valid {
					if claims, ok := tok.Claims.(jwt.MapClaims); ok {
						if actor == "" {
							if em, ok := claims["email"].(string); ok {
								actor = em
							}
						}
						for _, k := range []string{"user_id", "userId", "uid", "sub", "id"} {
							if v, ok := claims[k]; ok && v != nil {
								actorID = strings.TrimSpace(fmt.Sprintf("%v", v))
								if actorID != "" && actorID != "<nil>" && actorID != "0" {
									break
								}
							}
						}
					}
				}
			}
			ip := r.Header.Get("X-Forwarded-For")
			if ip == "" {
				ip = r.RemoteAddr
			}
			sanitized := sanitizeBody(body)
			if db != nil {
				db.Exec(`INSERT INTO admin_activity_logs(action,module,method,path,status,latency_ms,actor_email,actor_id,ip,user_agent,request_body,created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,NOW())`,
					action, module, r.Method, r.URL.Path, sw.status, time.Since(start).Milliseconds(), actor, actorID, ip, r.UserAgent(), sanitized)
			}
		})
	}
}

func sanitizeBody(body []byte) string {
	if len(body) == 0 { return "" }
	var v interface{}
	if err := json.Unmarshal(body, &v); err != nil { return string(body) }
	redact(v)
	b, _ := json.Marshal(v)
	s := string(b)
	if len(s) > 4000 { s = s[:4000] }
	return s
}

func redact(v interface{}) {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, val := range t {
			lk := strings.ToLower(k)
			if strings.Contains(lk,"password") || strings.Contains(lk,"secret") || strings.Contains(lk,"token") || strings.Contains(lk,"authorization") || strings.Contains(lk,"otp") {
				t[k] = "[REDACTED]"
			} else {
				redact(val)
			}
		}
	case []interface{}:
		for _, x := range t { redact(x) }
	}
}
