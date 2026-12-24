package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestService_UpdateBookmark(t *testing.T) {
	t.Parallel()

	input := &domain.Bookmark{ID: "b1", UserID: "u1", URL: "https://new.com", Description: "new"}

	testcases := []struct {
		name          string
		setupMockRepo func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository
		expectedErr   error
	}{
		{
			name: "success",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("UpdateBookmark", ctx, input).Return(nil).Once()
				return mockRepo
			},
		},
		{
			name: "not found",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("UpdateBookmark", ctx, input).Return(dbutil.ErrNotFound).Once()
				return mockRepo
			},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "repository error",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("UpdateBookmark", ctx, input).Return(errRepo).Once()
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

			err := svc.UpdateBookmark(t.Context(), input)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
