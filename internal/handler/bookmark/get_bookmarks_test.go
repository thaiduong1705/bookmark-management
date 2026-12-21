package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/response"
	svc_mocks "bookmark-management/internal/service/mocks"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestBookmarkHandler_GetBookmarks(t *testing.T) {
	t.Parallel()
	const userID = "user-id-1"
	now := time.Now()
	formattedNow := now.Format("02-01-2006 15:04:05")
	bookmarks := []*domain.Bookmark{
		{ID: "b1", CreatedAt: now, UpdatedAt: now, UserID: userID, Code: "abc1234", URL: "https://one.com", Description: "one"},
		{ID: "b2", CreatedAt: now, UpdatedAt: now, UserID: userID, Code: "xyz9876", URL: "https://two.com", Description: "two"},
	}
	expectedData := []BookmarkData{
		{ID: "b1", Code: "abc1234", URL: "https://one.com", Description: "one", CreatedAt: formattedNow, UpdatedAt: formattedNow},
		{ID: "b2", Code: "xyz9876", URL: "https://two.com", Description: "two", CreatedAt: formattedNow, UpdatedAt: formattedNow},
	}

	testcases := []struct {
		name         string
		userID       string
		query        string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		expectedCode int
		expectedResp any
	}{
		{
			name:   "success with all query parameters",
			userID: userID,
			query:  "page=2&limit=10&sort_by=code&sort_order=asc",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				filter := domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{Page: 2, Limit: 10, SortBy: "code", SortOrder: "asc"}}
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(bookmarks, 21, nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: GetBookmarksResponse{
				Data:       expectedData,
				Pagination: PaginationData{Page: 2, Limit: 10, Total: 21},
			},
		},
		{
			name:   "success with default parameters",
			userID: userID,
			query:  "",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, domain.BookmarkFilter{Page: 1, Limit: 20, SortBy: "created_at", SortOrder: "desc"}).Return(bookmarks, 2, nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: GetBookmarksResponse{
				Data:       expectedData,
				Pagination: PaginationData{Page: 1, Limit: dbutil.DefaultLimit, Total: 2},
			},
		},
		{
			name:   "success with no bookmarks returns an empty list",
			userID: userID,
			query:  "",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, domain.BookmarkFilter{Page: 1, Limit: 20, SortBy: "created_at", SortOrder: "desc"}).Return([]*domain.Bookmark{}, 0, nil).Once()
				return mockSvc
			},
			expectedCode: http.StatusOK,
			expectedResp: GetBookmarksResponse{
				Data:       []BookmarkData{},
				Pagination: PaginationData{Page: 1, Limit: dbutil.DefaultLimit, Total: 0},
			},
		},
		{
			name:   "missing user id in context",
			userID: "",
			query:  "",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusUnauthorized,
			expectedResp: response.NewErrorResponse("Unauthorized", ""),
		},
		{
			name:   "page is not a number",
			userID: userID,
			query:  "page=abc",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", ""),
		},
		{
			name:   "negative page",
			userID: userID,
			query:  "page=-1",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "Page is invalid (min)"),
		},
		{
			name:   "limit above the maximum",
			userID: userID,
			query:  "limit=101",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "Limit is invalid (max)"),
		},
		{
			name:   "unknown sort column",
			userID: userID,
			query:  "sort_by=password",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "SortBy is invalid (oneof)"),
		},
		{
			name:   "unknown sort order",
			userID: userID,
			query:  "sort_order=sideways",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				return svc_mocks.NewBookmarkService(t)
			},
			expectedCode: http.StatusBadRequest,
			expectedResp: response.NewErrorResponse("Invalid request", "SortOrder is invalid (oneof)"),
		},
		{
			name:   "service error",
			userID: userID,
			query:  "",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, domain.BookmarkFilter{Page: 1, Limit: 20, SortBy: "created_at", SortOrder: "desc"}).Return(nil, -1, serviceError).Once()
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
			ginCtx.Request = httptest.NewRequest(http.MethodGet, "/v1/bookmarks?"+tc.query, nil)
			if tc.userID != "" {
				ginCtx.Set(jwt.UserIDKey, tc.userID)
			}

			mockSvc := tc.setupMockSvc(t, ginCtx)
			NewHandler(mockSvc).GetBookmarks(ginCtx)

			assert.Equal(t, tc.expectedCode, rec.Code)
			expectedResp, _ := json.Marshal(tc.expectedResp)
			assert.JSONEq(t, string(expectedResp), rec.Body.String())
		})
	}
}
