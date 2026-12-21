package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_GetBookmarkByCode(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name        string
		setupDb     func(t *testing.T) *gorm.DB
		code        string
		expectedID  string
		expectedURL string
		expectedErr error
	}{
		{
			name:        "success",
			setupDb:     setupDb,
			code:        "code1",
			expectedID:  bm1,
			expectedURL: "https://one.com",
		},
		{
			name:        "code not found",
			setupDb:     setupDb,
			code:        "missing",
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "db error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDb(t)
				db.Error = errDb
				return db
			},
			code:        "code1",
			expectedErr: errDb,
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := NewRepository(tc.setupDb(t))
			got, err := repo.GetBookmarkByCode(t.Context(), tc.code)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedID, got.ID)
			assert.Equal(t, tc.expectedURL, got.URL)
		})
	}
}
