package middleware

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	"github.com/thaiduong1705/common_pkgs/jwt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware protects routes that require a logged-in user.
type AuthMiddleware interface {
	Auth() gin.HandlerFunc
}

type authMiddleware struct {
	jwtV jwt.Validator
}

// NewAuthMiddleware creates an AuthMiddleware that verifies tokens with jwtV.
func NewAuthMiddleware(jwtV jwt.Validator) AuthMiddleware {
	return &authMiddleware{jwtV: jwtV}
}

// Auth validates the Bearer token in the Authorization header and stores its subject in the context under domain.UserIDKey
func (m *authMiddleware) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", "Authorization header is empty"))
			return
		}
		parts := strings.Split(tokenString, " ")
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", "Authorization header is invalid"))
			return
		}

		claims, err := m.jwtV.Validate(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", "Authorization header is invalid"))
			return
		}
		var userId string
		if userId, err = claims.GetSubject(); err != nil || userId == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", "Authorization header is invalid"))
			return
		}
		c.Set(domain.UserIDKey, userId)
		c.Next()
	}
}
