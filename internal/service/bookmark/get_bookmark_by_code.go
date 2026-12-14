package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// GetBookmarkByCode returns the bookmark with the given short code, or domain.ErrNotFound if there is none.
func (s *service) GetBookmarkByCode(ctx context.Context, code string) (*domain.Bookmark, error) {
	b, err := s.repo.GetBookmarkByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get bookmark by code: %w", err)
	}
	return b, nil
}
