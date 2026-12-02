package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// Store wraps go-redis with singleflight stampede protection and sliding-window rate limiting.
type Store struct {
	client *redis.Client
	sf     singleflight.Group
}

func New(redisURL string) *Store {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		slog.Warn("invalid REDIS_URL, using default localhost:6379", "err", err)
		opts = &redis.Options{Addr: "localhost:6379"}
	}
	opts.PoolSize = 64
	opts.MinIdleConns = 8
	opts.DialTimeout = 3 * time.Second
	opts.ReadTimeout = 2 * time.Second
	opts.WriteTimeout = 2 * time.Second

	return &Store{
		client: redis.NewClient(opts),
	}
}

func (s *Store) Client() *redis.Client { return s.client }

func (s *Store) Ping(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("redis unavailable")
	}
	return s.client.Ping(ctx).Err()
}

func (s *Store) Get(ctx context.Context, key string) (string, bool) {
	if s == nil || s.client == nil {
		return "", false
	}
	v, err := s.client.Get(ctx, key).Result()
	if err != nil {
		return "", false
	}
	return v, true
}

func (s *Store) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if s == nil || s.client == nil {
		return nil
	}
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s *Store) Del(ctx context.Context, keys ...string) error {
	if s == nil || s.client == nil || len(keys) == 0 {
		return nil
	}
	return s.client.Del(ctx, keys...).Err()
}

// SetNX atomically sets key with TTL only if it does not already exist.
func (s *Store) SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	if s == nil || s.client == nil {
		return false, errors.New("redis unavailable")
	}
	return s.client.SetNX(ctx, key, value, ttl).Result()
}

// HIncrBy atomically increments a hash field by incr.
func (s *Store) HIncrBy(ctx context.Context, key, field string, incr int64) (int64, error) {
	if s == nil || s.client == nil {
		return 0, errors.New("redis unavailable")
	}
	return s.client.HIncrBy(ctx, key, field, incr).Result()
}

var hgetAllAndDelScript = redis.NewScript(`
local vals = redis.call('HGETALL', KEYS[1])
if #vals > 0 then
  redis.call('DEL', KEYS[1])
end
return vals
`)

// HGetAllAndDel atomically reads all fields of a hash and deletes the key in a single Lua script.
func (s *Store) HGetAllAndDel(ctx context.Context, key string) (map[string]string, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("redis unavailable")
	}
	raw, err := hgetAllAndDelScript.Run(ctx, s.client, []string{key}).Slice()
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(raw)/2)
	for i := 0; i+1 < len(raw); i += 2 {
		k := fmt.Sprintf("%v", raw[i])
		v := fmt.Sprintf("%v", raw[i+1])
		out[k] = v
	}
	return out, nil
}

// GetOrLoadJSON prevents cache stampedes under high concurrency using singleflight.
func GetOrLoadJSON[T any](ctx context.Context, s *Store, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error) {
	var zero T
	if raw, ok := s.Get(ctx, key); ok {
		var cached T
		if err := json.Unmarshal([]byte(raw), &cached); err == nil {
			return cached, nil
		}
	}

	val, err, _ := s.sf.Do(key, func() (any, error) {
		if raw, ok := s.Get(ctx, key); ok {
			var cached T
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return cached, nil
			}
		}
		fresh, err := loader(ctx)
		if err != nil {
			return zero, err
		}
		if b, mErr := json.Marshal(fresh); mErr == nil {
			_ = s.Set(ctx, key, string(b), ttl)
		}
		return fresh, nil
	})
	if err != nil {
		return zero, err
	}
	return val.(T), nil
}

// AllowRate enforces a fixed-window Redis rate limit per key.
func (s *Store) AllowRate(ctx context.Context, key string, limit int64, window time.Duration) (bool, int64) {
	if s == nil || s.client == nil {
		return true, limit
	}
	rKey := fmt.Sprintf("rl:%s", key)
	pipe := s.client.TxPipeline()
	incr := pipe.Incr(ctx, rKey)
	pipe.ExpireNX(ctx, rKey, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return true, limit // fail-open if Redis is temporarily unreachable
	}
	count := incr.Val()
	if limit-count < 0 {
		return count <= limit, 0
	}
	return count <= limit, limit - count
}
