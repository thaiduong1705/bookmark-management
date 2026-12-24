package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	svc_mocks "bookmark-management/internal/service/mocks"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

var errRedis = errors.New("redis down")

func TestBookmarkCache_GetBookmarks(t *testing.T) {
	t.Parallel()

	userID := "u1"
	filter := domain.BookmarkFilter{Page: 2, Limit: 1, SortBy: domain.BookmarkSortCreatedAt, SortOrder: dbutil.SortDesc}
	bookmarks := []*domain.Bookmark{{UserID: userID, Code: "abc1234", URL: "ytb.com"}}
	count := 21
	cached := cachedBookmarks{Bookmarks: bookmarks, Count: count}
	groupName := "bookmarks:userID=u1"
	keyName := "page=2:limit=1:sort=created_at:sortOrder=desc"

	testcases := []struct {
		name string

		filter *domain.BookmarkFilter // overrides the default filter when set

		setupMockSvc   func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		setupMockCache func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository

		expectedList  []*domain.Bookmark
		expectedCount int
		expectedErr   error
	}{
		{
			name: "cache hit",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				data, err := json.Marshal(cached)
				assert.NoError(t, err)
				mockCache.On("GetCache", ctx, groupName, keyName).Return(data, nil)
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
		{
			name: "cache miss",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(bookmarks, count, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, keyName).Return(nil, redis.Nil).Once()
				data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count})
				assert.NoError(t, err)
				mockCache.On("SetCache", ctx, groupName, keyName, data, 1*time.Hour).Return(nil).Once()
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
		{
			name: "fail to unmarshal byte data",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(bookmarks, count, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, keyName).Return([]byte("invalid json"), nil).Once()
				mockCache.On("DeleteCache", ctx, groupName, keyName).Return(nil).Once()
				data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count})
				assert.NoError(t, err)
				mockCache.On("SetCache", ctx, groupName, keyName, data, 1*time.Hour).Return(nil).Once()
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
		{
			name: "cache empty data",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(bookmarks, count, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, keyName).Return([]byte("invalid json"), redis.Nil).Once()
				data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count})
				assert.NoError(t, err)
				mockCache.On("SetCache", ctx, groupName, keyName, data, 1*time.Hour).Return(nil).Once()
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
		{
			name: "get cache get error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(bookmarks, count, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, keyName).Return(nil, errRedis).Once()
				data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count})
				assert.NoError(t, err)
				mockCache.On("SetCache", ctx, groupName, keyName, data, 1*time.Hour).Return(errRedis).Once()
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
		{
			name: "svc get bookmark error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(nil, -1, errRepo).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, keyName).Return(nil, errRedis).Once()
				return mockCache
			},
			expectedList:  nil,
			expectedCount: -1,
			expectedErr:   errRepo,
		},
		{
			name: "set cache error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, filter).Return(bookmarks, count, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count})
				assert.NoError(t, err)
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, keyName).Return(data, errRedis).Once()
				mockCache.On("SetCache", ctx, groupName, keyName, data, 1*time.Hour).Return(errRedis).Once()
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
		{
			name:   "different sort uses a different cache key",
			filter: &domain.BookmarkFilter{Page: 2, Limit: 1, SortBy: domain.BookmarkSortCode, SortOrder: dbutil.SortAsc},
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarks", ctx, userID, domain.BookmarkFilter{Page: 2, Limit: 1, SortBy: domain.BookmarkSortCode, SortOrder: dbutil.SortAsc}).Return(bookmarks, count, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				sortedKey := "page=2:limit=1:sort=code:sortOrder=asc"
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("GetCache", ctx, groupName, sortedKey).Return(nil, redis.Nil).Once()
				data, err := json.Marshal(cachedBookmarks{Bookmarks: bookmarks, Count: count})
				assert.NoError(t, err)
				mockCache.On("SetCache", ctx, groupName, sortedKey, data, 1*time.Hour).Return(nil).Once()
				return mockCache
			},
			expectedList:  bookmarks,
			expectedCount: count,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := filter
			if tc.filter != nil {
				f = *tc.filter
			}
			cacheSvc := NewBookmarkCache(tc.setupMockSvc(t, t.Context()), tc.setupMockCache(t, t.Context()))
			got, gotCount, err := cacheSvc.GetBookmarks(t.Context(), userID, f)

			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr, err)
				assert.Equal(t, tc.expectedList, got)
				assert.Equal(t, tc.expectedCount, gotCount)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedList, got)
			assert.Equal(t, tc.expectedCount, gotCount)
		})
	}
}

