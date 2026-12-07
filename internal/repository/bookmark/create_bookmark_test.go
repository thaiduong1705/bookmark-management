package bookmark

import (
	"bookmark-management/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_CreateBookmark(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name        string
		setupDb     func(t *testing.T) *gorm.DB
		input       *domain.Bookmark
		expectedErr error
	}{
		{
			name:    "success",
			setupDb: setupDb,
			input:   &domain.Bookmark{UserID: userA, Code: "new", URL: "https://new.com", Description: "new"},
		},
		{
			name:        "code already exists",
			setupDb:     setupDb,
			input:       &domain.Bookmark{UserID: userA, Code: "code1", URL: "https://new.com"},
			expectedErr: domain.ErrAlreadyExists,
		},
		{
			name:        "user does not exist",
			setupDb:     setupDb,
			input:       &domain.Bookmark{UserID: "00000000-0000-0000-0000-0000000000ff", Code: "new", URL: "https://new.com"},
			expectedErr: domain.ErrForeignKeyViolated,
		},
		{
			name: "database error",
			setupDb: func(t *testing.T) *gorm.DB {
				db := setupDb(t)
				db.Error = errDb
				return db
			},
			input:       &domain.Bookmark{UserID: userA, Code: "new", URL: "https://new.com"},
			expectedErr: errDb,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := tc.setupDb(t)
			repo := NewRepository(db)

			got, err := repo.CreateBookmark(t.Context(), tc.input)
			switch {
			case tc.expectedErr != nil:
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, got)
			default:
				assert.NoError(t, err)
				assert.NotEmpty(t, got.ID)

				var saved domain.Bookmark
				assert.NoError(t, db.First(&saved, "id = ?", got.ID).Error)
				assert.Equal(t, tc.input.Code, saved.Code)
				assert.Equal(t, tc.input.URL, saved.URL)
				assert.Equal(t, tc.input.UserID, saved.UserID)
			}
		})
	}
}
