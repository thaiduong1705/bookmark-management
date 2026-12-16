package ratelimit

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

type ratelimitRepository struct {
	rdb *redis.Client
}

func NewRatelimitRepository(r *redis.Client) Repository {
	return &ratelimitRepository{
		rdb: r,
	}
}

func (r *ratelimitRepository) Increase(ctx context.Context, key string, exp time.Duration) error {
	r.rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		err := pipe.Incr(ctx, key).Err()
		if err != nil {
			log.Error().Err(err).Str("key", key).Msg("failed to incr")
			return err
		}
		err = pipe.ExpireNX(ctx, key, exp).Err()
		if err != nil {
			log.Error().Err(err).Str("key", key).Msg("failed to expire")
			return err
		}
		return nil
	})
	return nil
}

func (r *ratelimitRepository) Get(ctx context.Context, key string) (int, error) {
	val, err := r.rdb.Get(ctx, key).Int()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return -1, err
	}
	return val, nil
}
