package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// GetBookmarks returns a page of the user's bookmarks.
func (s *service) GetBookmarks(ctx context.Context, userID string, filter domain.BookmarkFilter) ([]*domain.Bookmark, int, error) {
	bookmarks, err := s.repo.GetBookmarks(ctx, userID, filter)
	if err != nil {
		return nil, -1, fmt.Errorf("get bookmarks: %w", err)
	}
	count, err := s.repo.GetBookmarkCount(ctx, userID, filter)
	if err != nil {
		return nil, -1, fmt.Errorf("get bookmark count: %w", err)
	}
	return bookmarks, count, nil
}
