package bookmark

import (
	"bookmark-management/internal/domain"
	bookmarkRepository "bookmark-management/internal/repository/bookmark"
	"github.com/thaiduong1705/common_pkgs/utils"
	"context"
)

// Service contains the bookmark business logic.
type Service interface {
	CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error)
	GetBookmarkByCode(ctx context.Context, code string) (*domain.Bookmark, error)
	GetBookmarks(ctx context.Context, userID string, filter domain.BookmarkFilter) ([]*domain.Bookmark, int, error)
	UpdateBookmark(ctx context.Context, b *domain.Bookmark) error
	DeleteBookmark(ctx context.Context, id, userID string) error
}

type service struct {
	repo       bookmarkRepository.Repository
	strGenUtil utils.StringGenerator
}

// NewService creates a bookmark Service.
func NewService(repo bookmarkRepository.Repository, strGenUtil utils.StringGenerator) Service {
	return &service{
		repo:       repo,
		strGenUtil: strGenUtil,
	}
}
