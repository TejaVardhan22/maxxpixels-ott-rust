package pacing

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type PacingMode string

const (
	PacingEven        PacingMode = "EVEN"
	PacingAccelerated PacingMode = "ACCELERATED"
	PacingASAP        PacingMode = "ASAP"
)

// ShouldThrottle determines if a request should be throttled/skipped for the given campaign based on pacing.
func ShouldThrottle(ctx context.Context, rdb *redis.Client, campaignID string, mode PacingMode, totalDailyBudgetMicro int64) (bool, error) {
	if rdb == nil || mode == PacingASAP || mode == PacingAccelerated || totalDailyBudgetMicro <= 0 {
		return false, nil
	}

	limitKey := fmt.Sprintf("budget:limit:campaign:%s", campaignID)
	val, err := rdb.Get(ctx, limitKey).Result()
	if err != nil {
		if err == redis.Nil {
			return false, nil // Limit key not cached yet, do not throttle
		}
		return false, err
	}

	remainingMicro, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return false, nil
	}

	if remainingMicro <= 0 {
		return true, nil // No budget remaining
	}

	if mode == PacingEven {
		now := time.Now()
		// Calculate time elapsed fraction of the day in local timezone
		secondsElapsed := float64(now.Hour()*3600 + now.Minute()*60 + now.Second())
		dayFraction := secondsElapsed / 86400.0

		// Calculate spend fraction
		spentMicro := totalDailyBudgetMicro - remainingMicro
		spendFraction := float64(spentMicro) / float64(totalDailyBudgetMicro)

		// If spend progress is ahead of time elapsed progress, calculate throttling probability
		if spendFraction > dayFraction {
			// Throttle probability is proportional to how far ahead the budget spend is
			throttleProbability := spendFraction - dayFraction
			if rand.Float64() < throttleProbability {
				return true, nil // Throttle request
			}
		}
	}

	return false, nil
}
