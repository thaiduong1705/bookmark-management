package cache

import (
	"context"
	"time"
)

type Cache interface {
	SetCache(ctx context.Context, cacheGroupKey, cacheKey string, value []byte, exp time.Duration) error
	GetCache(ctx context.Context, cacheGroupKey, cacheKey string) ([]byte, error)
	DeleteCache(ctx context.Context, cacheGroupKey, cacheKey string) error
}
