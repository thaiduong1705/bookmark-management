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

func TestService_GetBookmarkByCode(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name          string
		setupMockRepo func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository
		expected      *domain.Bookmark
		expectedErr   error
	}{
		{
			name: "success",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarkByCode", ctx, "b-1Z").Return(&domain.Bookmark{Code: "b-1Z", URL: "https://a.com"}, nil).Once()
				return mockRepo
			},
			expected: &domain.Bookmark{Code: "b-1Z", URL: "https://a.com"},
		},
		{
			name: "not found",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarkByCode", ctx, "b-1Z").Return(nil, dbutil.ErrNotFound).Once()
				return mockRepo
			},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "repository error",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("GetBookmarkByCode", ctx, "b-1Z").Return(nil, errRepo).Once()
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

			got, err := svc.GetBookmarkByCode(t.Context(), "b-1Z")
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
