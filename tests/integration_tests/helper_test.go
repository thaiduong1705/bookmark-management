package integration_tests

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
	jwt_mocks "github.com/thaiduong1705/common_pkgs/jwt/mocks"
)

const (
	seededUserID = "8f14e45f-ceea-4e7a-9a3b-1c2d3e4f5a6b"
	accessToken  = "access-token"
)

// setupJwtValidToken returns a JWT mock that accepts accessToken as the seeded user.
func setupJwtValidToken(t *testing.T) *jwt_mocks.Validator {
	mockJwt := jwt_mocks.NewValidator(t)
	mockJwt.On("Validate", accessToken).Return(jwt.MapClaims{"sub": seededUserID}, nil)
	return mockJwt
}
