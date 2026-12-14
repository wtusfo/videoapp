package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var luaScript = redis.NewScript(`
	local key = KEYS[1]
	local capacity = tonumber(ARGV[1])
	local refill_rate = tonumber(ARGV[2])
	local refill_interval = tonumber(ARGV[3])
	local now = tonumber(ARGV[4])

	-- Get current state or initialize
	local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
	local tokens = tonumber(bucket[1])
	local last_refill = tonumber(bucket[2])

	-- Initialize if this is the first request
	if tokens == nil then
		tokens = capacity
		last_refill = now
	end

	-- Calculate token refill
	local time_passed = now - last_refill
	local refills = math.floor(time_passed / refill_interval)

	if refills > 0 then
		tokens = math.min(capacity, tokens + (refills * refill_rate))
		last_refill = last_refill + (refills * refill_interval)
	end

	-- Try to consume a token
	local allowed = 0
	if tokens >= 1 then
		tokens = tokens - 1
		allowed = 1
	end

	-- Update state
	redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)

	local ttl = math.ceil(capacity / refill_rate) * refill_interval
	redis.call('PEXPIRE', key, ttl)

	-- Return result: allowed (1 or 0) and remaining tokens
	return allowed
`)

type RateLimiter struct {
	Client         *redis.Client
	Capacity       int
	RefillRate     int
	RefillInterval time.Duration
}

func NewRateLimiter(client *redis.Client, capacity int, refillRate int, refillInterval time.Duration) *RateLimiter {
	return &RateLimiter{
		Client:         client,
		Capacity:       capacity,
		RefillRate:     refillRate,
		RefillInterval: refillInterval,
	}
}

func (rl *RateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	identifier := "rate-limit:" + key
	allowed, err := luaScript.Run(
		ctx,
		rl.Client,
		[]string{identifier},
		rl.Capacity,
		rl.RefillRate,
		rl.RefillInterval.Milliseconds(),
		time.Now().UnixMilli(),
	).Bool()

	if err != nil {
		return false, err
	}

	return allowed, nil
}
