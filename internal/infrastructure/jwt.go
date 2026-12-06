package infrastructure

import (
	"bookmark-management/internal/api"
	"bookmark-management/pkg/jwt"
)

// CreateJwtProvider creates the JWT util from the key paths in cfg.
func CreateJwtProvider(cfg *api.Config) (jwt.JwtUtil, error) {
	return jwt.NewJwtUtil(cfg.PrivatePath, cfg.PublicPath)
}
