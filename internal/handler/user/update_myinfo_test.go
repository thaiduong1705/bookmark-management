package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	svc_mocks "bookmark-management/internal/service/mocks"
	utils_mocks "bookmark-management/pkg/utils/mocks"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandler_UpdateMyInfo(t *testing.T) {
	t.Parallel()
	const userID = "user-id-1"

	testcases := []struct {
		name         string
		userID       string
		body         string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.UserService
		expectedCode int
		expectedResp any
	}{
		{
			name:   "success",
			userID: userID,
			body:   `{"email":"new@gmail.com","display_name":"new name"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("UpdateMyInfo", ctx, &domain.User{
					ID:          userID,
					Email:       "new@gmail.com",
					DisplayName: "new name",
				}).Return(nil)
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Edit current user successfully!"),
		},
		{
			name:   "success with empty display name clears it",
			userID: userID,
			body:   `{"email":"new@gmail.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("UpdateMyInfo", ctx, &domain.User{ID: userID, Email: "new@gmail.com"}).Return(nil)
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Edit current user successfully!"),
		},
		{
			name:   "missing email",
			userID: userID,
			body:   `{"display_name":"new name"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "Email is invalid (required)"),
		},
		{
			name:   "missing user id in context",
			userID: "",
			body:   `{"email":"new@gmail.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "malformed json",
			userID: userID,
			body:   `{abc`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", ""),
		},
		{
			name:   "invalid email",
			userID: userID,
			body:   `{"email":"not-an-email"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "Email is invalid (email)"),
		},
		{
			name:   "user not found",
			userID: userID,
			body:   `{"email":"new@gmail.com","display_name":"new name"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("UpdateMyInfo", ctx, &domain.User{ID: userID, Email: "new@gmail.com", DisplayName: "new name"}).
					Return(domain.ErrNotFound)
				return mockSvc
			},
			expectedCode: http.StatusNotFound,
			expectedResp: response.NewErrorResponse("My info not found", ""),
		},
		{
			name:   "duplicate email",
			userID: userID,
			body:   `{"email":"taken@gmail.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("UpdateMyInfo", ctx, &domain.User{ID: userID, Email: "taken@gmail.com"}).
					Return(&domain.DuplicateError{Field: "email"})
				return mockSvc
			},
			expectedCode: http.StatusConflict,
			expectedResp: response.NewErrorResponse("User already exists", "email already exists"),
		},
		{
			name:   "already exists without field detail",
			userID: userID,
			body:   `{"email":"taken@gmail.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("UpdateMyInfo", ctx, &domain.User{ID: userID, Email: "taken@gmail.com"}).
					Return(domain.ErrAlreadyExists)
				return mockSvc
			},
			expectedCode: http.StatusConflict,
			expectedResp: response.NewErrorResponse("User already exists", ""),
		},
		{
			name:   "service error",
			userID: userID,
			body:   `{"email":"new@gmail.com","display_name":"new name"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("UpdateMyInfo", ctx, &domain.User{ID: userID, Email: "new@gmail.com", DisplayName: "new name"}).
					Return(serviceError)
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
			ginCtx.Request = httptest.NewRequest(http.MethodPut, "/v1/info", bytes.NewReader([]byte(tc.body)))
			if tc.userID != "" {
				ginCtx.Set(domain.UserIDKey, tc.userID)
			}

			mockSvc := tc.setupMockSvc(t, ginCtx)
			testHandler := NewHandler(mockSvc, utils_mocks.NewPasswordUtil(t))
			testHandler.UpdateMyInfo(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
