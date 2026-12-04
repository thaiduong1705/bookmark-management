package user

import (
	"bookmark-management/internal/domain"
	userRepository "bookmark-management/internal/repository/user"
	"bookmark-management/pkg/jwt"
	"bookmark-management/pkg/utils"
	"context"
)

// Service contains the user business logic.
type Service interface {
	Register(ctx context.Context, user *domain.User) (*domain.User, error)
	Login(ctx context.Context, username, password string) (string, error)
	GetMyInfo(ctx context.Context, id string) (*domain.User, error)
	UpdateMyInfo(ctx context.Context, user *domain.User) error
}

type service struct {
	userRepo     userRepository.Repository
	passwordUtil utils.PasswordUtil
	jwtUtil      jwt.JwtUtil
}

// NewService creates a user Service.
func NewService(userRepo userRepository.Repository, passwordUtil utils.PasswordUtil, jwtUtil jwt.JwtUtil) Service {
	return &service{
		userRepo:     userRepo,
		passwordUtil: passwordUtil,
		jwtUtil:      jwtUtil,
	}
}
