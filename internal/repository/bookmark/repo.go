package bookmark

import (
	"bookmark-management/internal/domain"
	"context"

	"gorm.io/gorm"
)

// Repository stores and loads bookmarks.
type Repository interface {
	NextCodeInt(ctx context.Context) (int64, error)
	CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error)
	GetBookmarkByCode(ctx context.Context, code string) (*domain.Bookmark, error)
	GetBookmarks(ctx context.Context, userID string, filter domain.BookmarkFilter) ([]*domain.Bookmark, error)
	UpdateBookmark(ctx context.Context, b *domain.Bookmark) error
	DeleteBookmark(ctx context.Context, id, userID string) error
	GetBookmarkCount(ctx context.Context, userID string, filter domain.BookmarkFilter) (int, error)
}

type repository struct {
	gormDB *gorm.DB
}

// NewRepository creates a GORM-backed bookmark Repository.
func NewRepository(gormDB *gorm.DB) Repository {
	return &repository{
		gormDB: gormDB,
	}
}
