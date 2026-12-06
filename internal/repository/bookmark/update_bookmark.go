package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"

	"gorm.io/gorm"
)

// UpdateBookmark overwrites the url and description of the bookmark identified by b.ID and owned by b.UserID,
// including with empty values.
func (r *repository) UpdateBookmark(ctx context.Context, b *domain.Bookmark) error {
	res := r.gormDB.WithContext(ctx).
		Where("id = ? AND user_id = ?", b.ID, b.UserID).
		Select("url", "description").
		Updates(b)
	if res.Error != nil {
		return dbutil.Translate(res.Error, uniqueConstraints)
	}
	if res.RowsAffected == 0 {
		return dbutil.Translate(gorm.ErrRecordNotFound, nil)
	}
	return nil
}
