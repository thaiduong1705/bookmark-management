package bookmark

import (
	"bookmark-management/internal/domain"
	"context"
	"errors"
	"fmt"
)

// CreateBookmark stores b under a random short code, retrying with a new code when it is taken.
func (s *service) CreateBookmark(ctx context.Context, b *domain.Bookmark) (*domain.Bookmark, error) {
	code, err := s.strGenUtil.Generate(domain.RandomLength)
	if err != nil {
		return nil, fmt.Errorf("generate code: %w", err)
	}
	b.Code = code
	created, err := s.repo.CreateBookmark(ctx, b)
	if errors.Is(err, domain.ErrAlreadyExists) {
		// try again
		return s.CreateBookmark(ctx, b)
	} else if err != nil {
		return nil, fmt.Errorf("create bookmark: %w", err)
	}

	return created, nil
}
