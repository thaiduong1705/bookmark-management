package bookmark

import (
	"bookmark-management/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_GetBookmarkCount(t *testing.T) {
	t.Parallel()
	testcase := []struct {
		name          string
		setupDb       func(t *testing.T) *gorm.DB
		userID        string
		expectedCount int
		expectedErr   error
	}{
		{
			name:          "success",
			setupDb:       setupDb,
			userID:        userA,
			expectedCount: 2,
		},
		{
			name:          "userID not found",
			setupDb:       setupDb,
			userID:        "1231",
			expectedCount: 0,
		},
		{
			name: "db error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDb(t)
				db.Error = errDb
				return db
			},
			expectedErr:   errDb,
			expectedCount: -1,
		},
	}
	for _, tc := range testcase {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := tc.setupDb(t)
			repo := NewRepository(db)
			got, err := repo.GetBookmarkCount(t.Context(), tc.userID, domain.BookmarkFilter{})
			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr, err)
				assert.Equal(t, tc.expectedCount, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedCount, got)
		})
	}
}
