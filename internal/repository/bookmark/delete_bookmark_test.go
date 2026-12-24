package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_DeleteBookmark(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name        string
		setupDb     func(t *testing.T) *gorm.DB
		id          string
		userID      string
		expectedErr error
		mustSurvive bool
	}{
		{
			name:    "success",
			setupDb: setupDb,
			id:      bm1,
			userID:  userA,
		},
		{
			name:        "not found",
			setupDb:     setupDb,
			id:          "10000000-0000-0000-0000-0000000000ff",
			userID:      userA,
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name:        "bookmark owned by another user",
			setupDb:     setupDb,
			id:          bmB,
			userID:      userA,
			expectedErr: dbutil.ErrNotFound,
			mustSurvive: true,
		},
		{
			name: "database error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDb(t)
				db.Error = errDb
				return db
			},
			id:          bm1,
			userID:      userA,
			expectedErr: errDb,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := tc.setupDb(t)
			repo := NewRepository(db)

			err := repo.DeleteBookmark(t.Context(), tc.id, tc.userID)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				if tc.mustSurvive {
					var count int64
					assert.NoError(t, db.Model(&domain.Bookmark{}).Where("id = ?", tc.id).Count(&count).Error)
					assert.Equal(t, int64(1), count)
				}
				return
			}
			assert.NoError(t, err)

			var count int64
			assert.NoError(t, db.Model(&domain.Bookmark{}).Where("id = ?", tc.id).Count(&count).Error)
			assert.Equal(t, int64(0), count)
		})
	}
}
