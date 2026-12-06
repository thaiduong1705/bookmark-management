package user

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// UpdateMyInfo updates the user identified by user.ID; email and display name are overwritten, including with empty values.
func (s *service) UpdateMyInfo(ctx context.Context, user *domain.User) error {
	if err := s.userRepo.UpdateUserById(ctx, user); err != nil {
		return fmt.Errorf("update my info: %w", err)
	}
	return nil
}
