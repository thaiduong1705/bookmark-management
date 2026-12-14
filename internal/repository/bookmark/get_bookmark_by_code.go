package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"
)

// GetBookmarkByCode returns the bookmark with the given short code, or domain.ErrNotFound if there is none.
func (r *repository) GetBookmarkByCode(ctx context.Context, code string) (*domain.Bookmark, error) {
	var b domain.Bookmark
	if err := r.gormDB.WithContext(ctx).Where("code = ?", code).Take(&b).Error; err != nil {
		return nil, dbutil.Translate(err, nil)
	}
	return &b, nil
}
