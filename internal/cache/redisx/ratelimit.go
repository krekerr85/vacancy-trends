package redisx

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const tokenBucketScript = `
local key = KEYS[1]
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local requested = tonumber(ARGV[4])

local data = redis.call("HMGET", key, "tokens", "ts")
local tokens = tonumber(data[1])
local ts = tonumber(data[2])

if tokens == nil then tokens = burst end
if ts == nil then ts = now end

local delta = math.max(0, now - ts)
tokens = math.min(burst, tokens + delta * rate)
local allowed = 0
if tokens >= requested then
  tokens = tokens - requested
  allowed = 1
end
redis.call("HSET", key, "tokens", tokens, "ts", now)
redis.call("PEXPIRE", key, math.ceil((burst / rate) * 2000))
return allowed
`

// TokenBucket implements a distributed rate limiter using Redis.
type TokenBucket struct {
	rdb    *redis.Client
	script *redis.Script
}

func NewTokenBucket(rdb *redis.Client) *TokenBucket {
	return &TokenBucket{
		rdb:    rdb,
		script: redis.NewScript(tokenBucketScript),
	}
}

// Allow returns true if n tokens can be consumed (atomic).
func (tb *TokenBucket) Allow(ctx context.Context, key string, ratePerSec float64, burst int, n int) (bool, error) {
	if ratePerSec <= 0 {
		ratePerSec = 1
	}
	if burst < 1 {
		burst = 1
	}
	now := float64(time.Now().UnixNano()) / 1e9
	res, err := tb.script.Run(ctx, tb.rdb, []string{key}, fmt.Sprintf("%f", ratePerSec), burst, now, n).Int()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

// Wait blocks until n tokens available or ctx cancelled.
func (tb *TokenBucket) Wait(ctx context.Context, key string, ratePerSec float64, burst int, n int) error {
	backoff := 50 * time.Millisecond
	for {
		ok, err := tb.Allow(ctx, key, ratePerSec, burst, n)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			if backoff < time.Second {
				backoff *= 2
			}
		}
	}
}
