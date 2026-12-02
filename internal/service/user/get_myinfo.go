package user

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// GetMyInfo returns the user with the given ID.
func (s *service) GetMyInfo(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.userRepo.GetUserById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get my info: %w", err)
	}
	return user, nil
}
