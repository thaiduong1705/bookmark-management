package integration_tests

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/api"
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/bookmark"
	"github.com/thaiduong1705/common_pkgs/response"
	jwt_mocks "github.com/thaiduong1705/common_pkgs/jwt/mocks"
	redisPkg "github.com/thaiduong1705/common_pkgs/redis"
	"github.com/thaiduong1705/common_pkgs/sqldb"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

const (
	seededBookmarkID          = "5b0c3d1e-7a4f-4c52-9b8e-2f6a1d9c0e11"
	seededBookmarkCode        = domain.BookmarkCodePrefix + "abc1234"
	seededBookmarkURL         = "https://example.com/seeded"
	seededBookmarkDescription = "seeded description"
)

// setupDbWithBookmark returns a migrated in-memory database holding the one bookmark of the seeded user.
func setupDbWithBookmark(t *testing.T) *gorm.DB {
	t.Helper()
	db := sqldb.InitMockDatabase(t)
	assert.NoError(t, db.AutoMigrate(&domain.Bookmark{}))
	assert.NoError(t, db.Create(&domain.Bookmark{
		ID:          seededBookmarkID,
		UserID:      seededUserID,
		Code:        seededBookmarkCode,
		URL:         seededBookmarkURL,
		Description: seededBookmarkDescription,
	}).Error)
	return db
}

func TestBookmark_CreateBookmark(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupMockDb  func(t *testing.T) *gorm.DB
		setupMockJwt func(t *testing.T) *jwt_mocks.Validator
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedData bookmark.BookmarkData
	}{
		{
			name:         "success",
			setupMockDb:  setupDbWithBookmark,
			setupMockJwt: setupJwtValidToken,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body, _ := json.Marshal(bookmark.CreateBookmarkRequest{URL: "https://example.com/new", Description: "new description"})
				req := httptest.NewRequest(http.MethodPost, "/v1/bookmarks", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+accessToken)
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusCreated,
			expectedData: bookmark.BookmarkData{
				URL:         "https://example.com/new",
				Description: "new description",
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp bookmark.BookmarkResponse
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			// The ID, code and timestamps are generated, so only check that they are present.
			assert.NotEmpty(t, resp.Data.ID)
			assert.True(t, strings.HasPrefix(resp.Data.Code, domain.BookmarkCodePrefix), "code %q must start with %q", resp.Data.Code, domain.BookmarkCodePrefix)
			assert.Greater(t, len(resp.Data.Code), len(domain.BookmarkCodePrefix))
			assert.NotEmpty(t, resp.Data.CreatedAt)
			assert.NotEmpty(t, resp.Data.UpdatedAt)
			assert.Equal(t, tc.expectedData.URL, resp.Data.URL)
			assert.Equal(t, tc.expectedData.Description, resp.Data.Description)

			// The bookmark must actually be persisted, owned by the authenticated user.
			var created domain.Bookmark
			assert.NoError(t, mockDb.First(&created, "id = ?", resp.Data.ID).Error)
			assert.Equal(t, seededUserID, created.UserID)
			assert.Equal(t, resp.Data.Code, created.Code)
			assert.Equal(t, tc.expectedData.URL, created.URL)
			assert.Equal(t, tc.expectedData.Description, created.Description)
		})
	}
}

func TestBookmark_GetBookmarks(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name               string
		setupMockDb        func(t *testing.T) *gorm.DB
		setupMockJwt       func(t *testing.T) *jwt_mocks.Validator
		setupRequest       func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode       int
		expectedData       []bookmark.BookmarkData
		expectedPagination bookmark.PaginationData
	}{
		{
			name:         "success",
			setupMockDb:  setupDbWithBookmark,
			setupMockJwt: setupJwtValidToken,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				req := httptest.NewRequest(http.MethodGet, "/v1/bookmarks", nil)
				req.Header.Set("Authorization", "Bearer "+accessToken)
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusOK,
			expectedData: []bookmark.BookmarkData{
				{
					ID:          seededBookmarkID,
					Code:        seededBookmarkCode,
					URL:         seededBookmarkURL,
					Description: seededBookmarkDescription,
				},
			},
			expectedPagination: bookmark.PaginationData{Page: 1, Limit: dbutil.DefaultLimit, Total: 1},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp bookmark.GetBookmarksResponse
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			// Timestamps are set by the database, so only check that they are present.
			for i := range resp.Data {
				assert.NotEmpty(t, resp.Data[i].CreatedAt)
				assert.NotEmpty(t, resp.Data[i].UpdatedAt)
				resp.Data[i].CreatedAt, resp.Data[i].UpdatedAt = "", ""
			}
			assert.Equal(t, tc.expectedData, resp.Data)
			assert.Equal(t, tc.expectedPagination, resp.Pagination)
		})
	}
}

func TestBookmark_UpdateBookmark(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name             string
		setupMockDb      func(t *testing.T) *gorm.DB
		setupMockJwt     func(t *testing.T) *jwt_mocks.Validator
		setupRequest     func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode     int
		expectedResp     response.Message
		expectedBookmark domain.Bookmark
	}{
		{
			name:         "success",
			setupMockDb:  setupDbWithBookmark,
			setupMockJwt: setupJwtValidToken,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body, _ := json.Marshal(bookmark.UpdateBookmarkRequest{URL: "https://example.com/updated", Description: "updated description"})
				req := httptest.NewRequest(http.MethodPut, "/v1/bookmarks/"+seededBookmarkID, bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+accessToken)
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Success"),
			expectedBookmark: domain.Bookmark{
				ID:          seededBookmarkID,
				UserID:      seededUserID,
				Code:        seededBookmarkCode,
				URL:         "https://example.com/updated",
				Description: "updated description",
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp response.Message
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Equal(t, tc.expectedResp, resp)

			// The change must actually be persisted, and the code must stay the same.
			var updated domain.Bookmark
			assert.NoError(t, mockDb.First(&updated, "id = ?", seededBookmarkID).Error)
			assert.Equal(t, tc.expectedBookmark.UserID, updated.UserID)
			assert.Equal(t, tc.expectedBookmark.Code, updated.Code)
			assert.Equal(t, tc.expectedBookmark.URL, updated.URL)
			assert.Equal(t, tc.expectedBookmark.Description, updated.Description)
		})
	}
}

func TestBookmark_DeleteBookmark(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupMockDb  func(t *testing.T) *gorm.DB
		setupMockJwt func(t *testing.T) *jwt_mocks.Validator
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedResp response.Message
	}{
		{
			name:         "success",
			setupMockDb:  setupDbWithBookmark,
			setupMockJwt: setupJwtValidToken,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				req := httptest.NewRequest(http.MethodDelete, "/v1/bookmarks/"+seededBookmarkID, nil)
				req.Header.Set("Authorization", "Bearer "+accessToken)
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Success"),
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp response.Message
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Equal(t, tc.expectedResp, resp)

			// The bookmark must actually be gone.
			var count int64
			assert.NoError(t, mockDb.Model(&domain.Bookmark{}).Where("id = ?", seededBookmarkID).Count(&count).Error)
			assert.Equal(t, int64(0), count)
		})
	}
}
