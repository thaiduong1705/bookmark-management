package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dberr"
	"context"

	"gorm.io/gorm"
)

// UpdateUserById updates the non-zero fields of the user identified by user.ID.
func (r *repository) UpdateUserById(ctx context.Context, user *domain.User) error {
	res := r.db.WithContext(ctx).Where("id = ?", user.ID).Omit("id").Updates(user)
	if res.Error != nil {
		return dberr.Translate(res.Error, uniqueConstraints)
	}
	if res.RowsAffected == 0 {
		return dberr.Translate(gorm.ErrRecordNotFound, nil)
	}

	return nil
}
