package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
)

// CreateBookmarkRequest is the request body for creating a bookmark.
type CreateBookmarkRequest struct {
	URL         string `json:"url" binding:"required,http_url"`
	Description string `json:"description"`
}

// UpdateBookmarkRequest is the request body for updating a bookmark; both fields are overwritten.
type UpdateBookmarkRequest struct {
	URL         string `json:"url" binding:"required,http_url"`
	Description string `json:"description"`
}

// BookmarkData holds the public details of a bookmark.
type BookmarkData struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	URL         string `json:"url"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// BookmarkResponse is the body returned for a single bookmark.
type BookmarkResponse struct {
	response.Message
	Data BookmarkData `json:"data"`
}

// GetBookmarksRequest holds the query parameters for listing bookmarks; omitted ones use the defaults.
type GetBookmarksRequest struct {
	Page      int    `form:"page" binding:"omitempty,min=1"`
	Limit     int    `form:"limit" binding:"omitempty,min=1,max=100"`
	SortBy    string `form:"sort_by" binding:"omitempty,oneof=created_at updated_at code url"`
	SortOrder string `form:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// PaginationData describes the page returned in a list response.
type PaginationData struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// GetBookmarksResponse is the body returned for a page of bookmarks.
type GetBookmarksResponse struct {
	Data       []BookmarkData `json:"data"`
	Pagination PaginationData `json:"pagination"`
}

// toBookmarkData converts a bookmark to its response form.
func toBookmarkData(b *domain.Bookmark) BookmarkData {
	return BookmarkData{
		ID:          b.ID,
		Code:        b.Code,
		URL:         b.URL,
		Description: b.Description,
		CreatedAt:   b.CreatedAt.Format("02-01-2006 15:04:05"),
		UpdatedAt:   b.UpdatedAt.Format("02-01-2006 15:04:05"),
	}
}
