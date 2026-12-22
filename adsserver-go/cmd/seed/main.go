package main

import (
	"context"
	"os"
	"strings"
	"time"

	"adsserver-go/internal/auth"
	"adsserver-go/internal/config"
	"adsserver-go/internal/repository"
	"adsserver-go/pkg/logger"
)

func main() {
	logger.Init()
	logger.Info("Starting database seed and migration utility...")

	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Connect to PostgreSQL
	pgPool, err := repository.NewPostgresPool(ctx, cfg.PostgresURL)
	if err != nil {
		logger.Error("Postgres connection failed", err)
		os.Exit(1)
	}
	defer pgPool.Close()

	// 2. Read and run Postgres Migrations
	logger.Info("Executing Postgres migrations...")
	pgMigrationPath := "migrations/postgres/000001_init.up.sql"
	sqlBytes, err := os.ReadFile(pgMigrationPath)
	if err != nil {
		logger.Error("Failed to read Postgres migration file", err)
		os.Exit(1)
	}

	// We split migration statements by semicolon for clean execution
	statements := strings.Split(string(sqlBytes), ";")
	for _, stmt := range statements {
		trimmed := strings.TrimSpace(stmt)
		if trimmed == "" {
			continue
		}
		// Skip extension command if it fails due to lack of superuser privileges
		if strings.Contains(strings.ToUpper(trimmed), "CREATE EXTENSION") {
			_, _ = pgPool.Exec(ctx, trimmed)
			continue
		}
		_, err = pgPool.Exec(ctx, trimmed)
		if err != nil {
			logger.Warn("Migration statement error", "stmt", trimmed, "error", err.Error())
		}
	}
	logger.Info("Postgres migrations executed.")

	// 3. Seed default Tenant
	repo := repository.NewPostgresRepository(pgPool)
	tenantID := "11111111-1111-1111-1111-111111111111"
	
	var existingTenantName string
	err = pgPool.QueryRow(ctx, "SELECT name FROM tenants WHERE id = $1", tenantID).Scan(&existingTenantName)
	if err != nil {
		logger.Info("Seeding default Tenant...")
		_, err = pgPool.Exec(ctx, "INSERT INTO tenants (id, name, status) VALUES ($1, $2, $3)", tenantID, "Nike Global Media", "ACTIVE")
		if err != nil {
			logger.Error("Failed to seed default tenant", err)
			os.Exit(1)
		}
	}

	// 4. Seed default Users
	pwdHash, _ := auth.HashPassword("password")

	// Tenant Owner
	var uID1 string
	err = pgPool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", "nike.admin@maxads.com").Scan(&uID1)
	if err != nil {
		logger.Info("Seeding default Tenant Owner user...")
		_, err = pgPool.Exec(ctx, "INSERT INTO users (tenant_id, email, password_hash, role) VALUES ($1, $2, $3, $4)",
			tenantID, "nike.admin@maxads.com", pwdHash, "TENANT_ADMIN")
		if err != nil {
			logger.Error("Failed to seed owner user", err)
			os.Exit(1)
		}
	}

	// Super Admin
	var uID2 string
	err = pgPool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", "alex.vance@stitch-adserver.io").Scan(&uID2)
	if err != nil {
		logger.Info("Seeding default Super Admin user...")
		_, err = pgPool.Exec(ctx, "INSERT INTO users (tenant_id, email, password_hash, role) VALUES ($1, $2, $3, $4)",
			tenantID, "alex.vance@stitch-adserver.io", pwdHash, "SUPER_ADMIN")
		if err != nil {
			logger.Error("Failed to seed super admin user", err)
			os.Exit(1)
		}
	}

	// 5. Seed default Advertiser & Wallet
	var advID string
	err = pgPool.QueryRow(ctx, "SELECT id FROM advertisers WHERE tenant_id = $1 LIMIT 1", tenantID).Scan(&advID)
	if err != nil {
		logger.Info("Seeding default Advertiser and Wallet...")
		// Create advertiser
		adv := &repository.Advertiser{
			TenantID:     tenantID,
			Name:         "Nike Global Media",
			LegalName:    "Nike Global Media LLC",
			Status:       "ACTIVE",
			Industry:     "Retail",
			Website:      "https://nike.com",
			BillingEmail: "ads@nike.com",
			Timezone:     "UTC",
			Currency:     "USD",
		}
		advCreated, err := repo.CreateAdvertiser(ctx, adv)
		if err != nil {
			logger.Error("Failed to seed default advertiser", err)
			os.Exit(1)
		}
		
		// Create wallet
		_, err = repo.CreateWallet(ctx, tenantID, advCreated.ID, "USD")
		if err != nil {
			logger.Error("Failed to seed wallet for advertiser", err)
			os.Exit(1)
		}
	}

	logger.Info("Database seeding completed successfully.")
}
