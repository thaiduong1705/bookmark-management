package user

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// UpdateMyInfo updates the user identified by user.ID; zero-value fields are left unchanged.
func (s *service) UpdateMyInfo(ctx context.Context, user *domain.User) error {
	if err := s.userRepo.UpdateUserById(ctx, user); err != nil {
		return fmt.Errorf("update my info: %w", err)
	}
	return nil
}
