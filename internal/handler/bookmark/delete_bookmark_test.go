package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"github.com/thaiduong1705/common_pkgs/response"
	svc_mocks "bookmark-management/internal/service/mocks"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestBookmarkHandler_DeleteBookmark(t *testing.T) {
	t.Parallel()
	const (
		userID     = "user-id-1"
		bookmarkID = "10000000-0000-0000-0000-000000000001"
	)

	testcases := []struct {
		name         string
		userID       string
		id           string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		expectedCode int
		expectedResp any
	}{
		{
			name:   "success",
			userID: userID,
			id:     bookmarkID,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("DeleteBookmark", ctx, bookmarkID, userID).Return(nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Success"),
		},
		{
			name:   "missing user id in context",
			userID: "",
			id:     bookmarkID,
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
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "invalid bookmark id"),
		},
		{
			name:   "bookmark not found",
			userID: userID,
			id:     bookmarkID,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("DeleteBookmark", ctx, bookmarkID, userID).Return(dbutil.ErrNotFound).Once()
				return mockSvc
			},
			expectedCode: http.StatusNotFound,
			expectedResp: response.NewErrorResponse("Bookmark not found", ""),
		},
		{
			name:   "service error",
			userID: userID,
			id:     bookmarkID,
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("DeleteBookmark", ctx, bookmarkID, userID).Return(serviceError).Once()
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
			ginCtx.Request = httptest.NewRequest(http.MethodDelete, "/v1/bookmarks/"+tc.id, nil)
			ginCtx.Params = gin.Params{{Key: "id", Value: tc.id}}
			if tc.userID != "" {
				ginCtx.Set(jwt.UserIDKey, tc.userID)
			}

			mockSvc := tc.setupMockSvc(t, ginCtx)
			NewHandler(mockSvc).DeleteBookmark(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
