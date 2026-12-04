package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maxxpixels/go-api/internal/games"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := games.LoadConfig()
	if cfg.GamesDatabaseURL == "" {
		slog.Error("GAMES_DATABASE_URL is required and must point to the games database")
		os.Exit(1)
	}
	if cfg.JWTSecret == "" {
		slog.Error("JWT_SECRET is required (set it in .env)")
		os.Exit(1)
	}

	logLevel := logger.Warn
	if cfg.Env == "development" {
		logLevel = logger.Info
	}
	db, err := gorm.Open(postgres.Open(cfg.GamesDatabaseURL), &gorm.Config{
		Logger: logger.New(log.Default(), logger.Config{SlowThreshold: 500 * time.Millisecond, LogLevel: logLevel, ParameterizedQueries: true}),
	})
	if err != nil {
		slog.Error("failed connecting to games database", "err", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("games database pool unavailable", "err", err)
		os.Exit(1)
	}
	defer sqlDB.Close()
	maxConnections := min(max(cfg.DBMaxConnections, 1), 64)
	sqlDB.SetMaxOpenConns(maxConnections)
	sqlDB.SetMaxIdleConns(min(maxConnections, 8))
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	migrationCtx, cancelMigration := context.WithTimeout(context.Background(), 30*time.Second)
	err = games.RunMigrations(migrationCtx, db)
	cancelMigration()
	if err != nil {
		slog.Error("games schema migration failed", "err", err)
		os.Exit(1)
	}
	slog.Info("Games database schema ensured (players, ledger, recharges, sessions, stats, coin_orders)")

	svc := games.NewService(db, cfg)
	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler:           svc.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       8 * time.Second,
		WriteTimeout:      14 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	go func() {
		slog.Info("games-service listening", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("games-service failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	go svc.StartPFFRetryWorker(workerCtx)
	<-stop
	cancelWorker()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	slog.Info("games-service stopped cleanly")
}
