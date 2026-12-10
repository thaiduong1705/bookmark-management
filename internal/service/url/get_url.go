package url

import (
	"bookmark-management/internal/domain"
	"context"
	"fmt"
	"strings"
)

// GetUrl returns the original URL for the given code.
func (svc *service) GetUrl(ctx context.Context, code string) (string, error) {
	if strings.HasPrefix(code, domain.BookmarkCodePrefix) {
		b, err := svc.repoBookmark.GetBookmarkByCode(ctx, code)
		if err != nil {
			return "", fmt.Errorf("get bookmark url: %w", err)
		}
		return b.URL, nil
	}

	url, err := svc.repo.GetUrl(ctx, code)
	if err != nil {
		return "", fmt.Errorf("get url: %w", err)
	}
	return url, nil
}
