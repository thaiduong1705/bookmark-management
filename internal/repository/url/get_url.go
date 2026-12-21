package url

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

// GetUrl returns the URL for code, or dbutil.ErrNotFound if missing.
func (repo *repository) GetUrl(ctx context.Context, code string) (string, error) {
	url, err := repo.rdb.Get(ctx, code).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", dbutil.ErrNotFound
		}
		return "", err
	}
	return url, nil
}
