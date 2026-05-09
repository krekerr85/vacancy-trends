package redisx

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestTokenBucket_Allow(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	tb := NewTokenBucket(rdb)
	ctx := context.Background()
	key := "bucket:test"

	ok, err := tb.Allow(ctx, key, 10, 5, 1)
	require.NoError(t, err)
	require.True(t, ok)
	// exhaust burst quickly
	for i := 0; i < 20; i++ {
		_, _ = tb.Allow(ctx, key, 10, 5, 1)
	}
	// should eventually deny without refill in same instant
	ok, err = tb.Allow(ctx, key, 10, 5, 10)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestTokenBucket_Wait(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	tb := NewTokenBucket(rdb)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	err = tb.Wait(ctx, "wait:test", 50, 2, 1)
	require.NoError(t, err)
}
