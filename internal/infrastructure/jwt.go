package infrastructure

import (
	"bookmark-management/internal/api"

	"github.com/thaiduong1705/common_pkgs/jwt"
)

// CreateJwtValidator creates the token verifier from the public key path in cfg.
func CreateJwtValidator(cfg *api.Config) (jwt.Validator, error) {
	return jwt.NewValidator(cfg.PublicPath)
}
