package routes

import (
	"net/http"
	"strings"

	h "github.com/maxxpixels/go-monolith/internal/handler"
	"github.com/maxxpixels/go-monolith/internal/wire"
)

func registerAuthRoutes(r *http.ServeMux, c *wire.Container) {
	ac := c.AuthController
	uh := c.UserHandler

	// Core Auth & OTP
	r.HandleFunc("/auth/login", uh.Login)
	r.HandleFunc("/auth/register", uh.Register)
	r.HandleFunc("/auth/signup", uh.Register)
	r.HandleFunc("/auth/refresh", ac.RefreshToken)
	r.HandleFunc("/auth/refresh-token", ac.RefreshToken)
	r.HandleFunc("/auth/logout", ac.Logout)
	r.HandleFunc("/auth/change-password", h.AuthChangePassword)
	r.HandleFunc("/auth/password", h.AuthChangePassword)
	r.HandleFunc("/auth/me", ac.Me)
	r.HandleFunc("/auth/profile", ac.Profile)
	r.HandleFunc("/profile", ac.Profile)
	r.HandleFunc("/auth/tv/code", ac.TVCode)
	r.HandleFunc("/auth/tv-code", ac.TVCode)
	r.HandleFunc("/auth/tv/activate", ac.TVActivate)
	r.HandleFunc("/auth/tv-login", ac.TVActivate)
	r.HandleFunc("/auth/tv/poll/", ac.TVCheck)
	r.HandleFunc("/auth/tv-check", ac.TVCheck)
	r.HandleFunc("/auth/verify-pin", ac.VerifyPIN)
	r.HandleFunc("/auth/send-otp", ac.SendOTP)
	r.HandleFunc("/auth/resend-otp", ac.SendOTP)
	r.HandleFunc("/auth/otp/send", ac.SendOTP)
	r.HandleFunc("/auth/verify-otp", ac.VerifyOTP)
	r.HandleFunc("/auth/otp/verify", ac.VerifyOTP)
	r.HandleFunc("/auth/firebase-verify", ac.VerifyOTP)
	r.HandleFunc("/auth/fcm-token", ac.SaveDeviceToken)
	r.HandleFunc("/auth/device-token", ac.SaveDeviceToken)

	// /api/* & /api/v1/* Auth aliases
	r.HandleFunc("/api/auth/login", uh.Login)
	r.HandleFunc("/api/auth/register", uh.Register)
	r.HandleFunc("/api/auth/logout", ac.Logout)
	r.HandleFunc("/api/auth/refresh", ac.RefreshToken)
	r.HandleFunc("/api/auth/refresh-token", ac.RefreshToken)
	r.HandleFunc("/api/auth/change-password", h.AuthChangePassword)
	r.HandleFunc("/api/auth/send-otp", ac.SendOTP)
	r.HandleFunc("/api/auth/resend-otp", ac.SendOTP)
	r.HandleFunc("/api/auth/verify-otp", ac.VerifyOTP)
	r.HandleFunc("/api/auth/otp/send", ac.SendOTP)
	r.HandleFunc("/api/auth/otp/verify", ac.VerifyOTP)
	r.HandleFunc("/api/auth/firebase-verify", ac.VerifyOTP)
	r.HandleFunc("/api/auth/tv/code", ac.TVCode)
	r.HandleFunc("/api/auth/tv-code", ac.TVCode)
	r.HandleFunc("/api/auth/me", ac.Me)
	r.HandleFunc("/api/auth/profile", ac.Profile)
	r.HandleFunc("/api/profile", ac.Profile)
	r.HandleFunc("/api/auth/tv/activate", ac.TVActivate)
	r.HandleFunc("/api/auth/tv-login", ac.TVActivate)
	r.HandleFunc("/api/auth/tv/poll/", ac.TVCheck)
	r.HandleFunc("/api/auth/tv-check", ac.TVCheck)
	r.HandleFunc("/api/auth/verify-pin", ac.VerifyPIN)
	r.HandleFunc("/api/auth/fcm-token", ac.SaveDeviceToken)
	r.HandleFunc("/api/auth/device-token", ac.SaveDeviceToken)

	r.HandleFunc("/api/v1/auth/login", uh.Login)
	r.HandleFunc("/api/v1/auth/portal-login", uh.PortalLogin)
	r.HandleFunc("/api/v1/auth/portal-logout", ac.PortalLogout)
	r.HandleFunc("/api/v1/auth/portal/refresh", ac.PortalRefresh)
	r.HandleFunc("/api/v1/auth/portal/logout", ac.PortalLogout)
	r.HandleFunc("/api/v1/auth/register", uh.Register)
	r.HandleFunc("/api/v1/auth/signup", uh.Register)
	r.HandleFunc("/api/v1/auth/refresh", ac.RefreshToken)
	r.HandleFunc("/api/v1/auth/refresh-token", ac.RefreshToken)
	r.HandleFunc("/api/v1/auth/logout", ac.Logout)
	r.HandleFunc("/api/v1/auth/change-password", h.AuthChangePassword)
	r.HandleFunc("/api/v1/auth/password", h.AuthChangePassword)
	r.HandleFunc("/api/v1/auth/send-otp", ac.SendOTP)
	r.HandleFunc("/api/v1/auth/resend-otp", ac.SendOTP)
	r.HandleFunc("/api/v1/auth/verify-otp", ac.VerifyOTP)
	r.HandleFunc("/api/v1/auth/otp/send", ac.SendOTP)
	r.HandleFunc("/api/v1/auth/otp/verify", ac.VerifyOTP)
	r.HandleFunc("/api/v1/auth/firebase-verify", ac.VerifyOTP)
	r.HandleFunc("/api/v1/auth/tv/code", ac.TVCode)
	r.HandleFunc("/api/v1/auth/tv-code", ac.TVCode)
	r.HandleFunc("/api/v1/auth/tv/activate", ac.TVActivate)
	r.HandleFunc("/api/v1/auth/tv-login", ac.TVActivate)
	r.HandleFunc("/api/v1/auth/tv/poll/", ac.TVCheck)
	r.HandleFunc("/api/v1/auth/tv-check", ac.TVCheck)
	r.HandleFunc("/api/v1/auth/verify-pin", ac.VerifyPIN)
	r.HandleFunc("/api/v1/auth/fcm-token", ac.SaveDeviceToken)
	r.HandleFunc("/api/v1/auth/device-token", ac.SaveDeviceToken)
	r.HandleFunc("/api/v1/notifications/device-token", ac.SaveDeviceToken)
	r.HandleFunc("/api/notifications/device-token", ac.SaveDeviceToken)
	r.HandleFunc("/notifications/device-token", ac.SaveDeviceToken)
	r.HandleFunc("/api/v1/update_device_token", ac.SaveDeviceToken)
	r.HandleFunc("/api/update_device_token", ac.SaveDeviceToken)
	r.HandleFunc("/api/v1/auth/me", ac.Me)
	r.HandleFunc("/api/v1/me", ac.Profile)
	r.HandleFunc("/api/v1/auth/profile", ac.Profile)
	r.HandleFunc("/api/v1/auth/email-change", ac.ProfileEmailChange)
	r.HandleFunc("/api/v1/profile", ac.Profile)
	r.HandleFunc("/api/v1/users/me", ac.Profile)

	// Avatar upload
	r.HandleFunc("/api/v1/profile/avatar", ac.UploadAvatar)
	r.HandleFunc("/api/profile/avatar", ac.UploadAvatar)

	// Devices
	r.HandleFunc("/api/v1/devices/register", ac.RegisterDevice)
	r.HandleFunc("/api/devices/register", ac.RegisterDevice)
	r.HandleFunc("/devices/register", ac.RegisterDevice)
	r.HandleFunc("/api/v1/devices/summary", ac.DeviceSummary)
	r.HandleFunc("/api/v1/devices/logout-others", ac.LogoutOtherDevices)
	r.HandleFunc("/api/v1/devices/", ac.DeleteDevice)
	r.HandleFunc("/api/v1/devices", ac.ListDevices)
	r.HandleFunc("/api/devices", ac.ListDevices)
	r.HandleFunc("/devices", ac.ListDevices)

	// Profiles (modular v2 + compat + continue-watching subpath)
	profilesSub := func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(strings.TrimRight(req.URL.Path, "/"), "/continue-watching") {
			c.PlaybackController.ContinueWatching(w, req)
			return
		}
		h.UserProfilesCreate(w, req)
	}
	r.HandleFunc("/api/v1/profiles", h.UserProfilesList)
	r.HandleFunc("/api/v1/profiles/", profilesSub)
	r.HandleFunc("/api/profiles", h.UserProfilesList)
	r.HandleFunc("/api/profiles/", profilesSub)

	// Users (public/compat)
	r.HandleFunc("/api/v1/users", h.UsersList)
	r.HandleFunc("/api/v1/users/", h.UsersCreate)
	r.HandleFunc("/api/v1/user/", h.UserDetail)
	r.HandleFunc("/api/users", h.UsersList)
	r.HandleFunc("/api/users/", h.UsersCreate)

	// Referrals
	r.HandleFunc("/api/v1/referrals/me", ac.ReferralsMe)
	r.HandleFunc("/api/referrals/me", ac.ReferralsMe)
	r.HandleFunc("/api/v1/referrals/apply", ac.ReferralsApply)
	r.HandleFunc("/api/referrals/apply", ac.ReferralsApply)
}
