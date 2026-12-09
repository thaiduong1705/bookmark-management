package bookmark

import (
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	svc_mocks "bookmark-management/internal/service/mocks"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestBookmarkCache_GetBookmarks(t *testing.T) {
	t.Parallel()

	userID := "u1"
	filter := domain.BookmarkFilter{Page: 2, Limit: 1}
	bookmarks := []*domain.Bookmark{{UserID: userID, Code: "abc1234", URL: "ytb.com"}}
	count := 21
	cached := cachedBookmarks{Bookmarks: bookmarks, Count: count}
	groupName := "bookmarks:userID=u1"
	keyName := "page=2:limit=1"

	testcases := []struct {
		name string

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
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cacheSvc := NewBookmarkCache(tc.setupMockSvc(t, t.Context()), tc.setupMockCache(t, t.Context()))
			got, gotCount, err := cacheSvc.GetBookmarks(t.Context(), userID, filter)

			if tc.expectedErr != nil {
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedList, got)
			assert.Equal(t, tc.expectedCount, gotCount)
		})
	}
}
