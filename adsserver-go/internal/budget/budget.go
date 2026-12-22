package budget

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// We represent currency in micro-units: 1 unit = 10,000 micro-units (4 decimal places).
const MicroUnitFactor = 10000

func ToMicroUnits(val float64) int64 {
	return int64(val * MicroUnitFactor)
}

func FromMicroUnits(micro int64) float64 {
	return float64(micro) / MicroUnitFactor
}

// ReserveBudget attempts to decrement the campaign's remaining budget in Redis and registers a reservation.
func ReserveBudget(ctx context.Context, rdb *redis.Client, tenantID, campaignID, reservationID string, amountMicro int64, expiry time.Duration) (bool, error) {
	if rdb == nil {
		return true, nil
	}

	limitKey := fmt.Sprintf("budget:limit:campaign:%s", campaignID)
	resSetKey := fmt.Sprintf("budget:res_set:%s", campaignID)
	resValMapKey := fmt.Sprintf("budget:res_val:%s", campaignID)

	// Lua script to check budget and reserve atomically
	// KEYS[1] = limitKey, KEYS[2] = resSetKey, KEYS[3] = resValMapKey
	// ARGV[1] = reservationID, ARGV[2] = amountMicro, ARGV[3] = expiryTimestamp
	luaScript := `
		local limit = tonumber(redis.call('get', KEYS[1]))
		if not limit then
			-- If limit not in cache, we assume budget is available (or let Postgres handle it)
			return 1
		end
		local amount = tonumber(ARGV[2])
		if limit < amount then
			return 0
		end
		redis.call('decrby', KEYS[1], amount)
		redis.call('zadd', KEYS[2], ARGV[3], ARGV[1])
		redis.call('hset', KEYS[3], ARGV[1], amount)
		return 1
	`

	expiryTime := time.Now().Add(expiry).Unix()
	res, err := rdb.Eval(ctx, luaScript, []string{limitKey, resSetKey, resValMapKey}, reservationID, amountMicro, expiryTime).Result()
	if err != nil {
		return false, err
	}

	return res.(int64) == 1, nil
}

// FinalizeBudget commits the spend by removing the reservation (budget was already decremented during reservation).
func FinalizeBudget(ctx context.Context, rdb *redis.Client, campaignID, reservationID string) error {
	if rdb == nil {
		return nil
	}

	resSetKey := fmt.Sprintf("budget:res_set:%s", campaignID)
	resValMapKey := fmt.Sprintf("budget:res_val:%s", campaignID)

	pipe := rdb.TxPipeline()
	pipe.ZRem(ctx, resSetKey, reservationID)
	pipe.HDel(ctx, resValMapKey, reservationID)

	_, err := pipe.Exec(ctx)
	return err
}

// RefundReservation cancels a reservation and increments the budget back by the reserved amount.
func RefundReservation(ctx context.Context, rdb *redis.Client, campaignID, reservationID string) error {
	if rdb == nil {
		return nil
	}

	limitKey := fmt.Sprintf("budget:limit:campaign:%s", campaignID)
	resSetKey := fmt.Sprintf("budget:res_set:%s", campaignID)
	resValMapKey := fmt.Sprintf("budget:res_val:%s", campaignID)

	// Lua script to refund atomically
	luaScript := `
		local amount = tonumber(redis.call('hget', KEYS[3], ARGV[1]))
		if amount then
			redis.call('incrby', KEYS[1], amount)
			redis.call('zrem', KEYS[2], ARGV[1])
			redis.call('hdel', KEYS[3], ARGV[1])
			return 1
		end
		return 0
	`

	_, err := rdb.Eval(ctx, luaScript, []string{limitKey, resSetKey, resValMapKey}, reservationID).Result()
	return err
}

// ReconcileExpiredReservations checks for expired reservations and refunds them back to the active budget.
func ReconcileExpiredReservations(ctx context.Context, rdb *redis.Client, campaignID string) error {
	if rdb == nil {
		return nil
	}

	limitKey := fmt.Sprintf("budget:limit:campaign:%s", campaignID)
	resSetKey := fmt.Sprintf("budget:res_set:%s", campaignID)
	resValMapKey := fmt.Sprintf("budget:res_val:%s", campaignID)

	now := time.Now().Unix()

	// Get reservations that expired before 'now'
	expiredIDs, err := rdb.ZRangeByScore(ctx, resSetKey, &redis.ZRangeBy{
		Min: "-inf",
		Max: strconv.FormatInt(now, 10),
	}).Result()

	if err != nil || len(expiredIDs) == 0 {
		return err
	}

	for _, id := range expiredIDs {
		// Refund each expired reservation
		luaScript := `
			local amount = tonumber(redis.call('hget', KEYS[3], ARGV[1]))
			if amount then
				redis.call('incrby', KEYS[1], amount)
				redis.call('zrem', KEYS[2], ARGV[1])
				redis.call('hdel', KEYS[3], ARGV[1])
				return 1
			end
			return 0
		`
		_, _ = rdb.Eval(ctx, luaScript, []string{limitKey, resSetKey, resValMapKey}, id).Result()
	}

	return nil
}
