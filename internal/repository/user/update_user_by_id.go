package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"

	"gorm.io/gorm"
)

// UpdateUserById overwrites the email and display name of the user identified by user.ID,
// including with empty values.
func (r *repository) UpdateUserById(ctx context.Context, user *domain.User) error {
	res := r.db.WithContext(ctx).Where("id = ?", user.ID).Select("email", "display_name").Updates(user)
	if res.Error != nil {
		return dbutil.Translate(res.Error, uniqueConstraints)
	}
	if res.RowsAffected == 0 {
		return dbutil.Translate(gorm.ErrRecordNotFound, nil)
	}

	return nil
}
