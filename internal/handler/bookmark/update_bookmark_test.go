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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestBookmarkHandler_UpdateBookmark(t *testing.T) {
	t.Parallel()
	const (
		userID     = "user-id-1"
		bookmarkID = "10000000-0000-0000-0000-000000000001"
	)
	input := &domain.Bookmark{ID: bookmarkID, UserID: userID, URL: "https://new.com", Description: "new"}

	testcases := []struct {
		name         string
		userID       string
		id           string
		body         string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		expectedCode int
		expectedResp any
	}{
		{
			name:   "success",
			userID: userID,
			id:     bookmarkID,
			body:   `{"url":"https://new.com","description":"new"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Success"),
		},
		{
			name:   "empty description clears it",
			userID: userID,
			id:     bookmarkID,
			body:   `{"url":"https://new.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, &domain.Bookmark{ID: bookmarkID, UserID: userID, URL: "https://new.com"}).Return(nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Success"),
		},
		{
			name:   "missing user id in context",
			userID: "",
			id:     bookmarkID,
			body:   `{"url":"https://new.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "invalid bookmark id",
			userID: userID,
			id:     "not-a-uuid",
			body:   `{"url":"https://new.com"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "invalid bookmark id"),
		},
		{
			name:   "malformed json",
			userID: userID,
			id:     bookmarkID,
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
			id:     bookmarkID,
			body:   `{"description":"new"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "URL is invalid (required)"),
		},
		{
			name:   "url with a non-http scheme",
			userID: userID,
			id:     bookmarkID,
			body:   `{"url":"javascript:alert(1)"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "URL is invalid (http_url)"),
		},
		{
			name:   "bookmark not found",
			userID: userID,
			id:     bookmarkID,
			body:   `{"url":"https://new.com","description":"new"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(dbutil.ErrNotFound).Once()
				return mockSvc
			},
			expectedCode: http.StatusNotFound,
			expectedResp: response.NewErrorResponse("Bookmark not found", ""),
		},
		{
			name:   "invalid bookmark data",
			userID: userID,
			id:     bookmarkID,
			body:   `{"url":"https://new.com","description":"new"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(dbutil.ErrInvalidInput).Once()
				return mockSvc
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "invalid bookmark data"),
		},
		{
			name:   "service error",
			userID: userID,
			id:     bookmarkID,
			body:   `{"url":"https://new.com","description":"new"}`,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(serviceError).Once()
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
			ginCtx.Request = httptest.NewRequest(http.MethodPut, "/v1/bookmarks/"+tc.id, bytes.NewReader([]byte(tc.body)))
			ginCtx.Params = gin.Params{{Key: "id", Value: tc.id}}
			if tc.userID != "" {
				ginCtx.Set(jwt.UserIDKey, tc.userID)
			}

			mockSvc := tc.setupMockSvc(t, ginCtx)
			NewHandler(mockSvc).UpdateBookmark(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
