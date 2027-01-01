package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type AnalyticsCache interface {
	Get(ctx context.Context, userID int64, from, to string) ([]byte, bool, error)
	Set(ctx context.Context, userID int64, from, to string, payload []byte, ttl time.Duration) error
	InvalidateUser(ctx context.Context, userID int64) error
}

type RedisAnalyticsCache struct {
	client *redis.Client
}

func NewRedisAnalyticsCache(ctx context.Context, addr string) (*RedisAnalyticsCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis at %s: %w", addr, err)
	}

	return &RedisAnalyticsCache{client: client}, nil
}

func (c *RedisAnalyticsCache) Close() error {
	return c.client.Close()
}

func (c *RedisAnalyticsCache) Get(ctx context.Context, userID int64, from, to string) ([]byte, bool, error) {
	val, err := c.client.HGet(ctx, analyticsUserKey(userID), analyticsRangeField(from, to)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("redis hget analytics: %w", err)
	}
	return val, true, nil
}

func (c *RedisAnalyticsCache) Set(
	ctx context.Context,
	userID int64,
	from, to string,
	payload []byte,
	ttl time.Duration,
) error {
	key := analyticsUserKey(userID)
	pipe := c.client.TxPipeline()
	pipe.HSet(ctx, key, analyticsRangeField(from, to), payload)
	if ttl > 0 {
		pipe.Expire(ctx, key, ttl)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("redis set analytics: %w", err)
	}
	return nil
}

func (c *RedisAnalyticsCache) InvalidateUser(ctx context.Context, userID int64) error {
	if err := c.client.Del(ctx, analyticsUserKey(userID)).Err(); err != nil {
		return fmt.Errorf("redis invalidate analytics: %w", err)
	}
	return nil
}

func analyticsUserKey(userID int64) string {
	return fmt.Sprintf("analytics:summary:user:%d", userID)
}

func analyticsRangeField(from, to string) string {
	return from + "|" + to
}
