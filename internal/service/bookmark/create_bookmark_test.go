package bookmark

import (
	"bookmark-management/internal/domain"
	repo_mocks "bookmark-management/internal/repository/mocks"
	utils_mocks "bookmark-management/pkg/utils/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	errGenerate = errors.New("generate error")
	errRepo     = errors.New("repo error")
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
			name: "success on the first code",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				mockStr := utils_mocks.NewStringGenerator(t)
				mockStr.On("Generate", domain.RandomLength).Return("abc1234", nil).Once()
				return mockStr
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *domain.Bookmark) bool { return b.Code == "abc1234" })).Return(&domain.Bookmark{UserID: "u1", Code: "abc1234"}, nil).Once()
				return mockRepo
			},
			expectedCode: "abc1234",
		},
		{
			name: "retries with a new code when the code is taken",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				mockStr := utils_mocks.NewStringGenerator(t)
				mockStr.On("Generate", domain.RandomLength).Return("taken00", nil).Once()
				mockStr.On("Generate", domain.RandomLength).Return("free000", nil).Once()
				return mockStr
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				mockRepo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *domain.Bookmark) bool { return b.Code == "taken00" })).Return(nil, &domain.DuplicateError{Field: "Code"}).Once()
				mockRepo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *domain.Bookmark) bool { return b.Code == "free000" })).Return(&domain.Bookmark{UserID: "u1", Code: "free000"}, nil).Once()
				return mockRepo
			},
			expectedCode: "free000",
		},
		{
			name: "generator error",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				mockStr := utils_mocks.NewStringGenerator(t)
				mockStr.On("Generate", domain.RandomLength).Return("", errGenerate).Once()
				return mockStr
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
				return mockRepo
			},
			expectedErr: errGenerate,
		},
		{
			name: "repository error is not retried",
			setUpMockStrGen: func(t *testing.T) *utils_mocks.StringGenerator {
				mockStr := utils_mocks.NewStringGenerator(t)
				mockStr.On("Generate", domain.RandomLength).Return("abc1234", nil).Once()
				return mockStr
			},
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.BookmarkRepository {
				mockRepo := repo_mocks.NewBookmarkRepository(t)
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
