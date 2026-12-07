package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// UpdateBookmark overwrites the url and description of the bookmark b.ID owned by b.UserID.
func (s *service) UpdateBookmark(ctx context.Context, b *domain.Bookmark) error {
	if err := s.repo.UpdateBookmark(ctx, b); err != nil {
		return fmt.Errorf("update bookmark: %w", err)
	}
	return nil
}
