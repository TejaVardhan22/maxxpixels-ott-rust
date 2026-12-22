package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"adsserver-go/pkg/money"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// === Tenants ===

func (r *PostgresRepository) CreateTenant(ctx context.Context, name string) (*Tenant, error) {
	var t Tenant
	query := `INSERT INTO tenants (name) VALUES ($1) RETURNING id, name, status, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, name).Scan(&t.ID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create tenant failed: %w", err)
	}
	return &t, nil
}

func (r *PostgresRepository) GetTenant(ctx context.Context, id string) (*Tenant, error) {
	var t Tenant
	query := `SELECT id, name, status, created_at, updated_at FROM tenants WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(&t.ID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &t, nil
}

// === Users ===

func (r *PostgresRepository) CreateUser(ctx context.Context, tenantID, email, passwordHash, role string) (*User, error) {
	var u User
	query := `INSERT INTO users (tenant_id, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id, tenant_id, email, role, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, tenantID, email, passwordHash, role).Scan(&u.ID, &u.TenantID, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	query := `SELECT id, tenant_id, email, password_hash, role, created_at, updated_at FROM users WHERE email = $1`
	err := r.pool.QueryRow(ctx, query, email).Scan(&u.ID, &u.TenantID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &u, nil
}

// === Advertisers ===

func (r *PostgresRepository) CreateAdvertiser(ctx context.Context, a *Advertiser) (*Advertiser, error) {
	query := `INSERT INTO advertisers (tenant_id, name, legal_name, status, industry, website, billing_email, timezone, currency) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, a.TenantID, a.Name, a.LegalName, a.Status, a.Industry, a.Website, a.BillingEmail, a.Timezone, a.Currency).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *PostgresRepository) GetAdvertiser(ctx context.Context, tenantID, id string) (*Advertiser, error) {
	var a Advertiser
	query := `SELECT id, tenant_id, name, legal_name, status, industry, website, billing_email, timezone, currency, created_at, updated_at 
	          FROM advertisers WHERE tenant_id = $1 AND id = $2`
	err := r.pool.QueryRow(ctx, query, tenantID, id).Scan(
		&a.ID, &a.TenantID, &a.Name, &a.LegalName, &a.Status, &a.Industry, &a.Website, &a.BillingEmail, &a.Timezone, &a.Currency, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &a, nil
}

// === Publishers ===

func (r *PostgresRepository) CreatePublisher(ctx context.Context, p *Publisher) (*Publisher, error) {
	query := `INSERT INTO publishers (tenant_id, name, status, website, billing_email, timezone, currency) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, p.TenantID, p.Name, p.Status, p.Website, p.BillingEmail, p.Timezone, p.Currency).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PostgresRepository) GetPublisher(ctx context.Context, tenantID, id string) (*Publisher, error) {
	var p Publisher
	query := `SELECT id, tenant_id, name, status, website, billing_email, timezone, currency, created_at, updated_at 
	          FROM publishers WHERE tenant_id = $1 AND id = $2`
	err := r.pool.QueryRow(ctx, query, tenantID, id).Scan(
		&p.ID, &p.TenantID, &p.Name, &p.Status, &p.Website, &p.BillingEmail, &p.Timezone, &p.Currency, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &p, nil
}

// === Properties & Placements ===

func (r *PostgresRepository) CreateProperty(ctx context.Context, p *Property) (*Property, error) {
	query := `INSERT INTO properties (publisher_id, tenant_id, name, type, status, domain_or_bundle, verification_status) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, p.PublisherID, p.TenantID, p.Name, p.Type, p.Status, p.DomainOrBundle, p.VerificationStatus).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PostgresRepository) GetPlacement(ctx context.Context, tenantID, id string) (*Placement, error) {
	var pl Placement
	query := `SELECT id, property_id, tenant_id, name, type, width, height, minimum_duration, maximum_duration, floor_price, currency, status, allowed_categories, blocked_categories, created_at, updated_at 
	          FROM placements WHERE tenant_id = $1 AND id = $2`
	err := r.pool.QueryRow(ctx, query, tenantID, id).Scan(
		&pl.ID, &pl.PropertyID, &pl.TenantID, &pl.Name, &pl.Type, &pl.Width, &pl.Height, &pl.MinimumDuration, &pl.MaximumDuration, &pl.FloorPrice, &pl.Currency, &pl.Status, &pl.AllowedCategories, &pl.BlockedCategories, &pl.CreatedAt, &pl.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &pl, nil
}

func (r *PostgresRepository) CreatePlacement(ctx context.Context, pl *Placement) (*Placement, error) {
	query := `INSERT INTO placements (property_id, tenant_id, name, type, width, height, minimum_duration, maximum_duration, floor_price, currency, status, allowed_categories, blocked_categories) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, pl.PropertyID, pl.TenantID, pl.Name, pl.Type, pl.Width, pl.Height, pl.MinimumDuration, pl.MaximumDuration, pl.FloorPrice, pl.Currency, pl.Status, pl.AllowedCategories, pl.BlockedCategories).Scan(&pl.ID, &pl.CreatedAt, &pl.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return pl, nil
}

// === Campaigns & AdGroups & Creatives ===

func (r *PostgresRepository) CreateCampaign(ctx context.Context, c *Campaign) (*Campaign, error) {
	query := `INSERT INTO campaigns (advertiser_id, tenant_id, name, objective, status, start_at, end_at, daily_budget, total_budget, currency, bid_strategy, billing_model, priority, pacing_mode, timezone) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, c.AdvertiserID, c.TenantID, c.Name, c.Objective, c.Status, c.StartAt, c.EndAt, c.DailyBudget, c.TotalBudget, c.Currency, c.BidStrategy, c.BillingModel, c.Priority, c.PacingMode, c.Timezone).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *PostgresRepository) CreateAdGroup(ctx context.Context, ag *AdGroup) (*AdGroup, error) {
	query := `INSERT INTO ad_groups (campaign_id, tenant_id, name, status, bid_amount, bid_strategy, daily_budget, frequency_cap_json, start_at, end_at) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, ag.CampaignID, ag.TenantID, ag.Name, ag.Status, ag.BidAmount, ag.BidStrategy, ag.DailyBudget, ag.FrequencyCapJSON, ag.StartAt, ag.EndAt).Scan(&ag.ID, &ag.CreatedAt, &ag.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return ag, nil
}

func (r *PostgresRepository) CreateCreative(ctx context.Context, cr *Creative) (*Creative, error) {
	query := `INSERT INTO creatives (advertiser_id, tenant_id, name, type, status, asset_url, destination_url, click_url, headline, description, cta, width, height, duration, mime_type, file_size, checksum, approval_status) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, cr.AdvertiserID, cr.TenantID, cr.Name, cr.Type, cr.Status, cr.AssetURL, cr.DestinationURL, cr.ClickURL, cr.Headline, cr.Description, cr.CTA, cr.Width, cr.Height, cr.Duration, cr.MimeType, cr.FileSize, cr.Checksum, cr.ApprovalStatus).Scan(&cr.ID, &cr.CreatedAt, &cr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return cr, nil
}

