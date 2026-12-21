package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/response"
	svc_mocks "bookmark-management/internal/service/mocks"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

var serviceError = errors.New("service error")

func TestBookmarkHandler_CreateBookmark(t *testing.T) {
	t.Parallel()
	const userID = "user-id-1"
	now := time.Now()
	input := &domain.Bookmark{UserID: userID, URL: "https://example.com/page", Description: "my page"}

	testcases := []struct {
		name         string
		userID       string
		body         string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		expectedCode int
		expectedResp any
	}{
		{
			name:   "success",
			userID: userID,
			body:   `{"url":"https://example.com/page","description":"my page"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("CreateBookmark", ctx, input).Return(&domain.Bookmark{
					ID: "b1", CreatedAt: now, UpdatedAt: now,
					UserID:      userID,
					Code:        "abc1234",
					URL:         "https://example.com/page",
					Description: "my page",
				}, nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusCreated,
			expectedResp: BookmarkResponse{
				Message: response.NewMessage("Create a bookmark successfully!"),
				Data: BookmarkData{
					ID:          "b1",
					Code:        "abc1234",
					URL:         "https://example.com/page",
					Description: "my page",
					CreatedAt:   now.Format("02-01-2006 15:04:05"),
					UpdatedAt:   now.Format("02-01-2006 15:04:05"),
				},
			},
		},
		{
			name:   "missing user id in context",
			userID: "",
			body:   `{"url":"https://example.com/page"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "malformed json",
			userID: userID,
			body:   `{abc`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", ""),
		},
		{
			name:   "missing url",
			userID: userID,
			body:   `{"description":"my page"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "URL is invalid (required)"),
		},
		{
			name:   "url is not a url",
			userID: userID,
			body:   `{"url":"not a url"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "URL is invalid (http_url)"),
		},
		{
			name:   "url with a non-http scheme",
			userID: userID,
			body:   `{"url":"javascript:alert(1)"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "URL is invalid (http_url)"),
		},
		{
			name:   "invalid bookmark data",
			userID: userID,
			body:   `{"url":"https://example.com/page","description":"my page"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("CreateBookmark", ctx, input).Return(nil, dbutil.ErrInvalidInput).Once()
				return mockSvc
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "invalid bookmark data"),
		},
		{
			name:   "service error",
			userID: userID,
			body:   `{"url":"https://example.com/page","description":"my page"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("CreateBookmark", ctx, input).Return(nil, serviceError).Once()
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
			ginCtx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", bytes.NewBufferString(tc.body))
			if tc.userID != "" {
				ginCtx.Set(jwt.UserIDKey, tc.userID)
			}

			mockSvc := tc.setupMockSvc(t, ginCtx)
			testHandler := NewHandler(mockSvc)
			testHandler.CreateBookmark(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
