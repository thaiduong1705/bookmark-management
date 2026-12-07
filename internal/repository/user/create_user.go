package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/repository/dbutil"
	"context"
)

// CreateUser inserts the user into the database, translating DB errors to domain errors
// (domain.ErrAlreadyExists, domain.ErrInvalidInput).
func (r *repository) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, dbutil.Translate(err, uniqueConstraints)
	}
	return user, nil
}
