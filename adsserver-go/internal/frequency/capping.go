package frequency

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type FrequencyCap struct {
	Limit         int    `json:"limit"`
	WindowSeconds int    `json:"window_seconds"`
	Scope         string `json:"scope"` // campaign, ad_group, creative, advertiser, placement
}

type FrequencyConfig struct {
	Caps []FrequencyCap `json:"caps"`
}

// IsCapped checks if the user has reached the frequency limit for a given entity.
func IsCapped(ctx context.Context, rdb *redis.Client, tenantID, userKey string, cap FrequencyCap, entityID string) (bool, error) {
	if rdb == nil || userKey == "" {
		return false, nil
	}

	key := fmt.Sprintf("freq:%s:%s:%s:%s:%d", tenantID, userKey, cap.Scope, entityID, cap.WindowSeconds)
	val, err := rdb.Get(ctx, key).Int()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}

	return val >= cap.Limit, nil
}

// IncrementCap increments the frequency cap counter in Redis.
func IncrementCap(ctx context.Context, rdb *redis.Client, tenantID, userKey string, cap FrequencyCap, entityID string) error {
	if rdb == nil || userKey == "" {
		return nil
	}

	key := fmt.Sprintf("freq:%s:%s:%s:%s:%d", tenantID, userKey, cap.Scope, entityID, cap.WindowSeconds)
	pipe := rdb.TxPipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, time.Duration(cap.WindowSeconds)*time.Second)

	_, err := pipe.Exec(ctx)
	return err
}

func ParseConfig(configJSON string) (*FrequencyConfig, error) {
	if configJSON == "" || configJSON == "{}" {
		return &FrequencyConfig{}, nil
	}
	var config FrequencyConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return nil, err
	}
	return &config, nil
}
