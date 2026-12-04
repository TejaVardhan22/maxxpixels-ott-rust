package httpx

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int)        { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func AuditMiddleware(db *gorm.DB, jwtSecret string) func(http.Handler) http.Handler {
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
			producerRecord := strings.Contains(strings.ToLower(r.URL.Path), "/admin/producers")
			if !producerRecord && r.Body != nil && strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				original := r.Body
				body, _ = io.ReadAll(io.LimitReader(original, 64*1024))
				r.Body = struct {
					io.Reader
					io.Closer
				}{io.MultiReader(bytes.NewReader(body), original), original}
			}
			sw := &statusWriter{ResponseWriter: w, status: 200}
			next.ServeHTTP(sw, r)
			action := "UPDATE"
			if r.Method == http.MethodPost {
				action = "CREATE"
			}
			if r.Method == http.MethodDelete {
				action = "DELETE"
			}
			module := "admin"
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			for i, p := range parts {
				if p == "admin" && i+1 < len(parts) {
					module = parts[i+1]
					break
				}
			}
			var actor, actorID string
			if authz := strings.TrimSpace(r.Header.Get("Authorization")); len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
				if claims, err := ParseAccessClaims(strings.TrimSpace(authz[7:]), jwtSecret); err == nil {
					actor, _ = claims["email"].(string)
					if id, err := claims.GetSubject(); err == nil {
						actorID = id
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
	if len(body) == 0 {
		return ""
	}
	var v interface{}
	if err := json.Unmarshal(body, &v); err != nil {
		return ""
	}
	redact(v)
	b, _ := json.Marshal(v)
	s := string(b)
	if len(s) > 4000 {
		s = s[:4000]
	}
	return s
}

func redact(v interface{}) {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, val := range t {
			lk := strings.ToLower(k)
			compact := strings.NewReplacer("_", "", "-", "").Replace(lk)
			if strings.Contains(lk, "password") || strings.Contains(lk, "secret") || strings.Contains(lk, "token") || strings.Contains(lk, "authorization") || strings.Contains(lk, "otp") || strings.HasPrefix(compact, "mfa") ||
				strings.Contains(compact, "aadhar") || strings.Contains(compact, "aadhaar") || strings.HasPrefix(compact, "pannumber") || strings.HasPrefix(compact, "pandoc") ||
				strings.HasPrefix(compact, "bank") || strings.HasPrefix(compact, "ifsc") || strings.HasPrefix(compact, "accountnumber") || strings.HasSuffix(compact, "agreementurl") {
				t[k] = "[REDACTED]"
			} else {
				redact(val)
			}
		}
	case []interface{}:
		for _, x := range t {
			redact(x)
		}
	}
}
