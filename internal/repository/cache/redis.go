package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisCache struct {
	client *redis.Client
}

func NewRedisCache(c *redis.Client) Cache {
	return &redisCache{
		client: c,
	}
}

func (r *redisCache) SetCache(ctx context.Context, cacheGroupKey, cacheKey string, value []byte, expr time.Duration) error {
	_, err := r.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		if err := pipe.HSet(ctx, cacheGroupKey, cacheKey, value).Err(); err != nil {
			return err
		}

		if err := pipe.Expire(ctx, cacheGroupKey, expr).Err(); err != nil {
			return err
		}
		return nil
	})
	return err
}

func (r *redisCache) GetCache(ctx context.Context, cacheGroupKey, cacheKey string) ([]byte, error) {
	return r.client.HGet(ctx, cacheGroupKey, cacheKey).Bytes()
}

func (r *redisCache) DeleteCache(ctx context.Context, cacheGroupKey, cacheKey string) error {
	return r.client.Del(ctx, cacheGroupKey).Err()
}
