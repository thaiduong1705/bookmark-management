package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	svc_mocks "bookmark-management/internal/service/mocks"
	utils_mocks "bookmark-management/pkg/utils/mocks"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandler_GetMyInfo(t *testing.T) {
	t.Parallel()
	const userID = "user-id-1"
	now := time.Now()

	testcases := []struct {
		name         string
		userID       string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.UserService
		expectedCode int
		expectedResp any
	}{
		{
			name:   "success",
			userID: userID,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("GetMyInfo", ctx, userID).Return(&domain.User{
					ID:          userID,
					Username:    "test_username",
					Email:       "test@gmail.com",
					DisplayName: "test display name",
					Password:    "hashed_password",
					CreatedAt:   now,
					UpdatedAt:   now,
				}, nil)
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: MyInfoResponse{
				Message: response.NewMessage(""),
				Data: RegisterData{
					ID:          userID,
					Username:    "test_username",
					Email:       "test@gmail.com",
					DisplayName: "test display name",
					CreatedAt:   now.Format("02-01-2006 15:04:05"),
					UpdatedAt:   now.Format("02-01-2006 15:04:05"),
				},
			},
		},
		{
			name:   "missing user id in context",
			userID: "",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				return svc_mocks.NewUserService(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "user not found",
			userID: userID,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("GetMyInfo", ctx, userID).Return(nil, domain.ErrNotFound)
				return mockSvc
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "service error",
			userID: userID,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.UserService {
				mockSvc := svc_mocks.NewUserService(t)
				mockSvc.On("GetMyInfo", ctx, userID).Return(nil, serviceError)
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
			ginCtx.Request = httptest.NewRequest(http.MethodGet, "/v1/info", nil)
			if tc.userID != "" {
				ginCtx.Set(domain.UserIDKey, tc.userID)
			}

			mockSvc := tc.setupMockSvc(t, ginCtx)
			testHandler := NewHandler(mockSvc, utils_mocks.NewPasswordUtil(t))
			testHandler.GetMyInfo(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
