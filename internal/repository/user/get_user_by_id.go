package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"
)

// GetUserById returns the user with the given ID.
func (r *repository) GetUserById(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		return nil, dbutil.Translate(err, nil)
	}
	return &user, nil
}