func (r *PostgresRepository) LinkCreativeToAdGroup(ctx context.Context, adGroupID, creativeID string) error {
	query := `INSERT INTO ad_group_creatives (ad_group_id, creative_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.pool.Exec(ctx, query, adGroupID, creativeID)
	return err
}

func (r *PostgresRepository) CreateTargetingRule(ctx context.Context, rule *TargetingRule) (*TargetingRule, error) {
	query := `INSERT INTO targeting_rules (ad_group_id, tenant_id, rule_type, operator, values) 
	          VALUES ($1, $2, $3, $4, $5) 
	          RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, rule.AdGroupID, rule.TenantID, rule.RuleType, rule.Operator, rule.Values).Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return rule, nil
}

// === Wallets & Billing ===

func (r *PostgresRepository) CreateWallet(ctx context.Context, tenantID, advertiserID string, currency string) (*Wallet, error) {
	var w Wallet
	query := `INSERT INTO wallets (tenant_id, advertiser_id, balance, currency) VALUES ($1, $2, 0.0000, $3) RETURNING id, tenant_id, advertiser_id, balance, currency, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, tenantID, advertiserID, currency).Scan(&w.ID, &w.TenantID, &w.AdvertiserID, &w.Balance, &w.Currency, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *PostgresRepository) GetWalletBalance(ctx context.Context, tenantID, advertiserID string) (*Wallet, error) {
	var w Wallet
	query := `SELECT id, advertiser_id, tenant_id, balance, currency, created_at, updated_at FROM wallets WHERE tenant_id = $1 AND advertiser_id = $2`
	err := r.pool.QueryRow(ctx, query, tenantID, advertiserID).Scan(&w.ID, &w.AdvertiserID, &w.TenantID, &w.Balance, &w.Currency, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &w, nil
}

func (r *PostgresRepository) ExecuteWalletTransaction(ctx context.Context, tenantID string, walletID string, amount money.Decimal, txType string, refID *string, desc *string, idempotencyKey *string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Deduplicate if idempotencyKey is supplied
	if idempotencyKey != nil {
		var exists bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM wallet_transactions WHERE tenant_id = $1 AND idempotency_key = $2)`, tenantID, *idempotencyKey).Scan(&exists)
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("transaction already processed: %s", *idempotencyKey)
		}
	}

	// Lock the wallet row to prevent balance race conditions
	var currentBalance money.Decimal
	err = tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE id = $1 FOR UPDATE`, walletID).Scan(&currentBalance)
	if err != nil {
		return err
	}

	newBalance := currentBalance.Add(amount)
	if txType == "SPEND_DEBIT" && newBalance.LessThan(money.Zero) {
		return fmt.Errorf("insufficient balance: current %s, debiting %s", currentBalance.String(), amount.String())
	}

	// Update Wallet balance
	_, err = tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, walletID)
	if err != nil {
		return err
	}

	// Insert transaction log
	_, err = tx.Exec(ctx, `INSERT INTO wallet_transactions (wallet_id, tenant_id, amount, type, reference_id, description, idempotency_key) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		walletID, tenantID, amount, txType, refID, desc, idempotencyKey)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// === API Key Management ===

