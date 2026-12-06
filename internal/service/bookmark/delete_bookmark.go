package bookmark

import (
	"context"
	"fmt"
)

// DeleteBookmark deletes the bookmark with the given ID owned by the given user.
func (s *service) DeleteBookmark(ctx context.Context, id, userID string) error {
	if err := s.repo.DeleteBookmark(ctx, id, userID); err != nil {
		return fmt.Errorf("delete bookmark: %w", err)
	}
	return nil
}
