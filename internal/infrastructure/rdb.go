package infrastructure

import (
	rdb "github.com/thaiduong1705/common_pkgs/redis"

	"github.com/redis/go-redis/v9"
)

// CreateRedisProvider creates the Redis client.
func CreateRedisProvider() (*redis.Client, error) {
	return rdb.NewClient("")
}
