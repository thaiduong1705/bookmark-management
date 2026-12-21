package bookmark

import (
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"context"
)

// CreateBookmark inserts the bookmark into the database, translating DB errors to domain errors.
func (r *repository) CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error) {
	if err := r.gormDB.WithContext(ctx).Create(b).Error; err != nil {
		return nil, dbutil.Translate(err, uniqueConstraints)
	}
	return b, nil
}