func (r *PostgresRepository) RegisterAPIKey(ctx context.Context, tenantID, name, rawKey string, roles []string, expiresAt *time.Time) error {
	hasher := sha256.New()
	hasher.Write([]byte(rawKey))
	hashedKey := hex.EncodeToString(hasher.Sum(nil))

	query := `INSERT INTO api_keys (tenant_id, name, hashed_key, roles, expires_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.pool.Exec(ctx, query, tenantID, name, hashedKey, roles, expiresAt)
	return err
}

// === Cache Warming Data ===

type ActiveCampaignDetails struct {
	Campaign      Campaign
	AdGroup       AdGroup
	Creative      Creative
	TargetingRules []TargetingRule
}

func (r *PostgresRepository) FetchAllActiveCampaigns(ctx context.Context) ([]ActiveCampaignDetails, error) {
	// Query joining Campaigns, AdGroups, Creatives, and target details
	query := `
		SELECT 
			c.id, c.advertiser_id, c.tenant_id, c.name, c.objective, c.status, c.start_at, c.end_at, c.daily_budget, c.total_budget, c.currency, c.bid_strategy, c.billing_model, c.priority, c.pacing_mode, c.timezone,
			ag.id, ag.name, ag.status, ag.bid_amount, ag.bid_strategy, ag.daily_budget, ag.frequency_cap_json, ag.start_at, ag.end_at,
			cr.id, cr.name, cr.type, cr.status, cr.asset_url, cr.destination_url, cr.click_url, cr.headline, cr.description, cr.cta, cr.width, cr.height, cr.duration, cr.mime_type, cr.file_size, cr.checksum, cr.approval_status
		FROM campaigns c
		JOIN ad_groups ag ON c.id = ag.campaign_id AND ag.status = 'ACTIVE'
		JOIN ad_group_creatives agc ON ag.id = agc.ad_group_id AND agc.status = 'ACTIVE'
		JOIN creatives cr ON agc.creative_id = cr.id AND cr.status = 'ACTIVE' AND cr.approval_status = 'APPROVED'
		WHERE c.status = 'APPROVED' AND c.start_at <= NOW() AND c.end_at >= NOW()
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []ActiveCampaignDetails
	for rows.Next() {
		var d ActiveCampaignDetails
		err = rows.Scan(
			&d.Campaign.ID, &d.Campaign.AdvertiserID, &d.Campaign.TenantID, &d.Campaign.Name, &d.Campaign.Objective, &d.Campaign.Status, &d.Campaign.StartAt, &d.Campaign.EndAt, &d.Campaign.DailyBudget, &d.Campaign.TotalBudget, &d.Campaign.Currency, &d.Campaign.BidStrategy, &d.Campaign.BillingModel, &d.Campaign.Priority, &d.Campaign.PacingMode, &d.Campaign.Timezone,
			&d.AdGroup.ID, &d.AdGroup.Name, &d.AdGroup.Status, &d.AdGroup.BidAmount, &d.AdGroup.BidStrategy, &d.AdGroup.DailyBudget, &d.AdGroup.FrequencyCapJSON, &d.AdGroup.StartAt, &d.AdGroup.EndAt,
			&d.Creative.ID, &d.Creative.Name, &d.Creative.Type, &d.Creative.Status, &d.Creative.AssetURL, &d.Creative.DestinationURL, &d.Creative.ClickURL, &d.Creative.Headline, &d.Creative.Description, &d.Creative.CTA, &d.Creative.Width, &d.Creative.Height, &d.Creative.Duration, &d.Creative.MimeType, &d.Creative.FileSize, &d.Creative.Checksum, &d.Creative.ApprovalStatus,
		)
		if err != nil {
			return nil, err
		}
		d.AdGroup.CampaignID = d.Campaign.ID
		d.AdGroup.TenantID = d.Campaign.TenantID
		d.Creative.AdvertiserID = d.Campaign.AdvertiserID
		d.Creative.TenantID = d.Campaign.TenantID
		details = append(details, d)
	}

	// Fetch targeting rules for each ad group
	for i := range details {
		rulesQuery := `SELECT id, ad_group_id, tenant_id, rule_type, operator, values FROM targeting_rules WHERE ad_group_id = $1`
		rulesRows, err := r.pool.Query(ctx, rulesQuery, details[i].AdGroup.ID)
		if err != nil {
			return nil, err
		}
		for rulesRows.Next() {
			var tr TargetingRule
			if err := rulesRows.Scan(&tr.ID, &tr.AdGroupID, &tr.TenantID, &tr.RuleType, &tr.Operator, &tr.Values); err == nil {
				details[i].TargetingRules = append(details[i].TargetingRules, tr)
			}
		}
		rulesRows.Close()
	}

	return details, nil
}

