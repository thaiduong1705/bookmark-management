package user

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Login checks the password of the named user and returns a signed access token.
func (s *service) Login(ctx context.Context, username, password string) (string, error) {
	user, err := s.userRepo.GetUserByUsername(ctx, username)
	if err != nil {
		return "", fmt.Errorf("failed to find user by username: %w", err)
	}
	if !s.passwordUtil.Verify(password, user.Password) {
		return "", domain.ErrWrongPassword
	}
	now := time.Now()
	token, err := s.jwtUtil.Generate(jwt.MapClaims{
		"sub": user.ID,
		"iat": now.Unix(),
		"exp": now.Add(domain.AccessTokenExpiration).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return token, nil
}
