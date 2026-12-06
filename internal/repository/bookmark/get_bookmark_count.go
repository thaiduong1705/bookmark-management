package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"
)

func (r *repository) GetBookmarkCount(ctx context.Context, userID string, filter domain.BookmarkFilter) (int, error) {
	var length int64
	if err := r.gormDB.WithContext(ctx).Model(&domain.Bookmark{}).Where("user_id = ?", userID).Count(&length).Error; err != nil {
		return -1, dbutil.Translate(err, nil)
	}
	return int(length), nil
}
