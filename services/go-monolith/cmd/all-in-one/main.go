package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/wire"
	"github.com/maxxpixels/go-monolith/pkg/cache"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"github.com/maxxpixels/go-monolith/pkg/database"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
	"github.com/maxxpixels/go-monolith/pkg/logger"
	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/routes"
)

func main() {
	cfg, err := config.Load(8081)
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}
	logger.Init(cfg.Env)

	// Connect Redis (rate limiting + cache). Fail-open if unavailable.
	redisStore := cache.New(cfg.RedisURL, cfg.JWTSecret)
	if err := redisStore.Ping(context.Background()); err != nil {
		log.Printf("redis unavailable (rate limit will use in-memory fallback): %v", err)
		redisStore = nil
	} else {
		log.Println("redis connected")
	}

	// Connect to DB using GORM ORM with connection pool tuning (PrepareStmt, SkipDefaultTransaction, UTC NowFunc)
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connect failed: %v", err)
	}

	// Production runs with a restricted database role; its schema is maintained
	// by explicit, owner-run migrations. GORM AutoMigrate can alter existing
	// column types, so it is only appropriate for a development database.
	if strings.EqualFold(strings.TrimSpace(cfg.Env), "development") {
		if err := db.AutoMigrate(
			&models.User{},
			&models.Banner{},
			&models.Content{},
			&models.Category{},
			&models.Genre{},
			&models.ContentCategory{},
			&models.ContentGenre{},
			&models.ContentLanguage{},
			&models.Series{},
			&models.Season{},
			&models.Episode{},
			&models.Device{},
			&models.Profile{},
			&models.RefreshToken{},
			&models.Payment{},
			&models.PaymentOrder{},
			&models.Coupon{},
			&models.Subscription{},
			&models.TVODProduct{},
			&models.ContentPurchase{},
			&models.PlaybackSession{},
			&models.UserInteraction{},
			&models.UserRole{},
			&models.UserReferral{},
			&models.UserNotification{},
			&models.Watchlist{},
			&models.WatchHistory{},
			&models.LiveChannel{},
			&models.LiveEvent{},
			&models.AdCampaign{},
			&models.AdPlacement{},
			&models.AdEvent{},
			&models.AdProvider{},
			&models.ProducerProfile{},
			&models.ProducerSubmission{},
			&models.MarketingAgent{},
			&models.IntroVideo{},
			&models.PortalBanner{},
			&models.LegalPage{},
			&models.Page{},
			&models.Section{},
			&models.SectionItem{},
			&models.CastMember{},
			&models.DRMRule{},
			&models.SystemSetting{},
			&models.SettingAuditLog{},
			&models.ContentViewEvent{},
			&models.AnalyticsEvent{},
			&models.Role{},
		); err != nil {
			log.Printf("autoMigrate warning (non-fatal): %v", err)
			log.Println("Tables may already exist - continuing...")
		}
		if err := db.AutoMigrate(&models.PortalAuthenticator{}); err != nil {
			log.Printf("portal authenticator migration failed: %v", err)
		}
	} else {
		log.Println("database schema managed by external migrations")
	}
	if os.Getenv("PORTAL_AUTH_RLS_ENABLED") == "true" {
		if err := repository.EnsurePortalAuthenticatorRLS(db); err != nil {
			log.Fatalf("enable portal authenticator row security: %v", err)
		}
	}

	// Build the modular dependency container (ORM repositories -> services -> handlers -> workers)
	c := wire.NewContainer(db, cfg, redisStore)
	if err := c.UserService.EnsureLoginLockColumns(); err != nil {
		log.Printf("login lockout migration failed: %v", err)
	}

	// Start background goroutine workers (multithreaded background processing)
	c.StartWorkers()
	defer c.StopWorkers()

	// Register routes using the modular handler layer
	r := routes.RegisterAll(c)
	cached := httpx.CacheMiddleware(redisStore)(r)
	adminGuarded := httpx.AdminAuthMiddleware(cfg.JWTSecret, c.UserService.CheckPortalAccess)(cached)
	handler := httpx.AuditMiddleware(db, cfg.JWTSecret)(httpx.RateLimitMiddleware(redisStore, httpx.RateLimitConfig{
		Disabled:         cfg.DisableRateLimit,
		GeneralPerMinute: cfg.RateLimitGeneralPerMinute,
		AuthPerMinute:    cfg.RateLimitAuthPerMinute,
		PaymentPerMinute: cfg.RateLimitPaymentPerMinute,
	})(adminGuarded))
	handler = c.TokenManager.CheckDeviceAccess(c.AuthDomainService.CheckDeviceAccess, c.UserService.CheckAccountSession)(handler)
	handler = httpx.MaintenanceMiddleware(db)(handler)
	httpx.SetServerErrorRecorder(func(rec httpx.ServerErrorRecord) {
		uid, _ := strconv.ParseInt(rec.UserID, 10, 64)
		payload := map[string]interface{}{
			"app":         rec.App,
			"level":       rec.Level,
			"referenceId": rec.ReferenceID,
			"method":      rec.Method,
			"path":        rec.Path,
			"statusCode":  rec.Status,
			"userId":      uid,
			"userEmail":   rec.UserEmail,
			"ipAddress":   rec.IPAddress,
			"message":     rec.Message,
			"rawError":    rec.RawError,
			"stackTrace":  rec.StackTrace,
		}
		if c.AsyncDispatcher != nil {
			c.AsyncDispatcher.Go("record-error-log", func(bgCtx context.Context) {
				c.AdminOpsDomainService.RecordServerErrorLog(bgCtx, payload)
			})
			return
		}
		go func() {
			defer func() { _ = recover() }()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			c.AdminOpsDomainService.RecordServerErrorLog(ctx, payload)
		}()
	})
	handler = httpx.MonitoringMiddleware(cfg.JWTSecret)(handler)
	handler = httpx.PortalSession(handler)
	handler = httpx.TrustedProxy(os.Getenv("TRUSTED_PROXY_CIDRS"))(handler)
	handler = httpx.BrowserSecurity(cfg.CORSAllowedOrigins)(handler)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	addr := fmt.Sprintf(":%d", cfg.Port)
	fmt.Printf("🚀 Starting MaxxPixels Monolith backend (modular SOLID architecture)\n")
	fmt.Printf("   Listening on %s\n", addr)
	fmt.Printf("   Environment: %s\n", cfg.Env)

	srv := &http.Server{
		Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 2 * time.Minute,
		IdleTimeout: 90 * time.Second, MaxHeaderBytes: 64 << 10,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-stop
	fmt.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}
	fmt.Println("✅ Server exited properly")
}
