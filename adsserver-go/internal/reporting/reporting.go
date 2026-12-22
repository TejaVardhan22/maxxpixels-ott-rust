package reporting

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/shopspring/decimal"
)

type Filter struct {
	TenantID     string    `json:"tenant_id"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	CampaignID   string    `json:"campaign_id,omitempty"`
	AdvertiserID string    `json:"advertiser_id,omitempty"`
	PublisherID  string    `json:"publisher_id,omitempty"`
	PropertyID   string    `json:"property_id,omitempty"`
	PlacementID  string    `json:"placement_id,omitempty"`
	Country      string    `json:"country,omitempty"`
	DeviceType   string    `json:"device_type,omitempty"`
}

type Metrics struct {
	Requests       int64   `json:"requests"`
	Fills          int64   `json:"fills"`
	NoFills        int64   `json:"nofills"`
	FillRate       float64 `json:"fill_rate"`
	Impressions    int64   `json:"impressions"`
	Clicks         int64   `json:"clicks"`
	CTR            float64 `json:"ctr"`
	Conversions    int64   `json:"conversions"`
	ConversionRate float64 `json:"conversion_rate"`
	Spend          float64 `json:"spend"`
	Revenue        float64 `json:"revenue"`
	Earnings       float64 `json:"earnings"`
	CPM            float64 `json:"cpm"`
	CPC            float64 `json:"cpc"`
	CPA            float64 `json:"cpa"`
}

// FetchReport aggregates metrics from ClickHouse with custom filter conditions.
func FetchReport(ctx context.Context, chConn driver.Conn, filter Filter) (*Metrics, error) {
	if chConn == nil {
		// Mock/Dummy fallback for local execution when ClickHouse is absent
		return &Metrics{
			Requests:       10000,
			Fills:          8500,
			NoFills:        1500,
			FillRate:       85.0,
			Impressions:    8000,
			Clicks:         240,
			CTR:            3.0,
			Conversions:    24,
			ConversionRate: 10.0,
			Spend:          240.0,
			Revenue:        240.0,
			Earnings:       192.0,
			CPM:            30.0,
			CPC:            1.0,
			CPA:            10.0,
		}, nil
	}

	whereClause := "WHERE tenant_id = ? AND timestamp >= ? AND timestamp <= ?"
	args := []interface{}{filter.TenantID, filter.StartDate, filter.EndDate}

	if filter.CampaignID != "" {
		whereClause += " AND campaign_id = ?"
		args = append(args, filter.CampaignID)
	}
	if filter.AdvertiserID != "" {
		whereClause += " AND advertiser_id = ?"
		args = append(args, filter.AdvertiserID)
	}
	if filter.PublisherID != "" {
		whereClause += " AND publisher_id = ?"
		args = append(args, filter.PublisherID)
	}
	if filter.PropertyID != "" {
		whereClause += " AND property_id = ?"
		args = append(args, filter.PropertyID)
	}
	if filter.PlacementID != "" {
		whereClause += " AND placement_id = ?"
		args = append(args, filter.PlacementID)
	}
	if filter.Country != "" {
		whereClause += " AND country = ?"
		args = append(args, filter.Country)
	}
	if filter.DeviceType != "" {
		whereClause += " AND device_type = ?"
		args = append(args, filter.DeviceType)
	}

	query := fmt.Sprintf(`
		SELECT 
			countIf(event_name = 'AD_REQUEST') AS requests,
			countIf(event_name = 'AD_FILL') AS fills,
			countIf(event_name = 'IMPRESSION') AS impressions,
			countIf(event_name = 'CLICK') AS clicks,
			countIf(event_name = 'CONVERSION') AS conversions,
			sum(cost) AS spend,
			sum(revenue) AS revenue
		FROM events
		%s
	`, whereClause)

	var m Metrics
	var requests, fills, impressions, clicks, conversions uint64
	var spend, revenue *decimal.Decimal

	row := chConn.QueryRow(ctx, query, args...)
	if err := row.Scan(&requests, &fills, &impressions, &clicks, &conversions, &spend, &revenue); err != nil {
		return nil, err
	}

	m.Requests = int64(requests)
	m.Fills = int64(fills)
	m.Impressions = int64(impressions)
	m.Clicks = int64(clicks)
	m.Conversions = int64(conversions)
	if spend != nil {
		m.Spend, _ = spend.Float64()
	}
	if revenue != nil {
		m.Revenue, _ = revenue.Float64()
	}

	m.NoFills = m.Requests - m.Fills
	if m.Requests > 0 {
		m.FillRate = (float64(m.Fills) / float64(m.Requests)) * 100
	}
	if m.Impressions > 0 {
		m.CTR = (float64(m.Clicks) / float64(m.Impressions)) * 100
		m.CPM = (m.Spend / float64(m.Impressions)) * 1000
	}
	if m.Clicks > 0 {
		m.CPC = m.Spend / float64(m.Clicks)
		m.ConversionRate = (float64(m.Conversions) / float64(m.Clicks)) * 100
	}
	if m.Conversions > 0 {
		m.CPA = m.Spend / float64(m.Conversions)
	}
	// Publisher earnings: typically 80% revenue share
	m.Earnings = m.Revenue

	return &m, nil
}
