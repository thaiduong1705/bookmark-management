package url

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestUrlShortenService_GetUrl(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name                  string
		code                  string
		setupMock             func(t *testing.T, ctx context.Context) *repo_mocks.UrlShortenRepository
		setupMockBookmarkRepo func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository
		expectedUrl           string
		expectedErr           error
	}{
		{
			name: "success",
			code: "suc",
			setupMock: func(t *testing.T, ctx context.Context) *repo_mocks.UrlShortenRepository {
				mockRepo := repo_mocks.NewUrlShortenRepository(t)
				mockRepo.On("GetUrl", ctx, "suc").Return("http://test.com", nil)
				return mockRepo
			},
			expectedUrl: "http://test.com",
			expectedErr: nil,
		},
		{
			name: "repo error",
			code: "err",
			setupMock: func(t *testing.T, ctx context.Context) *repo_mocks.UrlShortenRepository {
				mockRepo := repo_mocks.NewUrlShortenRepository(t)
				mockRepo.On("GetUrl", ctx, "err").Return("", errRepo)
				return mockRepo
			},
			expectedErr: errRepo,
			expectedUrl: "",
		},
		{
			name: "url not found",
			code: "nofound",
			setupMock: func(t *testing.T, ctx context.Context) *repo_mocks.UrlShortenRepository {
				mockRepo := repo_mocks.NewUrlShortenRepository(t)
				mockRepo.On("GetUrl", ctx, "nofound").Return("", dbutil.ErrNotFound)
				return mockRepo
			},
			expectedUrl: "",
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "code starting with b but without the prefix is a shortened url",
			code: "bAbc123",
			setupMock: func(t *testing.T, ctx context.Context) *repo_mocks.UrlShortenRepository {
				mockRepo := repo_mocks.NewUrlShortenRepository(t)
				mockRepo.On("GetUrl", ctx, "bAbc123").Return("http://test.com", nil)
				return mockRepo
			},
			expectedUrl: "http://test.com",
		},
		{
			name: "bookmark code is looked up in the bookmark repository only",
			code: "b-1Z",
			setupMockBookmarkRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarkByCode", ctx, "b-1Z").Return(&domain.Bookmark{Code: "b-1Z", URL: "http://bookmark.com"}, nil)
				return mockRepo
			},
			expectedUrl: "http://bookmark.com",
		},
		{
			name: "bookmark not found",
			code: "b-nofound",
			setupMockBookmarkRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarkByCode", ctx, "b-nofound").Return(nil, dbutil.ErrNotFound)
				return mockRepo
			},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "bookmark repo error",
			code: "b-err",
			setupMockBookmarkRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarkByCode", ctx, "b-err").Return(nil, errRepo)
				return mockRepo
			},
			expectedErr: errRepo,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())

			mockRepo := repo_mocks.NewUrlShortenRepository(t)
			if tc.setupMock != nil {
				mockRepo = tc.setupMock(t, ctx)
			}
			mockBookmarkSvcRepo := repo_mocks.NewBookmarkRepository(t)
			if tc.setupMockBookmarkRepo != nil {
				mockBookmarkSvcRepo = tc.setupMockBookmarkRepo(t, ctx)
			}
			svc := NewService(mockRepo, mockBookmarkSvcRepo, utils_mocks.NewStringGenerator(t))
			url, err := svc.GetUrl(ctx, tc.code)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Empty(t, url)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedUrl, url)
		})
	}
}
