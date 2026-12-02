package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	svc_mocks "bookmark-management/internal/service/mocks"
	utils_mocks "bookmark-management/pkg/utils/mocks"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandler_Login(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		body         string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.UserService
		expectedCode int
		expectedResp any
	}{
		{
			name: "success",
			body: `{"username":"username","password":"password"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("Login", ctx, "username", "password").Return("token", nil)
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: LoginResponse{
				Message: response.NewMessage("Logged in successfully!"),
				Data:    "token",
			},
		},
		{
			name: "malformed json",
			body: `{abc`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", ""),
		},
		{
			name: "missing username",
			body: `{"password":"password"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "Username is invalid (required)"),
		},
		{
			name: "missing password",
			body: `{"username":"username"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "Password is invalid (required)"),
		},
		{
			name: "empty body",
			body: `{}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request",
				"Username is invalid (required) Password is invalid (required)"),
		},
		{
			name: "user not found",
			body: `{"username":"username","password":"password"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				// service wraps the repo error, handler must still match it with errors.Is
				mockSvc.On("Login", ctx, "username", "password").
					Return("", fmt.Errorf("failed to find user by username: %w", domain.ErrNotFound))
				return mockSvc
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Invalid username or password", ""),
		},
		{
			name: "wrong password",
			body: `{"username":"username","password":"wrong"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("Login", ctx, "username", "wrong").Return("", domain.ErrWrongPassword)
				return mockSvc
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Invalid username or password", ""),
		},
		{
			name: "service error",
			body: `{"username":"username","password":"password"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("Login", ctx, "username", "password").Return("", serviceError)
				return mockSvc
			},
			expectedCode: http.StatusInternalServerError,
			expectedResp: response.InternalServerError,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = httptest.NewRequest(http.MethodPost, "/v1/users/login", bytes.NewBufferString(tc.body))
			ginCtx.Request.Header.Set("Content-Type", "application/json")

			mockSvc := tc.setupMockSvc(t, ginCtx)
			mockPass := utils_mocks.NewPasswordUtil(t)
			testHandler := NewHandler(mockSvc, mockPass)
			testHandler.Login(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
