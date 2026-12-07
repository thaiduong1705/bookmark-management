package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"

	"gorm.io/gorm"
)

// DeleteBookmark deletes the bookmark with the given ID owned by the given user.
func (r *repository) DeleteBookmark(ctx context.Context, id, userID string) error {
	res := r.gormDB.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&domain.Bookmark{})
	if res.Error != nil {
		return dbutil.Translate(res.Error, nil)
	}
	if res.RowsAffected == 0 {
		return dbutil.Translate(gorm.ErrRecordNotFound, nil)
	}
	return nil
}
