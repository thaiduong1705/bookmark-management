package user

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// Register hashes the password and stores the user.
func (s *service) Register(ctx context.Context, user *domain.User) (*domain.User, error) {
	// gen pass
	hashed, err := s.passwordUtil.Hash(user.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user.Password = hashed
	created, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}
