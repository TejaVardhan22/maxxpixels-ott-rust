package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"adsserver-go/internal/analytics"
	"adsserver-go/internal/budget"
	"adsserver-go/internal/cache"
	"adsserver-go/internal/config"
	"adsserver-go/pkg/logger"

	"strings"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

func main() {
	logger.Init()
	logger.Info("Starting Antigravity Event Pipeline Worker...")

	cfg := config.Load()

	// Connect to Redis
	redisClient, err := cache.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		logger.Error("Worker Redis connection failed", err)
		panic(err)
	}

	// Connect to ClickHouse (gracefully ignore if absent)
	chConn, err := analytics.NewClickHouseClient(cfg.ClickHouseAddr, cfg.ClickHouseUser, cfg.ClickHousePassword, cfg.ClickHouseDB)
	if err != nil {
		logger.Warn("ClickHouse unavailable. Event consumer will log to standard output and skip DB inserts.", "error", err.Error())
	}

	ctx := context.Background()

	// Start asynchronous runners
	brokers := strings.Split(cfg.RedpandaBrokers, ",")
	go runEventConsumer(ctx, brokers, chConn, "ads.events")
	go runEventConsumer(ctx, brokers, chConn, "conversions.events")
	go runBudgetReconciliation(ctx, redisClient)

	// Keep main alive
	logger.Info("Worker pipeline successfully running. Press CTRL+C to exit.")
	select {}
}

func runEventConsumer(ctx context.Context, brokers []string, chConn driver.Conn, topic string) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  "analytics-consumer-group",
		MinBytes: 10,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	logger.Info(fmt.Sprintf("Started Kafka consumer for topic: %s", topic))

	type msgOffset struct {
		msg kafka.Message
		err error
	}
	ch := make(chan msgOffset, 100)

	// Fetch loop in background
	go func() {
		for {
			m, err := reader.FetchMessage(ctx)
			select {
			case <-ctx.Done():
				return
			case ch <- msgOffset{m, err}:
				if err != nil {
					return
				}
			}
		}
	}()

	var batch []analytics.Event
	var messagesToCommit []kafka.Message
	maxBatchSize := 100
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	flush := func() {
		if len(batch) > 0 {
			flushEvents(ctx, chConn, batch)
			batch = nil
		}
		if len(messagesToCommit) > 0 {
			if err := reader.CommitMessages(ctx, messagesToCommit...); err != nil {
				logger.Error("Failed to commit Kafka offsets", err)
			}
			messagesToCommit = nil
		}
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case <-ticker.C:
			flush()
		case mo := <-ch:
			if mo.err != nil {
				logger.Error("Kafka read error", mo.err)
				time.Sleep(1 * time.Second)
				continue
			}

			var ev analytics.Event
			if err := json.Unmarshal(mo.msg.Value, &ev); err != nil {
				logger.Error("Unmarshaling event failure", err)
				_ = reader.CommitMessages(ctx, mo.msg)
				continue
			}

			batch = append(batch, ev)
			messagesToCommit = append(messagesToCommit, mo.msg)

			if ev.EventName == "CONVERSION" {
				go triggerConversionWebhook(ctx, ev)
			}

			if len(batch) >= maxBatchSize {
				flush()
			}
		}
	}
}

func flushEvents(ctx context.Context, chConn driver.Conn, batch []analytics.Event) {
	if len(batch) == 0 {
		return
	}

	logger.Info(fmt.Sprintf("Flushing %d events to database...", len(batch)))

	if chConn == nil {
		// Log events output in degraded mode
		for _, ev := range batch {
			logger.Info("Degraded Event Log", "name", ev.EventName, "campaign", ev.CampaignID, "cost", ev.Cost)
		}
		return
	}

	// Prepare Batch Insert into ClickHouse
	clickHouseBatch, err := chConn.PrepareBatch(ctx, `
		INSERT INTO events (
			event_id, timestamp, event_name, tenant_id, advertiser_id, campaign_id, ad_group_id, creative_id, publisher_id, placement_id, cost, revenue, fraud_score, fraud_status, metadata
		)
	`)
	if err != nil {
		logger.Error("Failed to prepare ClickHouse batch", err)
		return
	}

	for _, ev := range batch {
		err = clickHouseBatch.Append(
			ev.EventID,
			ev.Timestamp,
			ev.EventName,
			ev.TenantID,
			ev.AdvertiserID,
			ev.CampaignID,
			ev.AdGroupID,
			ev.CreativeID,
			ev.PublisherID,
			ev.PlacementID,
			ev.Cost,
			ev.Revenue,
			ev.FraudScore,
			ev.FraudStatus,
			ev.Metadata,
		)
		if err != nil {
			logger.Error("Failed to append event to batch", err)
		}
	}

	if err := clickHouseBatch.Send(); err != nil {
		logger.Error("Failed to flush ClickHouse batch", err)
	}
}

func runBudgetReconciliation(ctx context.Context, rdb *redis.Client) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Scan budget reservations to clean expired ones and refund limits
			// In production, we iterate through active campaigns.
			logger.Info("Running budget reservation checks...")
			
			keys, err := rdb.Keys(ctx, "budget:res_set:*").Result()
			if err != nil {
				logger.Error("Failed to fetch reservation sets", err)
				continue
			}

			for _, k := range keys {
				// Key format: budget:res_set:{campaign_id}
				var campaignID string
				_, _ = fmt.Sscanf(k, "budget:res_set:%s", &campaignID)
				if campaignID != "" {
					_ = budget.ReconcileExpiredReservations(ctx, rdb, campaignID)
				}
			}
		}
	}
}

func triggerConversionWebhook(ctx context.Context, ev analytics.Event) {
	// Simple webhook sample trigger
	// Fetch target webhook URL configured for advertiser/tenant (mocked for simplicity)
	webhookURL := "http://localhost:8080/v1/mock-webhook-target"
	secret := "webhook-secret-key"

	payload, _ := json.Marshal(ev)

	// Calculate HMAC signature
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	signature := hex.EncodeToString(mac.Sum(nil))

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", signature)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("Failed to dispatch conversion webhook", err)
		return
	}
	_ = resp.Body.Close()
	logger.Info("Dispatched conversion webhook", "id", ev.EventID, "status", resp.StatusCode)
}