func TestBookmarkCache_CreateBookmark(t *testing.T) {
	t.Parallel()
	input := &domain.Bookmark{
		Code:   "a123",
		UserID: "u1",
		URL:    "fb.com",
	}
	testcases := []struct {
		name           string
		setupMockSvc   func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		setupMockCache func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository
		expectedResult *domain.Bookmark
		expectedErr    error
	}{
		{
			name: "success",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("CreateBookmark", ctx, input).Return(input, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("DeleteCache", ctx, "bookmarks:userID=u1", "").Return(nil).Once()
				return mockCache
			},
			expectedResult: input,
		},
		{
			name: "error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("CreateBookmark", ctx, input).Return(nil, errRepo).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				return mockCache
			},
			expectedErr: errRepo,
		},
		{
			name: "cache delete error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("CreateBookmark", ctx, input).Return(input, nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("DeleteCache", ctx, "bookmarks:userID=u1", "").Return(errRedis).Once()
				return mockCache
			},
			expectedResult: input,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cacheSvc := NewBookmarkCache(tc.setupMockSvc(t, t.Context()), tc.setupMockCache(t, t.Context()))
			got, err := cacheSvc.CreateBookmark(t.Context(), input)

			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedResult, got)
		})
	}
}

func TestBookmarkCache_UpdateBookmark(t *testing.T) {
	t.Parallel()
	input := &domain.Bookmark{
		Code:   "a123",
		UserID: "u1",
		URL:    "fb.com",
	}
	testcases := []struct {
		name           string
		setupMockSvc   func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		setupMockCache func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository
		expectedErr    error
	}{
		{
			name: "success",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("DeleteCache", ctx, "bookmarks:userID=u1", "").Return(nil).Once()
				return mockCache
			},
		},
		{
			name: "error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(errRepo).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				return repo_mocks.NewCacheRepository(t)
			},
			expectedErr: errRepo,
		},
		{
			name: "cache delete error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("UpdateBookmark", ctx, input).Return(nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("DeleteCache", ctx, "bookmarks:userID=u1", "").Return(errRedis).Once()
				return mockCache
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cacheSvc := NewBookmarkCache(tc.setupMockSvc(t, t.Context()), tc.setupMockCache(t, t.Context()))
			err := cacheSvc.UpdateBookmark(t.Context(), input)

			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestBookmarkCache_DeleteBookmark(t *testing.T) {
	t.Parallel()
	id, userID := "a123", "u1"
	testcases := []struct {
		name           string
		setupMockSvc   func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		setupMockCache func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository
		expectedErr    error
	}{
		{
			name: "success",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("DeleteBookmark", ctx, id, userID).Return(nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("DeleteCache", ctx, "bookmarks:userID=u1", "").Return(nil).Once()
				return mockCache
			},
		},
		{
			name: "error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("DeleteBookmark", ctx, id, userID).Return(errRepo).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				return repo_mocks.NewCacheRepository(t)
			},
			expectedErr: errRepo,
		},
		{
			name: "cache delete error",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("DeleteBookmark", ctx, id, userID).Return(nil).Once()
				return mockSvc
			},
			setupMockCache: func(t *testing.T, ctx context.Context) *repo_mocks.CacheRepository {
				mockCache := repo_mocks.NewCacheRepository(t)
				mockCache.On("DeleteCache", ctx, "bookmarks:userID=u1", "").Return(errRedis).Once()
				return mockCache
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cacheSvc := NewBookmarkCache(tc.setupMockSvc(t, t.Context()), tc.setupMockCache(t, t.Context()))
			err := cacheSvc.DeleteBookmark(t.Context(), id, userID)

			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestBookmarkCache_GetBookmarkByCode(t *testing.T) {
	t.Parallel()

	found := &domain.Bookmark{Code: "b-1Z", URL: "https://a.com"}
	testcases := []struct {
		name         string
		setupMockSvc func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService
		expected     *domain.Bookmark
		expectedErr  error
	}{
		{
			name: "delegates to the wrapped service",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarkByCode", ctx, "b-1Z").Return(found, nil).Once()
				return mockSvc
			},
			expected: found,
		},
		{
			name: "returns the error of the wrapped service",
			setupMockSvc: func(t *testing.T, ctx context.Context) *svc_mocks.BookmarkService {
				mockSvc := svc_mocks.NewBookmarkService(t)
				mockSvc.On("GetBookmarkByCode", ctx, "b-1Z").Return(nil, dbutil.ErrNotFound).Once()
				return mockSvc
			},
			expectedErr: dbutil.ErrNotFound,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// The cache is never touched, so an empty mock fails the test if it is used.
			bc := NewBookmarkCache(tc.setupMockSvc(t, t.Context()), repo_mocks.NewCacheRepository(t))

			got, err := bc.GetBookmarkByCode(t.Context(), "b-1Z")
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}
