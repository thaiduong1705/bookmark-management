package bookmark

import (
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	errRepo = errors.New("repo error")
)

func TestService_CreateBookmark(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name            string
		setupMockRepo   func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository
		setUpMockStrGen func(t *testing.T) *utils_mocks.StringGenerator
		expectedCode    string
		expectedErr     error
	}{
		{
			name: "success",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				mockStr := utils_mocks.NewStringGenerator(t)
				mockStr.On("EncodeBase62", uint64(1)).Return("abc1234").Once()
				return mockStr
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("NextCodeInt", ctx).Return(int64(1), nil).Once()
				mockRepo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *domain.Bookmark) bool { return b.Code == "b-abc1234" })).Return(&domain.Bookmark{UserID: "u1", Code: "b-abc1234"}, nil).Once()
				return mockRepo
			},
			expectedCode: "b-abc1234",
		},
		{
			name: "cant get next code int",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				return utils_mocks.NewStringGenerator(t)
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("NextCodeInt", ctx).Return(int64(-1), errRepo).Once()
				return mockRepo
			},
			expectedErr: errRepo,
		},
		{
			name: "fail to create bookmark",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				mockStr := utils_mocks.NewStringGenerator(t)
				mockStr.On("EncodeBase62", uint64(1)).Return("abc1234").Once()
				return mockStr
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("NextCodeInt", ctx).Return(int64(1), nil).Once()
				mockRepo.On("CreateBookmark", ctx, mock.Anything).Return(nil, errRepo).Once()
				return mockRepo
			},
			expectedErr: errRepo,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := tc.setupMockRepo(t, t.Context())
			mockStrGen := tc.setUpMockStrGen(t)
			svc := NewService(mockRepo, mockStrGen)

			got, err := svc.CreateBookmark(t.Context(), &domain.Bookmark{UserID: "u1", URL: "https://a.com"})
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedCode, got.Code)
			assert.Equal(t, "u1", got.UserID)
		})
	}
}
