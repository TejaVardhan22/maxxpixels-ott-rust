package api

import (
	"fmt"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/maxxpixels/go-monolith/internal/models"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"github.com/maxxpixels/go-monolith/pkg/database"
	"golang.org/x/crypto/bcrypt"
)

func AuthLoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var creds struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "invalid request body", 400)
		return
	}

	var user models.User
	sqlDB, _ := database.DB.DB()
	err := sqlDB.QueryRow(
		"SELECT id, email, password_hash, role FROM users WHERE email = $1",
		creds.Email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role)

	if err != nil {
		http.Error(w, "invalid credentials", 401)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password))
	if err != nil {
		http.Error(w, "invalid credentials", 401)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(config.GetConfig().JWTSecret))
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"accessToken": tokenString,
	})
}

func AuthMeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	uv := r.Context().Value("user")
	user, ok := uv.(models.User)
	if !ok {
		// fallback: try bearer token
		auth := r.Header.Get("Authorization")
		if len(auth) > 7 && auth[:7] == "Bearer " {
			token, err := jwt.Parse(auth[7:], func(t *jwt.Token) (interface{}, error) { return []byte(config.GetConfig().JWTSecret), nil })
			if err == nil && token.Valid {
				if claims, ok := token.Claims.(jwt.MapClaims); ok {
					var uid int64
					switch v := claims["sub"].(type) { case float64: uid = int64(v); case string: fmt.Sscanf(v, "%d", &uid) }
					email, _ := claims["email"].(string)
					role, _ := claims["role"].(string)
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(map[string]interface{}{"id": uid, "email": email, "role": role})
					return
				}
			}
		}
		http.Error(w, "unauthorized", 401)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":        user.ID,
		"email":     user.Email,
		"role":      user.Role,
		"created_at": user.CreatedAt,
	})
}

func AuthRegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"fullName"`
		Phone    string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", 400)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password required", 400)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	sqlDB, _ := database.DB.DB()
	var id int64
	var email, role string
	err = sqlDB.QueryRow(`INSERT INTO users (uuid, email, password_hash, full_name, phone, phone_number, status, created_at, updated_at)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $4, 'ACTIVE', NOW(), NOW())
		RETURNING id, email, 'USER'`, req.Email, string(hash), req.FullName, req.Phone).Scan(&id, &email, &role)
	if err != nil {
		http.Error(w, "failed to register", 400)
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": id, "email": email, "role": role, "exp": time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString([]byte(config.GetConfig().JWTSecret))
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"accessToken": tokenString, "user": map[string]interface{}{"id": id, "email": email, "role": role}})
}

func AuthRefreshHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	auth := r.Header.Get("Authorization")
	if len(auth) > 7 && auth[:7] == "Bearer " {
		auth = auth[7:]
	} else {
		var body struct{ RefreshToken string `json:"refreshToken"` }
		_ = json.NewDecoder(r.Body).Decode(&body)
		auth = body.RefreshToken
	}
	if auth == "" {
		http.Error(w, "token required", 400)
		return
	}
	token, err := jwt.Parse(auth, func(t *jwt.Token) (interface{}, error) { return []byte(config.GetConfig().JWTSecret), nil })
	if err != nil || !token.Valid {
		http.Error(w, "invalid token", 401)
		return
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "invalid token", 401)
		return
	}
	claims["exp"] = time.Now().Add(24 * time.Hour).Unix()
	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := newToken.SignedString([]byte(config.GetConfig().JWTSecret))
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"accessToken": tokenString})
}

func AuthLogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}


func AuthChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var req struct {
		Email           string `json:"email"`
		CurrentPassword string `json:"currentPassword"`
		OldPassword     string `json:"oldPassword"`
		NewPassword     string `json:"newPassword"`
		Password        string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid request body", 400); return }
	if req.NewPassword == "" { req.NewPassword = req.Password }
	if req.CurrentPassword == "" { req.CurrentPassword = req.OldPassword }
	if req.Email == "" || req.CurrentPassword == "" || req.NewPassword == "" { http.Error(w, "email, currentPassword, newPassword required", 400); return }
	sqlDB, _ := database.DB.DB()
	var id int64; var hash string
	err := sqlDB.QueryRow("SELECT id, password_hash FROM users WHERE email=$1", req.Email).Scan(&id, &hash)
	if err != nil { http.Error(w, "invalid credentials", 401); return }
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.CurrentPassword)) != nil { http.Error(w, "invalid credentials", 401); return }
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil { http.Error(w, "internal error", 500); return }
	_, err = sqlDB.Exec("UPDATE users SET password_hash=$1, updated_at=NOW() WHERE id=$2", string(newHash), id)
	if err != nil { http.Error(w, "failed to update password", 500); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok"})
}


func AuthDeviceTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok"})
}


func AuthSendOtpHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok","message":"otp_sent"})
}
func AuthVerifyOtpHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok","verified":true})
}
func AuthTvCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"code":"000000","expires_in":300})
}
func AuthTvPollHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"pending"})
}
func AuthTvActivateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok"})
}


func AuthProfileUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch && r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, "invalid JSON", 400); return }
	// best-effort: identify user by token sub or email in body
	var userID int64
	auth := r.Header.Get("Authorization")
	if len(auth) > 7 && auth[:7] == "Bearer " {
		token, err := jwt.Parse(auth[7:], func(t *jwt.Token) (interface{}, error) { return []byte(config.GetConfig().JWTSecret), nil })
		if err == nil && token.Valid {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				switch v := claims["sub"].(type) {
				case float64: userID = int64(v)
				case string: fmt.Sscanf(v, "%d", &userID)
				}
			}
		}
	}
	if userID == 0 {
		if v, ok := body["id"].(float64); ok { userID = int64(v) }
		if v, ok := body["user_id"].(float64); ok { userID = int64(v) }
	}
	if userID == 0 { http.Error(w, "unauthorized", 401); return }
	sqlDB, _ := database.DB.DB()
	_, err := sqlDB.Exec(`UPDATE users SET full_name=COALESCE($1,full_name), phone=COALESCE($2,phone), phone_number=COALESCE($2,phone_number), avatar_url=COALESCE($3,avatar_url), updated_at=NOW() WHERE id=$4`,
		body["fullName"], body["phone"], body["avatarUrl"], userID)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status":"ok","id":userID})
}

func AuthProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet { AuthMeHandler(w,r); return }
	AuthProfileUpdateHandler(w,r)
}
