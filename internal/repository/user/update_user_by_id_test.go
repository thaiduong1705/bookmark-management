package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/pkg/sqldb"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

var dbErr = errors.New("db error")

func TestRepository_UpdateUserById(t *testing.T) {
	t.Parallel()
	setupUsers := func(t *testing.T) *gorm.DB {
		mockDb := sqldb.InitMockDatabase(t)
		assert.NoError(t, mockDb.AutoMigrate(&domain.User{}))
		assert.NoError(t, mockDb.Create(&[]domain.User{
			{
				ID:          "1a",
				Username:    "username",
				Email:       "email@gmail.com",
				Password:    "password",
				DisplayName: "Display Name",
			},
			{
				ID:          "2b",
				Username:    "other_username",
				Email:       "other@gmail.com",
				Password:    "password",
				DisplayName: "Other Name",
			},
		}).Error)
		return mockDb
	}

	testcases := []struct {
		name         string
		updateUser   *domain.User
		setupMockDb  func(t *testing.T) *gorm.DB
		expectedUser *domain.User
		expectedErr  error
	}{
		{
			name: "success",
			updateUser: &domain.User{
				ID:          "1a",
				Email:       "new@gmail.com",
				DisplayName: "New Name",
			},
			setupMockDb: setupUsers,
			expectedUser: &domain.User{
				Username:    "username",
				Email:       "new@gmail.com",
				Password:    "password",
				DisplayName: "New Name",
			},
		},
		{
			name: "empty display name clears it",
			updateUser: &domain.User{
				ID:    "1a",
				Email: "email@gmail.com",
			},
			setupMockDb: setupUsers,
			expectedUser: &domain.User{
				Username:    "username",
				Email:       "email@gmail.com",
				Password:    "password",
				DisplayName: "",
			},
		},
		{
			name: "username and password are not updated",
			updateUser: &domain.User{
				ID:          "1a",
				Username:    "hacked",
				Password:    "hacked",
				Email:       "new@gmail.com",
				DisplayName: "New Name",
			},
			setupMockDb: setupUsers,
			expectedUser: &domain.User{
				Username:    "username",
				Email:       "new@gmail.com",
				Password:    "password",
				DisplayName: "New Name",
			},
		},
		{
			name: "not found",
			updateUser: &domain.User{
				ID:          "3c",
				Email:       "new@gmail.com",
				DisplayName: "New Name",
			},
			setupMockDb: setupUsers,
			expectedErr: domain.ErrNotFound,
		},
		{
			name: "email already exists",
			updateUser: &domain.User{
				ID:    "1a",
				Email: "other@gmail.com",
			},
			setupMockDb: setupUsers,
			expectedErr: domain.ErrAlreadyExists,
		},
		{
			name: "database error",
			updateUser: &domain.User{
				ID:          "1a",
				DisplayName: "New Name",
			},
			setupMockDb: func(t *testing.T) *gorm.DB {
				mockDb := setupUsers(t)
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

			err := repo.UpdateUserById(t.Context(), tc.updateUser)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)

			var got domain.User
			assert.NoError(t, mockDb.WithContext(t.Context()).Where("id = ?", tc.updateUser.ID).First(&got).Error)
			assert.Equal(t, tc.expectedUser.Username, got.Username)
			assert.Equal(t, tc.expectedUser.Email, got.Email)
			assert.Equal(t, tc.expectedUser.Password, got.Password)
			assert.Equal(t, tc.expectedUser.DisplayName, got.DisplayName)
		})
	}
}