func (r *PostgresRepository) ListCampaigns(ctx context.Context, tenantID string) ([]Campaign, error) {
	query := `SELECT id, advertiser_id, tenant_id, name, objective, status, start_at, end_at, daily_budget, total_budget, currency, bid_strategy, billing_model, priority, pacing_mode, timezone, created_at, updated_at 
	          FROM campaigns WHERE tenant_id = $1`
	rows, err := r.pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Campaign
	for rows.Next() {
		var c Campaign
		err = rows.Scan(&c.ID, &c.AdvertiserID, &c.TenantID, &c.Name, &c.Objective, &c.Status, &c.StartAt, &c.EndAt, &c.DailyBudget, &c.TotalBudget, &c.Currency, &c.BidStrategy, &c.BillingModel, &c.Priority, &c.PacingMode, &c.Timezone, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (r *PostgresRepository) ListCreatives(ctx context.Context, tenantID string) ([]Creative, error) {
	query := `SELECT id, advertiser_id, tenant_id, name, type, status, asset_url, destination_url, click_url, headline, description, cta, width, height, duration, mime_type, file_size, checksum, approval_status, created_at, updated_at 
	          FROM creatives WHERE tenant_id = $1`
	rows, err := r.pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Creative
	for rows.Next() {
		var cr Creative
		err = rows.Scan(&cr.ID, &cr.AdvertiserID, &cr.TenantID, &cr.Name, &cr.Type, &cr.Status, &cr.AssetURL, &cr.DestinationURL, &cr.ClickURL, &cr.Headline, &cr.Description, &cr.CTA, &cr.Width, &cr.Height, &cr.Duration, &cr.MimeType, &cr.FileSize, &cr.Checksum, &cr.ApprovalStatus, &cr.CreatedAt, &cr.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, cr)
	}
	return list, nil
}
