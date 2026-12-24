package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_UpdateBookmark(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name        string
		setupDb     func(t *testing.T) *gorm.DB
		input       *domain.Bookmark
		expected    *domain.Bookmark
		expectedErr error
	}{
		{
			name:     "update url and description",
			setupDb:  setupDb,
			input:    &domain.Bookmark{ID: bm1, UserID: userA, URL: "https://new.com", Description: "new"},
			expected: &domain.Bookmark{Code: "code1", URL: "https://new.com", Description: "new"},
		},
		{
			name:     "empty description clears it",
			setupDb:  setupDb,
			input:    &domain.Bookmark{ID: bm1, UserID: userA, URL: "https://one.com"},
			expected: &domain.Bookmark{Code: "code1", URL: "https://one.com", Description: ""},
		},
		{
			name:     "code is not updated",
			setupDb:  setupDb,
			input:    &domain.Bookmark{ID: bm1, UserID: userA, Code: "code2", URL: "https://new.com", Description: "new"},
			expected: &domain.Bookmark{Code: "code1", URL: "https://new.com", Description: "new"},
		},
		{
			name:        "not found",
			setupDb:     setupDb,
			input:       &domain.Bookmark{ID: "10000000-0000-0000-0000-0000000000ff", UserID: userA, URL: "https://new.com"},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name:        "bookmark owned by another user",
			setupDb:     setupDb,
			input:       &domain.Bookmark{ID: bmB, UserID: userA, URL: "https://new.com"},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "database error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDb(t)
				db.Error = errDb
				return db
			},
			input:       &domain.Bookmark{ID: bm1, UserID: userA, URL: "https://new.com"},
			expectedErr: errDb,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := tc.setupDb(t)
			repo := NewRepository(db)

			err := repo.UpdateBookmark(t.Context(), tc.input)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)

			var got domain.Bookmark
			assert.NoError(t, db.First(&got, "id = ?", tc.input.ID).Error)
			assert.Equal(t, tc.expected.Code, got.Code)
			assert.Equal(t, tc.expected.URL, got.URL)
			assert.Equal(t, tc.expected.Description, got.Description)
			assert.Equal(t, userA, got.UserID)
		})
	}
}
