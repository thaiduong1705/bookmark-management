package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_GetBookmarks(t *testing.T) {
	t.Parallel()

	// setupMany adds 105 more bookmarks for user A on top of setupDb.
	setupMany := func(t *testing.T) *gorm.DB {
		db := setupDb(t)
		many := make([]domain.Bookmark, 105)
		for i := range many {
			many[i] = domain.Bookmark{UserID: userA, Code: fmt.Sprintf("many-%03d", i), URL: "https://many.com"}
		}
		assert.NoError(t, db.Create(&many).Error)
		return db
	}

	testcases := []struct {
		name        string
		setupDb     func(t *testing.T) *gorm.DB
		userID      string
		filter      domain.BookmarkFilter
		expectedIDs []string
		expectedLen int
		expectedErr error
	}{
		{
			name:        "default filter: newest first",
			setupDb:     setupDb,
			userID:      userA,
			expectedIDs: []string{bm2, bm1},
		},
		{
			name:        "only the user's bookmarks",
			setupDb:     setupDb,
			userID:      userB,
			expectedIDs: []string{bmB},
		},
		{
			name:        "user without bookmarks",
			setupDb:     setupDb,
			userID:      "00000000-0000-0000-0000-0000000000ff",
			expectedIDs: []string{},
		},
		{
			name:        "sort by created_at ascending",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{SortBy: domain.BookmarkSortCreatedAt, SortOrder: dbutil.SortAsc}},
			expectedIDs: []string{bm1, bm2},
		},
		{
			name:        "sort by code ascending",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{SortBy: domain.BookmarkSortCode, SortOrder: dbutil.SortAsc}},
			expectedIDs: []string{bm1, bm2},
		},
		{
			name:        "sort by url descending",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{SortBy: domain.BookmarkSortURL, SortOrder: dbutil.SortDesc}},
			expectedIDs: []string{bm2, bm1},
		},
		{
			name:        "unknown sort column falls back to created_at, keeping the order",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{SortBy: "nonexistent", SortOrder: dbutil.SortAsc}},
			expectedIDs: []string{bm1, bm2},
		},
		{
			name:        "sql injection in sort column falls back to created_at",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{SortBy: "code; DROP TABLE bookmarks;--", SortOrder: dbutil.SortAsc}},
			expectedIDs: []string{bm1, bm2},
		},
		{
			name:        "unknown sort order falls back to desc",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{SortBy: domain.BookmarkSortCode, SortOrder: "sideways"}},
			expectedIDs: []string{bm2, bm1},
		},
		{
			name:        "limit",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{Limit: 1}},
			expectedIDs: []string{bm2},
		},
		{
			name:        "limit and page",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{Limit: 1, Page: 2}},
			expectedIDs: []string{bm1},
		},
		{
			name:        "page past the end",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{Page: 10}},
			expectedIDs: []string{},
		},
		{
			name:        "page below 1 is treated as page 1",
			setupDb:     setupDb,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{Page: -5}},
			expectedIDs: []string{bm2, bm1},
		},
		{
			name:        "default limit",
			setupDb:     setupMany,
			userID:      userA,
			expectedLen: dbutil.DefaultLimit,
		},
		{
			name:        "limit is capped",
			setupDb:     setupMany,
			userID:      userA,
			filter:      domain.BookmarkFilter{BaseFilter: dbutil.BaseFilter{Limit: 1000}},
			expectedLen: dbutil.MaxLimit,
		},
		{
			name: "database error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDb(t)
				db.Error = errDb
				return db
			},
			userID:      userA,
			expectedErr: errDb,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := NewRepository(tc.setupDb(t))

			got, err := repo.GetBookmarks(t.Context(), tc.userID, tc.filter)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)

			if tc.expectedIDs == nil {
				assert.Len(t, got, tc.expectedLen)
				return
			}
			ids := make([]string, 0, len(got))
			for _, b := range got {
				ids = append(ids, b.ID)
			}
			assert.Equal(t, tc.expectedIDs, ids)
		})
	}
}
