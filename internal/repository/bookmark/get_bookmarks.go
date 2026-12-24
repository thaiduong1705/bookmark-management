package bookmark

import (
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"context"
)

// sortColumns is the whitelist of columns a bookmark list can be sorted by.
var sortColumns = map[string]bool{
	domain.BookmarkSortCreatedAt: true,
	domain.BookmarkSortUpdatedAt: true,
	domain.BookmarkSortCode:      true,
	domain.BookmarkSortURL:       true,
}

// GetBookmarks returns a page of the bookmarks owned by the given user, ordered by the filter.
func (r *repository) GetBookmarks(ctx context.Context, userID string, f domain.BookmarkFilter) ([]*domain.Bookmark, error) {
	query := dbutil.ApplyFilter(
		r.gormDB.WithContext(ctx).Where("user_id = ?", userID),
		f.BaseFilter, sortColumns, domain.BookmarkSortCreatedAt,
	)

	var bookmarks []*domain.Bookmark
	if err := query.Find(&bookmarks).Error; err != nil {
		return nil, dbutil.Translate(err, nil)
	}
	return bookmarks, nil
}
