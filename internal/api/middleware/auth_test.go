package middleware

import (
	commonjwt "github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/response"
	jwt_mocks "github.com/thaiduong1705/common_pkgs/jwt/mocks"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware_Auth(t *testing.T) {
	t.Parallel()
	invalidHeaderResp := response.NewErrorResponse("Unauthorized", "Authorization header is invalid")

	testcases := []struct {
		name         string
		authHeader   string
		setupMockJwt func(t *testing.T) *jwt_mocks.Validator
		expectedCode int
		expectedResp any
	}{
		{
			name:       "success",
			authHeader: "Bearer valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				mockJwt := jwt_mocks.NewValidator(t)
				mockJwt.On("Validate", "valid-token").Return(jwt.MapClaims{"sub": "user-id-1"}, nil)
				return mockJwt
			},
			expectedCode: http.StatusOK,
			expectedResp: gin.H{"userId": "user-id-1"},
		},
		{
			name:       "success with lowercase scheme",
			authHeader: "bearer valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				mockJwt := jwt_mocks.NewValidator(t)
				mockJwt.On("Validate", "valid-token").Return(jwt.MapClaims{"sub": "user-id-1"}, nil)
				return mockJwt
			},
			expectedCode: http.StatusOK,
			expectedResp: gin.H{"userId": "user-id-1"},
		},
		{
			name:       "missing header",
			authHeader: "",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				return jwt_mocks.NewValidator(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", "Authorization header is empty"),
		},
		{
			name:       "header without scheme",
			authHeader: "valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				return jwt_mocks.NewValidator(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
		{
			name:       "header with too many parts",
			authHeader: "Bearer valid-token extra",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				return jwt_mocks.NewValidator(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
		{
			name:       "wrong scheme",
			authHeader: "Basic valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				return jwt_mocks.NewValidator(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
		{
			name:       "invalid or expired token",
			authHeader: "Bearer bad-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				mockJwt := jwt_mocks.NewValidator(t)
				mockJwt.On("Validate", "bad-token").Return(nil, errors.New("token is expired"))
				return mockJwt
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
		{
			name:       "subject has wrong type",
			authHeader: "Bearer valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				mockJwt := jwt_mocks.NewValidator(t)
				mockJwt.On("Validate", "valid-token").Return(jwt.MapClaims{"sub": 123}, nil)
				return mockJwt
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
		{
			name:       "missing subject",
			authHeader: "Bearer valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				mockJwt := jwt_mocks.NewValidator(t)
				mockJwt.On("Validate", "valid-token").Return(jwt.MapClaims{"exp": 9999999999}, nil)
				return mockJwt
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
		{
			name:       "empty subject",
			authHeader: "Bearer valid-token",
			setupMockJwt: func(t *testing.T) *jwt_mocks.Validator {
				mockJwt := jwt_mocks.NewValidator(t)
				mockJwt.On("Validate", "valid-token").Return(jwt.MapClaims{"sub": ""}, nil)
				return mockJwt
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: invalidHeaderResp,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockJwt := tc.setupMockJwt(t)

			// A real router proves that Abort stops the protected handler from running.
			router := gin.New()
			router.Use(NewAuthMiddleware(mockJwt).Auth())
			router.GET("/protected", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"userId": c.GetString(commonjwt.UserIDKey)})
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
