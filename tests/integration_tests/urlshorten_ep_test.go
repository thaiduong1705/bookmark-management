package integration_tests

import (
	"bookmark-management/internal/api"
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/response"
	urlshortenhandler "bookmark-management/internal/handler/url"
	jwt_mocks "github.com/thaiduong1705/common_pkgs/jwt/mocks"
	redisPkg "github.com/thaiduong1705/common_pkgs/redis"
	"github.com/thaiduong1705/common_pkgs/sqldb"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestUrlShorten_CreateUrl(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedResp any
	}{
		{
			name: "success",
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body, _ := json.Marshal(urlshortenhandler.CreateRequest{
					Url: "http://test.com",
					Exp: 1,
				})
				req := httptest.NewRequest(http.MethodPost, "/v1/links/shorten", bytes.NewReader(body))
				rec := httptest.NewRecorder()
				return rec, req
			},
			expectedCode: http.StatusCreated,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := sqldb.InitMockDatabase(t)
			mockJwt := jwt_mocks.NewValidator(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			if tc.expectedResp != nil {
				expectedResp, _ := json.Marshal(tc.expectedResp)
				assert.JSONEq(t, string(expectedResp), rec.Body.String())
				return
			}
			var resp urlshortenhandler.CreateResponse
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Len(t, resp.Code, domain.RandomLength)
		})
	}
}

func TestUrlShorten_RedirectUrl(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		code         string
		url          string
		setupMockDb  func(t *testing.T) *gorm.DB // defaults to an empty database
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedLoc  string
		expectedResp any
	}{
		{
			name: "success",
			code: "test",
			url:  "http://test.com",
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				target := "/v1/links/shorten/" + url.PathEscape("test")
				req := httptest.NewRequest(http.MethodGet, target, nil)
				rec := httptest.NewRecorder()
				return rec, req
			},
			expectedCode: http.StatusMovedPermanently,
			expectedLoc:  "http://test.com",
		},
		{
			name: "code not found",
			code: "test",
			url:  "http://test.com",
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				target := "/v1/links/shorten/" + url.PathEscape("aaa")
				req := httptest.NewRequest(http.MethodGet, target, nil)
				rec := httptest.NewRecorder()
				return rec, req
			},
			expectedCode: http.StatusNotFound,
			expectedResp: response.NewErrorResponse("URL not found", ""),
		},
		{
			name:        "bookmark code redirects to the bookmark url",
			code:        "test",
			url:         "http://test.com",
			setupMockDb: setupDbWithBookmark,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				target := "/v1/links/shorten/" + url.PathEscape(seededBookmarkCode)
				return httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil)
			},
			expectedCode: http.StatusMovedPermanently,
			expectedLoc:  seededBookmarkURL,
		},
		{
			name:        "bookmark code not found",
			code:        "test",
			url:         "http://test.com",
			setupMockDb: setupDbWithBookmark,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				target := "/v1/links/shorten/" + url.PathEscape(domain.BookmarkCodePrefix+"missing")
				return httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil)
			},
			expectedCode: http.StatusNotFound,
			expectedResp: response.NewErrorResponse("URL not found", ""),
		},
		{
			name:        "bookmark code is not looked up in redis",
			code:        domain.BookmarkCodePrefix + "redisonly",
			url:         "http://redis.com",
			setupMockDb: setupDbWithBookmark,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				target := "/v1/links/shorten/" + url.PathEscape(domain.BookmarkCodePrefix+"redisonly")
				return httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil)
			},
			expectedCode: http.StatusNotFound,
			expectedResp: response.NewErrorResponse("URL not found", ""),
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockRedis.Set(t.Context(), tc.code, tc.url, 0)
			setupMockDb := tc.setupMockDb
			if setupMockDb == nil {
				setupMockDb = sqldb.InitMockDatabase
			}
			mockDb := setupMockDb(t)
			mockJwt := jwt_mocks.NewValidator(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			assert.Equal(t, tc.expectedLoc, rec.Header().Get("Location"))
			if tc.expectedResp != nil {
				expectedResp, _ := json.Marshal(tc.expectedResp)
				assert.JSONEq(t, string(expectedResp), rec.Body.String())
			}
		})
	}
}
