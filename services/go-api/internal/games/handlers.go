package games

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/maxxpixels/go-api/pkg/httpx"
)

// Router constructs the HTTP router with 100% route parity with legacy services/games.
func (s *Service) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(httpx.RequestID)
	r.Use(httpx.CORSMiddleware(s.Config.CORSAllowedOrigins))
	r.Use(httpx.AccessLogger("games-service"))
	player := r.With(s.limitRequests(s.playerSlots, 10*time.Second))
	callback := r.With(s.limitRequests(s.callbackSlots, 10*time.Second))
	health := r.With(s.limitRequests(s.healthSlots, time.Second))

	// Launch (auth required)
	for _, p := range []string{
		"/api/v1/games/playforfun/launch",
		"/api/games/playforfun/launch",
		"/games/playforfun/launch",
		"/api/v1/games/play-for-fun/launch",
		"/api/v1/games/launch",
	} {
		player.Get(p, s.handleLaunch)
	}

	// Gamer record (auth required)
	for _, p := range []string{
		"/api/v1/games/playforfun/me",
		"/api/games/playforfun/me",
		"/games/playforfun/me",
	} {
		player.Get(p, s.handleMe)
	}

	// PlayforFun Webhook (HMAC-verified)
	for _, p := range []string{
		"/api/v1/games/playforfun/webhook",
		"/api/games/playforfun/webhook",
		"/games/playforfun/webhook",
		"/api/v1/games/play-for-fun/webhook",
	} {
		callback.Post(p, s.handleWebhook)
	}

	// Razorpay coin recharges
	for _, p := range []string{"/api/v1/games/coins/packs", "/api/games/coins/packs", "/games/coins/packs"} {
		player.Get(p, s.handleCoinPacks)
	}
	for _, p := range []string{"/api/v1/games/coins/order", "/api/games/coins/order", "/games/coins/order"} {
		player.Post(p, s.handleCoinOrder)
	}
	for _, p := range []string{"/api/v1/games/coins/verify", "/api/games/coins/verify", "/games/coins/verify"} {
		player.Post(p, s.handleCoinVerify)
	}
	for _, p := range []string{"/api/v1/games/coins/webhook", "/api/games/coins/webhook", "/games/coins/webhook"} {
		callback.Post(p, s.handleCoinWebhook)
	}
	for _, p := range []string{"/api/v1/games/coins/subscription-grant", "/api/games/coins/subscription-grant", "/games/coins/subscription-grant"} {
		player.Post(p, s.handleSubscriptionGrant)
	}

	// Provider wallet API (server-to-server: x-pff-tenant / x-pff-secret)
	for _, p := range []string{"/api/v1/games/wallet", "/api/games/wallet", "/games/wallet"} {
		player.Get(p, s.handleWallet)
	}
	for _, p := range []string{"/api/v1/games/wallet/order", "/api/games/wallet/order", "/games/wallet/order"} {
		player.Post(p, s.handleWalletOrder)
	}
	for _, p := range []string{"/api/v1/games/wallet/verify", "/api/games/wallet/verify", "/games/wallet/verify"} {
		player.Post(p, s.handleWalletVerify)
	}

	// Internal metrics; production port is bound to loopback / the Docker network.
	r.Get("/metrics", httpx.MetricsHandler("games-service"))

	// Health
	health.Get("/healthz", s.handleHealth)
	health.Get("/health", s.handleHealth)
	health.Get("/api/v1/games/health", s.handleHealth)

	return r
}

func writeErr(w http.ResponseWriter, err error) {
	var maxBytes *http.MaxBytesError
	if errors.As(err, &maxBytes) {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "Request body is too large", "BODY_TOO_LARGE")
		return
	}
	var appErr *AppError
	if errors.As(err, &appErr) && appErr.Status < 500 {
		httpx.Error(w, appErr.Status, appErr.Message, appErr.Code)
		return
	}
	if errors.Is(err, context.DeadlineExceeded) || (appErr != nil && appErr.Status == http.StatusServiceUnavailable) {
		w.Header().Set("Retry-After", "2")
		ref := httpx.ErrorWithReference(w, http.StatusServiceUnavailable, "Games service is temporarily unavailable. Please try again shortly.", "GAMES_BUSY")
		slog.Warn("games service busy", "ref", ref, "code", "GAMES_BUSY")
		return
	}
	code := "INTERNAL_ERROR"
	if appErr != nil {
		code = appErr.Code
	}
	message := "Unable to complete the games request. Please try again shortly."
	if code == "DATABASE_ERROR" {
		message = "Games data is temporarily unavailable. Please try again shortly."
	}
	ref := httpx.ErrorWithReference(w, http.StatusInternalServerError, message, "INTERNAL_ERROR")
	slog.Error("games request failed", "code", code, "ref", ref, "error", err)
}

func writeBodyError(w http.ResponseWriter, err error) {
	var maxBytes *http.MaxBytesError
	if errors.As(err, &maxBytes) {
		writeErr(w, err)
		return
	}
	writeErr(w, errBadRequest("Invalid request body"))
}

