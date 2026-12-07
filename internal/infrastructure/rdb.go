package infrastructure

import (
	rdb "bookmark-management/pkg/redis"

	"github.com/redis/go-redis/v9"
)

// CreateRedisProvider creates the Redis client.
func CreateRedisProvider() (*redis.Client, error) {
	return rdb.NewClient("")
}
