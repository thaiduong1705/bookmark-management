package middleware

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/response"
	repo_mocks "bookmark-management/internal/repository/mocks"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRateLimit_CheckRateLimit(t *testing.T) {
	t.Parallel()
	const userID = "user-id-1"
	const key = "rt_" + userID
	successResp := gin.H{"message": "ok"}
	tooManyResp := response.NewErrorResponse("Too many requests", "")

	setupCount := func(count int) func(t *testing.T) *repo_mocks.RateLimitRepository {
		return func(t *testing.T) *repo_mocks.RateLimitRepository {
			repo := repo_mocks.NewRateLimitRepository(t)
			repo.On("Get", mock.Anything, key).Return(count, nil).Once()
			return repo
		}
	}
	setupAllowed := func(count int, increaseErr error) func(t *testing.T) *repo_mocks.RateLimitRepository {
		return func(t *testing.T) *repo_mocks.RateLimitRepository {
			repo := setupCount(count)(t)
			repo.On("Increase", mock.Anything, key, rtInterval).Return(increaseErr).Once()
			return repo
		}
	}

	testcases := []struct {
		name         string
		userID       string
		setupRepo    func(t *testing.T) *repo_mocks.RateLimitRepository
		expectedCode int
		expectedResp any
	}{
		{
			name:   "missing user id",
			userID: "",
			setupRepo: func(t *testing.T) *repo_mocks.RateLimitRepository {
				return repo_mocks.NewRateLimitRepository(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "get count fails",
			userID: userID,
			setupRepo: func(t *testing.T) *repo_mocks.RateLimitRepository {
				repo := repo_mocks.NewRateLimitRepository(t)
				repo.On("Get", mock.Anything, key).Return(-1, errors.New("redis is down")).Once()
				return repo
			},
			expectedCode: http.StatusInternalServerError,
			expectedResp: response.NewErrorResponse("InternalServerError", ""),
		},
		{
			name:         "count reaches limit",
			userID:       userID,
			setupRepo:    setupCount(rtCount),
			expectedCode: http.StatusTooManyRequests,
			expectedResp: tooManyResp,
		},
		{
			name:         "count above limit",
			userID:       userID,
			setupRepo:    setupCount(rtCount + 1),
			expectedCode: http.StatusTooManyRequests,
			expectedResp: tooManyResp,
		},
		{
			name:         "success just below limit",
			userID:       userID,
			setupRepo:    setupAllowed(rtCount-1, nil),
			expectedCode: http.StatusOK,
			expectedResp: successResp,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := tc.setupRepo(t)

			// A real router proves that Abort stops the protected handler from running.
			router := gin.New()
			router.Use(func(c *gin.Context) {
				if tc.userID != "" {
					c.Set(jwt.UserIDKey, tc.userID)
				}
			})
			router.Use(NewRateLimit(repo).CheckRateLimit())
			router.GET("/protected", func(c *gin.Context) {
				c.JSON(http.StatusOK, successResp)
			})

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/protected", nil))

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
