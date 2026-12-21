package url

import (
	"bookmark-management/internal/repository/bookmark"
	urlShortenRepo "bookmark-management/internal/repository/url"
	"github.com/thaiduong1705/common_pkgs/utils"
	"context"
)

// Service contains the URL shortening business logic.
type Service interface {
	GetUrl(ctx context.Context, code string) (string, error)
	CreateUrl(ctx context.Context, url string, expr int) (string, error)
}

type service struct {
	repo         urlShortenRepo.Repository
	repoBookmark bookmark.Repository
	strGenUtil   utils.StringGenerator
}

// NewService creates a Service.
func NewService(repo urlShortenRepo.Repository, repobookmark bookmark.Repository, strGenUtil utils.StringGenerator) Service {
	return &service{
		repo:         repo,
		strGenUtil:   strGenUtil,
		repoBookmark: repobookmark,
	}
}