func (s *Service) requireBearer(r *http.Request) (string, error) {
	token := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		token = strings.TrimSpace(token[7:])
	}
	if _, err := s.accessSubject(token); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) handleLaunch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	bearer, err := s.requireBearer(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	player, err := s.ResolvePlayer(r.Context(), bearer)
	if err != nil {
		writeErr(w, err)
		return
	}
	res, err := s.BuildLaunchURL(player, r.URL.Query().Get("game"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Games launch URL generated")
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	bearer, err := s.requireBearer(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	player, err := s.ResolvePlayer(r.Context(), bearer)
	if err != nil {
		writeErr(w, err)
		return
	}
	res, err := s.PlayerSnapshot(r.Context(), player)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Gamer record loaded")
}

func (s *Service) handleWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeBodyError(w, err)
		return
	}
	res, err := s.HandleWebhook(r.Context(), string(raw), r.Header.Get("x-playforfun-signature"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Webhook processed")
}

func (s *Service) handleCoinPacks(w http.ResponseWriter, r *http.Request) {
	if _, err := s.requireBearer(r); err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, s.Packs(), "Coin packs loaded")
}

func (s *Service) handleCoinOrder(w http.ResponseWriter, r *http.Request) {
	bearer, err := s.requireBearer(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req CoinsOrderRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		writeBodyError(w, err)
		return
	}
	res, err := s.CreateOrder(r.Context(), bearer, req.ResolvedPackID())
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Coin recharge order created")
}

func (s *Service) handleCoinVerify(w http.ResponseWriter, r *http.Request) {
	bearer, err := s.requireBearer(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req CoinsVerifyRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		writeBodyError(w, err)
		return
	}
	res, err := s.VerifyPayment(r.Context(), bearer, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Coin recharge processed")
}

func (s *Service) handleCoinWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeBodyError(w, err)
		return
	}
	res, err := s.HandleCoinWebhook(r.Context(), string(raw), r.Header.Get("x-razorpay-signature"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Razorpay webhook processed")
}

func (s *Service) handleSubscriptionGrant(w http.ResponseWriter, r *http.Request) {
	bearer, err := s.requireBearer(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req SubscriptionGrantRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		if !errors.Is(err, io.EOF) {
			writeBodyError(w, err)
			return
		}
	}
	res, err := s.GrantSubscription(r.Context(), bearer, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Subscription coins granted")
}

func (s *Service) handleWallet(w http.ResponseWriter, r *http.Request) {
	if err := s.VerifyWalletS2S(r.Header.Get("x-pff-tenant"), r.Header.Get("x-pff-secret")); err != nil {
		writeErr(w, err)
		return
	}
	q := r.URL.Query()
	ident := ""
	for _, k := range []string{"userId", "user", "uid", "gamer_uid", "gamerUid", "playerId", "player_id", "name"} {
		if v := strings.TrimSpace(q.Get(k)); v != "" {
			ident = v
			break
		}
	}
	res, err := s.Wallet(r.Context(), ident)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Wallet loaded")
}

func (s *Service) handleWalletOrder(w http.ResponseWriter, r *http.Request) {
	if err := s.VerifyWalletS2S(r.Header.Get("x-pff-tenant"), r.Header.Get("x-pff-secret")); err != nil {
		writeErr(w, err)
		return
	}
	var req WalletOrderRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		writeBodyError(w, err)
		return
	}
	res, err := s.WalletOrder(r.Context(), req.ResolvedUserID(), req.ResolvedPackID())
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Coin recharge order created")
}

func (s *Service) handleWalletVerify(w http.ResponseWriter, r *http.Request) {
	if err := s.VerifyWalletS2S(r.Header.Get("x-pff-tenant"), r.Header.Get("x-pff-secret")); err != nil {
		writeErr(w, err)
		return
	}
	var req WalletVerifyRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		writeBodyError(w, err)
		return
	}
	res, err := s.WalletVerify(r.Context(), req.ResolvedUserID(), req.OrderID(), req.PaymentID(), req.Signature())
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.OK(w, res, "Coin recharge processed")
}

func (s *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	dbOK := false
	if s.DB != nil {
		if db, err := s.DB.DB(); err == nil && db.PingContext(r.Context()) == nil {
			dbOK = true
		}
	}
	status := http.StatusOK
	statusStr := "UP"
	dbStr := "UP"
	if !dbOK {
		status = http.StatusServiceUnavailable
		statusStr = "DEGRADED"
		dbStr = "DOWN"
	}
	httpx.WriteJSON(w, status, map[string]any{
		"status":               statusStr,
		"service":              "maxx-games-service",
		"engine":               "go-microservices",
		"gamesDb":              dbStr,
		"playforfunConfigured": s.Config.PFFSecret != "",
		"mainApiUrl":           s.Config.MainAPIURL,
	})
}
