package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/pkg/sqldb"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRepository_GetUserByUsername(t *testing.T) {
	dbErr := errors.New("db error")
	t.Parallel()
	testcases := []struct {
		name        string
		username    string
		setupMockDb func(t *testing.T) *gorm.DB
		expectedErr error
	}{
		{
			name:     "success",
			username: "user-1",
			setupMockDb: func(t *testing.T) *gorm.DB {
				mockDb := sqldb.InitMockDatabase(t)
				mockDb.AutoMigrate(&domain.User{})
				mockDb.Create(&domain.User{
					Username:    "user-1",
					Email:       "email@gmail.com",
					Password:    "password",
					DisplayName: "Display Name",
				})
				return mockDb
			},
		},
		{
			name:     "not found",
			username: "1a",
			setupMockDb: func(t *testing.T) *gorm.DB {
				mockDb := sqldb.InitMockDatabase(t)
				mockDb.AutoMigrate(&domain.User{})
				mockDb.Create(&domain.User{
					Username:    "user-2",
					Email:       "email@gmail.com",
					Password:    "password",
					DisplayName: "Display Name",
				})
				return mockDb
			},
			expectedErr: domain.ErrNotFound,
		},
		{
			name:     "database error",
			username: "1a",
			setupMockDb: func(t *testing.T) *gorm.DB {
				mockDb := sqldb.InitMockDatabase(t)
				mockDb.AutoMigrate(&domain.User{})
				mockDb.Error = dbErr
				return mockDb
			},
			expectedErr: dbErr,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockDb := tc.setupMockDb(t)
			repo := NewRepository(mockDb)

			user, err := repo.GetUserByUsername(t.Context(), tc.username)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, user)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.username, user.Username)
		})
	}
}
