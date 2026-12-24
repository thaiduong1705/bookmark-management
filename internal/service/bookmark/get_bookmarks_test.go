package bookmark

import (
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestService_GetBookmarks(t *testing.T) {
	t.Parallel()

	filter := domain.BookmarkFilter{Page: 2, Limit: 10}
	bookmarks := []*domain.Bookmark{{UserID: "u1", Code: "abc1234"}}

	testcases := []struct {
		name          string
		setupMockRepo func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository
		expectedList  []*domain.Bookmark
		expectedCount int
		expectedErr   error
	}{
		{
			name: "success",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarks", ctx, "u1", filter).Return(bookmarks, nil).Once()
				mockRepo.On("GetBookmarkCount", ctx, "u1", filter).Return(21, nil).Once()
				return mockRepo
			},
			expectedList:  bookmarks,
			expectedCount: 21,
		},
		{
			name: "get bookmarks error",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarks", ctx, "u1", filter).Return(nil, errRepo).Once()
				return mockRepo
			},
			expectedErr: errRepo,
		},
		{
			name: "get bookmark count error",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarks", ctx, "u1", filter).Return(bookmarks, nil).Once()
				mockRepo.On("GetBookmarkCount", ctx, "u1", filter).Return(0, errRepo).Once()
				return mockRepo
			},
			expectedErr: errRepo,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := tc.setupMockRepo(t, t.Context())
			svc := NewService(mockRepo, utils_mocks.NewStringGenerator(t))

			got, count, err := svc.GetBookmarks(t.Context(), "u1", filter)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedList, got)
			assert.Equal(t, tc.expectedCount, count)
		})
	}
}
