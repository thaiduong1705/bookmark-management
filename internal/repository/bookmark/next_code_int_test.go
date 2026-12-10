package bookmark

import (
	"bookmark-management/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_NextCodeInt(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupDb      func(t *testing.T) *gorm.DB
		expectedNext int64
		expectedErr  error
	}{
		{
			name:         "empty table starts at 1",
			setupDb:      func(t *testing.T) *gorm.DB { return setupDbWithCodeInts(t) },
			expectedNext: 1,
		},
		{
			name:         "returns the highest code_int plus one",
			setupDb:      func(t *testing.T) *gorm.DB { return setupDbWithCodeInts(t, 3, 7, 5) },
			expectedNext: 8,
		},
		{
			name: "db error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDbWithCodeInts(t)
				db.Error = errDb
				return db
			},
			expectedNext: -1,
			expectedErr:  errDb,
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := NewRepository(tc.setupDb(t))
			got, err := repo.NextCodeInt(t.Context())
			assert.Equal(t, tc.expectedNext, got)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}

// setupDbWithCodeInts returns an in-memory database with one bookmark per given code_int.
func setupDbWithCodeInts(t *testing.T, codeInts ...int64) *gorm.DB {
	t.Helper()
	db := setupDb(t)
	assert.NoError(t, db.Where("1 = 1").Delete(&domain.Bookmark{}).Error)
	for i, n := range codeInts {
		assert.NoError(t, db.Create(&domain.Bookmark{
			UserID:  userA,
			CodeInt: n,
			Code:    string(rune('a' + i)),
			URL:     "https://example.com",
		}).Error)
	}
	return db
}
