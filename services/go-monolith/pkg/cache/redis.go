package cache

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
	client    *redis.Client
	sf        singleflight.Group
	otpPepper []byte
}

func New(redisURL, otpPepper string) *Store {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		slog.Warn("invalid REDIS_URL, using default localhost:6379")
		opts = &redis.Options{Addr: "localhost:6379"}
	}
	opts.PoolSize = 64
	opts.MinIdleConns = 8
	opts.MaxActiveConns = 100
	opts.ConnMaxIdleTime = 5 * time.Minute
	opts.ConnMaxLifetime = 30 * time.Minute
	opts.PoolTimeout = 5 * time.Second
	opts.DialTimeout = 3 * time.Second
	opts.ReadTimeout = 2 * time.Second
	opts.WriteTimeout = 2 * time.Second
	opts.ContextTimeoutEnabled = true

	return &Store{
		client: redis.NewClient(opts), otpPepper: []byte(otpPepper),
	}
}

func (s *Store) Client() *redis.Client { return s.client }

func (s *Store) RevokeAccessCredential(ctx context.Context, id string, ttl time.Duration) error {
	if s == nil || s.client == nil {
		return errors.New("redis unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	return s.Set(ctx, "revoked-access:"+id, "1", ttl)
}

func (s *Store) AccessCredentialRevoked(ctx context.Context, id string) (bool, error) {
	if s == nil || s.client == nil {
		return false, errors.New("redis unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	count, err := s.client.Exists(ctx, "revoked-access:"+id).Result()
	return count > 0, err
}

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

// GetDel retrieves and consumes an expiring value in one operation.
func (s *Store) GetDel(ctx context.Context, key string) (string, error) {
	if s == nil || s.client == nil {
		return "", errors.New("redis unavailable")
	}
	value, err := s.client.GetDel(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return value, err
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
func (s *Store) AllowRate(ctx context.Context, key string, limit int64, window time.Duration) (bool, int64, error) {
	if s == nil || s.client == nil {
		return false, 0, errors.New("redis unavailable")
	}
	rKey := fmt.Sprintf("rl:%s", key)
	pipe := s.client.TxPipeline()
	incr := pipe.Incr(ctx, rKey)
	pipe.ExpireNX(ctx, rKey, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, 0, err
	}
	count := incr.Val()
	if limit-count < 0 {
		return count <= limit, 0, nil
	}
	return count <= limit, limit - count, nil
}

// StoreLoginOTP records a short-lived login challenge.
func (s *Store) StoreLoginOTP(ctx context.Context, key, code string, ttl time.Duration) error {
	if s == nil || s.client == nil || len(s.otpPepper) == 0 {
		return errors.New("redis unavailable")
	}
	payload, err := json.Marshal(map[string]interface{}{"digest": s.loginOTPDigest(key, code), "attempts": 0})
	if err != nil {
		return err
	}
	return s.client.Set(ctx, key, payload, ttl).Err()
}

var consumeLoginOTPScript = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if not value then return 'expired' end
local challenge = cjson.decode(value)
if challenge.attempts >= 5 then return 'locked' end
if challenge.digest == ARGV[1] then
  redis.call('DEL', KEYS[1])
  return 'verified'
end
challenge.attempts = challenge.attempts + 1
redis.call('SET', KEYS[1], cjson.encode(challenge), 'KEEPTTL')
if challenge.attempts >= 5 then return 'locked' end
return 'invalid'
`)

// ConsumeLoginOTP checks the attempt limit and consumes a verified code atomically.
func (s *Store) ConsumeLoginOTP(ctx context.Context, key, code string) (string, error) {
	if s == nil || s.client == nil || len(s.otpPepper) == 0 {
		return "", errors.New("redis unavailable")
	}
	return consumeLoginOTPScript.Run(ctx, s.client, []string{key}, s.loginOTPDigest(key, code)).Text()
}

func (s *Store) loginOTPDigest(key, code string) string {
	mac := hmac.New(sha256.New, s.otpPepper)
	_, _ = fmt.Fprintf(mac, "maxxpixels:login-otp:%q:%q", key, code)
	return hex.EncodeToString(mac.Sum(nil))
}

var activateTVPairScript = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if not value or cjson.decode(value).status ~= 'PENDING' then return 0 end
redis.call('SET', KEYS[1], ARGV[1], 'KEEPTTL')
return 1
`)

func (s *Store) ActivateTVPair(ctx context.Context, key, payload string) (bool, error) {
	updated, err := activateTVPairScript.Run(ctx, s.client, []string{key}, payload).Int()
	return updated == 1, err
}

var readTVPairOnceScript = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if not value then return '' end
local session = cjson.decode(value)
if session.pollDigest and session.pollDigest ~= '' and session.pollDigest ~= ARGV[1] then return '' end
if session.status == 'ACTIVATED' then
  redis.call('DEL', KEYS[1])
end
return value
`)

func (s *Store) ReadTVPairOnce(ctx context.Context, key, pollDigest string) (string, error) {
	return readTVPairOnceScript.Run(ctx, s.client, []string{key}, pollDigest).Text()
}
