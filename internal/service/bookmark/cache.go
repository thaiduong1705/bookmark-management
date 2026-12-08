package bookmark

import "bookmark-management/internal/repository/cache"

type bookmarkCache struct {
	svc service
	c   cache.Cache
}
