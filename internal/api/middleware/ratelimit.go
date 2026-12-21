package middleware

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/response"
	"bookmark-management/internal/repository/ratelimit"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	rtKey      = "rt_%s"
	rtInterval = 1 * time.Minute
	rtCount    = 10
)

type RateLimitInterface interface {
	CheckRateLimit() gin.HandlerFunc
}

type rt struct {
	rateLimitRepo ratelimit.Repository
}

func NewRateLimit(rateLimitRepo ratelimit.Repository) RateLimitInterface {
	return &rt{
		rateLimitRepo: rateLimitRepo,
	}
}

func (r *rt) CheckRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.GetString(jwt.UserIDKey)
		if userId == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
			return
		}

		key := fmt.Sprintf(rtKey, userId)

		count, err := r.rateLimitRepo.Get(c.Request.Context(), key)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, response.NewErrorResponse("InternalServerError", ""))
			return
		}

		if count >= rtCount {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, response.NewErrorResponse("Too many requests", ""))
			return
		}

		r.rateLimitRepo.Increase(c.Request.Context(), key, rtInterval)

		c.Next()
	}
}
