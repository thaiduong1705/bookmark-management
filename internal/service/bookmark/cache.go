package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/cache"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
)

type bookmarkCache struct {
	svc Service
	c   cache.Cache
}

const (
	bookmarksCacheGroupFormat = "bookmarks:userID=%s"                   // bookmark:userID=<user_id>
	bookmarksCacheKeyFormat   = "page=%d:limit=%d:sort=%s:sortOrder=%s" // page=<page>:limit=<limit>:sort=<sort>:sortOrder=<sort_order>
	expTime                   = 1 * time.Hour
)

// cachedBookmarks is what gets stored for one page.
type cachedBookmarks struct {
	Bookmarks []*domain.Bookmark `json:"bookmarks"`
	Count     int                `json:"count"`
}

func NewBookmarkCache(svc Service, c cache.Cache) Service {
	return &bookmarkCache{
		svc: svc,
		c:   c,
	}
}

func (bc *bookmarkCache) GetBookmarks(ctx context.Context, userID string, filter domain.BookmarkFilter) ([]*domain.Bookmark, int, error) {
	groupName := fmt.Sprintf(bookmarksCacheGroupFormat, userID)
	keyName := fmt.Sprintf(bookmarksCacheKeyFormat, filter.Page, filter.EffectiveLimit(), filter.SortBy, filter.SortOrder)

	// cache hit
	cacheData, err := bc.c.GetCache(ctx, groupName, keyName)
	if err == nil && len(cacheData) > 0 {
		var cached cachedBookmarks
		if err = json.Unmarshal(cacheData, &cached); err == nil {
			return cached.Bookmarks, cached.Count, nil
		}
		log.Error().Err(err).Msg("Failed to unmarshaling bookmarks from cache")
		bc.c.DeleteCache(ctx, groupName, keyName)
	}

	// cache miss
	bookmarks, count, err := bc.svc.GetBookmarks(ctx, userID, filter)
	if err != nil {
		return nil, -1, err
	}

	if data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count}); err == nil {
		if err = bc.c.SetCache(ctx, groupName, keyName, data, expTime); err != nil {
			log.Error().Err(err).Msg("Failed to set cache")
		}
	}

	return bookmarks, count, nil
}

// GetBookmarkByCode is not cached yet, it goes straight to the wrapped service.
func (bc *bookmarkCache) GetBookmarkByCode(ctx context.Context, code string) (*domain.Bookmark, error) {
	return bc.svc.GetBookmarkByCode(ctx, code)
}

func (bc *bookmarkCache) CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error) {
	created, err := bc.svc.CreateBookmark(ctx, b)
	if err != nil {
		return nil, err
	}
	bc.invalidate(ctx, b.UserID)
	return created, nil
}

func (bc *bookmarkCache) UpdateBookmark(ctx context.Context, b *domain.Bookmark) error {
	if err := bc.svc.UpdateBookmark(ctx, b); err != nil {
		return err
	}
	bc.invalidate(ctx, b.UserID)
	return nil
}

func (bc *bookmarkCache) DeleteBookmark(ctx context.Context, id, userID string) error {
	if err := bc.svc.DeleteBookmark(ctx, id, userID); err != nil {
		return err
	}
	bc.invalidate(ctx, userID)
	return nil
}

func (bc *bookmarkCache) invalidate(ctx context.Context, userID string) {
	if err := bc.c.DeleteCache(ctx, fmt.Sprintf(bookmarksCacheGroupFormat, userID), ""); err != nil {
		log.Error().Err(err).Msg("Failed to delete cache")
	}
}
