package fraud

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type Status string

const (
	StatusValid      Status = "VALID"
	StatusSuspicious Status = "SUSPICIOUS"
	StatusRejected   Status = "REJECTED"
)

type FraudResult struct {
	Score  float32
	Status Status
	Reason string
}

var BotKeywords = []string{
	"bot", "crawler", "spider", "headless", "selenium", "puppeteer", "scrape",
	"python-requests", "curl", "wget", "postman", "phantomjs", "httpclient",
}

// Detect evaluates the request context to catch fraudulent clicks/impressions.
func Detect(ctx context.Context, rdb *redis.Client, userAgent, ip, tokenStr, eventType string) FraudResult {
	// 1. Bot check via User Agent
	uaLower := strings.ToLower(userAgent)
	for _, kw := range BotKeywords {
		if strings.Contains(uaLower, kw) {
			return FraudResult{
				Score:  1.0,
				Status: StatusRejected,
				Reason: "BOT_USER_AGENT",
			}
		}
	}

	// 2. Replay check (Nonce-based validation via Redis)
	if rdb != nil && tokenStr != "" {
		nonceKey := fmt.Sprintf("nonce:%s:%s", tokenStr, eventType)
		// SetNX returns true if the key did not exist previously
		ok, err := rdb.SetNX(ctx, nonceKey, "1", 24*time.Hour).Result()
		if err != nil {
			return FraudResult{
				Score:  0.2,
				Status: StatusSuspicious,
				Reason: "REDIS_ERR",
			}
		}
		if !ok {
			return FraudResult{
				Score:  0.9,
				Status: StatusRejected,
				Reason: "REPLAYED_EVENT",
			}
		}
	}

	// 3. Data Center IP verification placeholder (in prod, matches against geo-IP databases like MaxMind or IP2Location)
	if ip == "127.0.0.1" || ip == "::1" || ip == "" {
		// Local testing is fine
		return FraudResult{
			Score:  0.0,
			Status: StatusValid,
			Reason: "",
		}
	}

	return FraudResult{
		Score:  0.0,
		Status: StatusValid,
		Reason: "",
	}
}
