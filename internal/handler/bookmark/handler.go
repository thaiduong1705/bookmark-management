package bookmark

import (
	service "bookmark-management/internal/service/bookmark"

	"github.com/gin-gonic/gin"
)

// Handler serves the bookmark endpoints.
type Handler interface {
	CreateBookmark(c *gin.Context)
	GetBookmarks(c *gin.Context)
	UpdateBookmark(c *gin.Context)
	DeleteBookmark(c *gin.Context)
}

type handler struct {
	svc service.Service
}

// NewHandler creates a bookmark Handler.
func NewHandler(svc service.Service) Handler {
	return &handler{svc: svc}
}
