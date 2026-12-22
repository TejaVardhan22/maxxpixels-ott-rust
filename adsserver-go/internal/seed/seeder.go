package seed

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"adsserver-go/internal/auth"
	"adsserver-go/pkg/logger"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

func Run(ctx context.Context, pgPool *pgxpool.Pool, chConn driver.Conn) error {
	logger.Info("Starting database seed and migration utility...")

	// 1. Run Postgres Migrations
	logger.Info("Executing Postgres migrations...")
	pgMigrationPath := "migrations/postgres/000001_init.up.sql"
	sqlBytes, err := os.ReadFile(pgMigrationPath)
	if err != nil {
		return fmt.Errorf("failed to read Postgres migration file: %w", err)
	}

	statements := strings.Split(string(sqlBytes), ";")
	for _, stmt := range statements {
		trimmed := strings.TrimSpace(stmt)
		if trimmed == "" {
			continue
		}
		if strings.Contains(strings.ToUpper(trimmed), "CREATE EXTENSION") {
			_, _ = pgPool.Exec(ctx, trimmed)
			continue
		}
		_, err = pgPool.Exec(ctx, trimmed)
		if err != nil {
			// Failures in migration are warned but not fatal if columns already exist
			logger.Warn("Migration statement error", "stmt", trimmed, "error", err.Error())
		}
	}
	logger.Info("Postgres migrations executed.")

	// 2. Postgres Seed Data with stable UUIDs
	tenantID := "11111111-1111-1111-1111-111111111111"
	logger.Info("Seeding default Tenant...")
	_, err = pgPool.Exec(ctx, "INSERT INTO tenants (id, name, status) VALUES ($1, $2, $3) ON CONFLICT (id) DO NOTHING", tenantID, "Nike Global Media", "ACTIVE")
	if err != nil {
		return fmt.Errorf("failed to seed default tenant: %w", err)
	}

	pwdHash, _ := auth.HashPassword("password")
	logger.Info("Seeding default Users...")
	_, err = pgPool.Exec(ctx, "INSERT INTO users (tenant_id, email, password_hash, role) VALUES ($1, $2, $3, $4) ON CONFLICT (email) DO NOTHING", tenantID, "nike.admin@maxads.com", pwdHash, "TENANT_ADMIN")
	if err != nil {
		return fmt.Errorf("failed to seed tenant owner user: %w", err)
	}
	_, err = pgPool.Exec(ctx, "INSERT INTO users (tenant_id, email, password_hash, role) VALUES ($1, $2, $3, $4) ON CONFLICT (email) DO NOTHING", tenantID, "alex.vance@stitch-adserver.io", pwdHash, "SUPER_ADMIN")
	if err != nil {
		return fmt.Errorf("failed to seed super admin user: %w", err)
	}

	advID := "22222222-2222-2222-2222-222222222222"
	logger.Info("Seeding default Advertiser...")
	_, err = pgPool.Exec(ctx, `INSERT INTO advertisers (id, tenant_id, name, legal_name, status, industry, website, billing_email, timezone, currency) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (id) DO NOTHING`,
		advID, tenantID, "Nike Global Media", "Nike Global Media LLC", "ACTIVE", "Retail", "https://nike.com", "ads@nike.com", "UTC", "USD")
	if err != nil {
		return fmt.Errorf("failed to seed advertiser: %w", err)
	}

	logger.Info("Seeding default Wallet...")
	_, _ = pgPool.Exec(ctx, `INSERT INTO wallets (tenant_id, advertiser_id, balance, currency) 
		VALUES ($1, $2, 50000.0000, $3) ON CONFLICT DO NOTHING`,
		tenantID, advID, "USD")
	// Enforce balance update in case wallet already existed with 0 balance
	_, err = pgPool.Exec(ctx, `UPDATE wallets SET balance = 50000.0000 WHERE advertiser_id = $1`, advID)
	if err != nil {
		return fmt.Errorf("failed to seed/update wallet balance: %w", err)
	}

	pubID := "33333333-3333-3333-3333-333333333333"
	logger.Info("Seeding default Publisher...")
	_, err = pgPool.Exec(ctx, `INSERT INTO publishers (id, tenant_id, name, status, website, billing_email, timezone, currency) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (id) DO NOTHING`,
		pubID, tenantID, "Stitch Publishing", "ACTIVE", "https://stitch-publishing.com", "publisher@stitch.com", "UTC", "USD")
	if err != nil {
		return fmt.Errorf("failed to seed publisher: %w", err)
	}

	propID := "44444444-4444-4444-4444-444444444444"
	logger.Info("Seeding default Property...")
	_, err = pgPool.Exec(ctx, `INSERT INTO properties (id, publisher_id, tenant_id, name, type, status, domain_or_bundle, verification_status) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (id) DO NOTHING`,
		propID, pubID, tenantID, "Stitch News Website", "WEBSITE", "ACTIVE", "stitch-news.com", "VERIFIED")
	if err != nil {
		return fmt.Errorf("failed to seed property: %w", err)
	}

	plID := "55555555-5555-5555-5555-555555555555"
	logger.Info("Seeding default Placement...")
	_, err = pgPool.Exec(ctx, `INSERT INTO placements (id, property_id, tenant_id, name, type, width, height, minimum_duration, maximum_duration, floor_price, currency, status) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT (id) DO NOTHING`,
		plID, propID, tenantID, "Stitch Main Banner", "BANNER", 300, 250, 0, 0, 1.50, "USD", "ACTIVE")
	if err != nil {
		return fmt.Errorf("failed to seed placement: %w", err)
	}

	campID := "66666666-6666-6666-6666-666666666666"
	logger.Info("Seeding default Campaign...")
	_, err = pgPool.Exec(ctx, `INSERT INTO campaigns (id, advertiser_id, tenant_id, name, objective, status, start_at, end_at, daily_budget, total_budget, currency, bid_strategy, billing_model, priority, pacing_mode, timezone) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16) ON CONFLICT (id) DO NOTHING`,
		campID, advID, tenantID, "Nike Air Max Launch Campaign", "Conversions", "APPROVED", time.Now().AddDate(0, 0, -30), time.Now().AddDate(0, 0, 30), 1000.0000, 30000.0000, "USD", "AUTO", "CPM", 1, "STANDARD", "UTC")
	if err != nil {
		return fmt.Errorf("failed to seed campaign: %w", err)
	}

	agID := "77777777-7777-7777-7777-777777777777"
	logger.Info("Seeding default AdGroup...")
	_, err = pgPool.Exec(ctx, `INSERT INTO ad_groups (id, campaign_id, tenant_id, name, status, bid_amount, bid_strategy, daily_budget, frequency_cap_json, start_at, end_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT (id) DO NOTHING`,
		agID, campID, tenantID, "Men's Shoes Targeting AdGroup", "ACTIVE", 2.5000, "AUTO", 1000.0000, "{}", time.Now().AddDate(0, 0, -30), time.Now().AddDate(0, 0, 30))
	if err != nil {
		return fmt.Errorf("failed to seed adgroup: %w", err)
	}

	crID := "88888888-8888-8888-8888-888888888888"
	logger.Info("Seeding default Creative...")
	_, err = pgPool.Exec(ctx, `INSERT INTO creatives (id, advertiser_id, tenant_id, name, type, status, asset_url, destination_url, click_url, headline, description, cta, width, height, duration, mime_type, file_size, checksum, approval_status) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19) ON CONFLICT (id) DO NOTHING`,
		crID, advID, tenantID, "Nike Air Max 300x250 Banner", "IMAGE", "ACTIVE",
		"https://images.unsplash.com/photo-1542291026-7eec264c27ff?auto=format&fit=crop&w=600&q=80",
		"https://www.nike.com/air-max", nil, nil, nil, nil, 300, 250, nil, nil, nil, nil, "APPROVED")
	if err != nil {
		return fmt.Errorf("failed to seed creative: %w", err)
	}

	logger.Info("Seeding default AdGroup Creative mapping...")
	_, _ = pgPool.Exec(ctx, "INSERT INTO ad_group_creatives (ad_group_id, creative_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", agID, crID)

	logger.Info("PostgreSQL database seeding completed successfully.")

	// 3. Clickhouse Migrations & Seeding
	if chConn != nil {
		logger.Info("Executing ClickHouse migrations...")
		chMigrationPath := "migrations/clickhouse/000001_events.sql"
		chBytes, err := os.ReadFile(chMigrationPath)
		if err != nil {
			return fmt.Errorf("failed to read ClickHouse migration file: %w", err)
		}

		chStatements := strings.Split(string(chBytes), ";")
		for _, stmt := range chStatements {
			trimmed := strings.TrimSpace(stmt)
			if trimmed == "" {
				continue
			}
			err = chConn.Exec(ctx, trimmed)
			if err != nil {
				logger.Warn("ClickHouse migration statement error", "stmt", trimmed, "error", err.Error())
			}
		}
		logger.Info("ClickHouse migrations executed.")

		// Clickhouse events seeding
		var count uint64
		err = chConn.QueryRow(ctx, "SELECT count() FROM events").Scan(&count)
		if err == nil && count == 0 {
			logger.Info("Seeding ClickHouse events...")
			tUUID := uuid.MustParse(tenantID)
			aUUID := uuid.MustParse(advID)
			cUUID := uuid.MustParse(campID)
			agUUID := uuid.MustParse(agID)
			crUUID := uuid.MustParse(crID)
			pUUID := uuid.MustParse(pubID)
			plUUID := uuid.MustParse(plID)
			prUUID := uuid.MustParse(propID)

			batch, err := chConn.PrepareBatch(ctx, `
				INSERT INTO events (
					event_id, timestamp, event_name, tenant_id, advertiser_id, 
					campaign_id, ad_group_id, creative_id, publisher_id, placement_id, 
					property_id, request_id, user_key, country, region, 
					device_type, os, browser, format, cost, 
					revenue, fraud_score, fraud_status, metadata
				)
			`)
			if err != nil {
				return fmt.Errorf("failed to prepare Clickhouse event batch: %w", err)
			}

			now := time.Now()
			r := rand.New(rand.NewSource(42))
			zeroDec := decimal.NewFromFloat(0.0)

			for d := 30; d >= 0; d-- {
				day := now.AddDate(0, 0, -d)
				dailyRequests := 100 + r.Intn(100) // 100-200 requests per day for local test efficiency

				for i := 0; i < dailyRequests; i++ {
					timestamp := day.Add(time.Duration(r.Intn(24)) * time.Hour).
						Add(time.Duration(r.Intn(60)) * time.Minute)

					// AD_REQUEST
					_ = batch.Append(
						uuid.New(), timestamp, "AD_REQUEST", tUUID, aUUID,
						cUUID, agUUID, crUUID, pUUID, plUUID,
						prUUID, uuid.New(), "user_key_1", "US", "CA",
						"MOBILE", "iOS", "Safari", "300x250", zeroDec,
						zeroDec, float32(0.0), "VALID", "{}",
					)

					// 85% Fill Rate
					if r.Float64() < 0.85 {
						_ = batch.Append(
							uuid.New(), timestamp, "AD_FILL", tUUID, aUUID,
							cUUID, agUUID, crUUID, pUUID, plUUID,
							prUUID, uuid.New(), "user_key_1", "US", "CA",
							"MOBILE", "iOS", "Safari", "300x250", zeroDec,
							zeroDec, float32(0.0), "VALID", "{}",
						)

						// 95% Impression Rate
						if r.Float64() < 0.95 {
							cpm := 3.0 + r.Float64()*2.0
							cost := cpm / 1000.0
							rev := cost * 1.25 // 20% margin

							_ = batch.Append(
								uuid.New(), timestamp, "IMPRESSION", tUUID, aUUID,
								cUUID, agUUID, crUUID, pUUID, plUUID,
								prUUID, uuid.New(), "user_key_1", "US", "CA",
								"MOBILE", "iOS", "Safari", "300x250", decimal.NewFromFloat(cost),
								decimal.NewFromFloat(rev), float32(0.0), "VALID", "{}",
							)

							// 3% Click-Through Rate
							if r.Float64() < 0.03 {
								_ = batch.Append(
									uuid.New(), timestamp, "CLICK", tUUID, aUUID,
									cUUID, agUUID, crUUID, pUUID, plUUID,
									prUUID, uuid.New(), "user_key_1", "US", "CA",
									"MOBILE", "iOS", "Safari", "300x250", zeroDec,
									zeroDec, float32(0.0), "VALID", "{}",
								)

								// 10% Conversion Rate
								if r.Float64() < 0.10 {
									_ = batch.Append(
										uuid.New(), timestamp, "CONVERSION", tUUID, aUUID,
										cUUID, agUUID, crUUID, pUUID, plUUID,
										prUUID, uuid.New(), "user_key_1", "US", "CA",
										"MOBILE", "iOS", "Safari", "300x250", zeroDec,
										zeroDec, float32(0.0), "VALID", "{}",
									)
								}
							}
						}
					}
				}
			}

			err = batch.Send()
			if err != nil {
				return fmt.Errorf("failed to send Clickhouse event batch: %w", err)
			}
			logger.Info("ClickHouse event seeding completed.")
		}
	}

	return nil
}
