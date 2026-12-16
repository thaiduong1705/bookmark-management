package ratelimit

import (
	"context"
	"time"
)

type Repository interface {
	Increase(ctx context.Context, key string, exp time.Duration) error
	Get(ctx context.Context, key string) (int, error)
}
