package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
)

// CreateBookmark stores b under a short code: domain.BookmarkCodePrefix followed by the base62 encoding of a sequence number.
func (s *service) CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error) {
	codeInt, err := s.repo.NextCodeInt(ctx)
	if err != nil {
		return nil, fmt.Errorf("next code int: %w", err)
	}
	b.CodeInt = codeInt
	b.Code = domain.BookmarkCodePrefix + s.strGenUtil.EncodeBase62(uint64(codeInt))
	created, err := s.repo.CreateBookmark(ctx, b)
	if err != nil {
		return nil, fmt.Errorf("create bookmark: %w", err)
	}

	return created, nil
}
