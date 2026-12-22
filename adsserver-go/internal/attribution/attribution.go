package attribution

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type Model string

const (
	ModelLastClick   Model = "LAST_CLICK"
	ModelFirstClick  Model = "FIRST_CLICK"
	ModelViewThrough Model = "VIEW_THROUGH"
)

type AttributedEvent struct {
	CampaignID  string    `json:"campaign_id"`
	AdGroupID   string    `json:"ad_group_id"`
	CreativeID  string    `json:"creative_id"`
	PublisherID string    `json:"publisher_id"`
	EventType   string    `json:"event_type"` // CLICK or IMPRESSION
	Timestamp   time.Time `json:"timestamp"`
}

// AttributeConversion queries ClickHouse events to associate a conversion with a prior click or impression.
func AttributeConversion(ctx context.Context, chConn driver.Conn, tenantID, advertiserID, userKey string, model Model, clickWindowDays, viewWindowDays int) (*AttributedEvent, error) {
	if chConn == nil {
		return nil, fmt.Errorf("clickhouse connection not available")
	}

	maxWindowDays := clickWindowDays
	if viewWindowDays > maxWindowDays {
		maxWindowDays = viewWindowDays
	}
	cutoff := time.Now().AddDate(0, 0, -maxWindowDays)

	// Fetch all clicks and impressions for this user/advertiser within the max window
	query := `
		SELECT event_name, campaign_id, ad_group_id, creative_id, publisher_id, timestamp
		FROM events
		WHERE tenant_id = ? AND advertiser_id = ? AND user_key = ? AND timestamp >= ? AND event_name IN ('CLICK', 'IMPRESSION')
		ORDER BY timestamp DESC
	`

	rows, err := chConn.Query(ctx, query, tenantID, advertiserID, userKey, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clicks []AttributedEvent
	var impressions []AttributedEvent

	for rows.Next() {
		var ev AttributedEvent
		var eventName string
		if err := rows.Scan(&eventName, &ev.CampaignID, &ev.AdGroupID, &ev.CreativeID, &ev.PublisherID, &ev.Timestamp); err != nil {
			return nil, err
		}
		ev.EventType = eventName

		if eventName == "CLICK" {
			// Validate against click attribution window
			if time.Since(ev.Timestamp) <= time.Duration(clickWindowDays)*24*time.Hour {
				clicks = append(clicks, ev)
			}
		} else if eventName == "IMPRESSION" {
			// Validate against view attribution window
			if time.Since(ev.Timestamp) <= time.Duration(viewWindowDays)*24*time.Hour {
				impressions = append(impressions, ev)
			}
		}
	}

	// Apply attribution models
	switch model {
	case ModelLastClick:
		if len(clicks) > 0 {
			return &clicks[0], nil // Most recent click
		}
		// Fallback to view-through if enabled as secondary check
		if len(impressions) > 0 {
			return &impressions[0], nil
		}

	case ModelFirstClick:
		if len(clicks) > 0 {
			return &clicks[len(clicks)-1], nil // Oldest click in window
		}
		if len(impressions) > 0 {
			return &impressions[len(impressions)-1], nil
		}

	case ModelViewThrough:
		if len(impressions) > 0 {
			return &impressions[0], nil // Most recent impression
		}
	}

	return nil, nil // No matching touchpoint
}
