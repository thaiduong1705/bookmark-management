package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// GetBookmarks returns a page of the authenticated user's bookmarks.
//
// @Summary      List bookmarks
// @Description  List the bookmarks owned by the user identified by the access token, paginated and sorted.
// @Tags         bookmarks
// @Produce      json
// @Security     BearerAuth
// @Param        page        query     int                     false  "Page number, starting at 1"                 minimum(1)
// @Param        limit       query     int                     false  "Items per page (default 20)"                minimum(1)  maximum(100)
// @Param        sort_by     query     string                  false  "Sort column (default created_at)"           Enums(created_at, updated_at, code, url)
// @Param        sort_order  query     string                  false  "Sort direction (default desc)"              Enums(asc, desc)
// @Success      200         {object}  GetBookmarksResponse    "Page of bookmarks"
// @Failure      400         {object}  response.ErrorResponse  "Invalid request"
// @Failure      401         {object}  response.ErrorResponse  "Unauthorized"
// @Failure      500         {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/bookmarks [get]
func (h *handler) GetBookmarks(c *gin.Context) {
	userID := c.GetString(jwt.UserIDKey)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
		return
	}

	var req GetBookmarksRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Warn().Err(err).Msg("bind query failed")
		c.JSON(http.StatusBadRequest, response.ParseBindingError(err))
		return
	}

	filter := domain.BookmarkFilter{
		Page:      req.Page,
		Limit:     req.Limit,
		SortBy:    req.SortBy,
		SortOrder: req.SortOrder,
	}

	filter.Normalized(domain.BookmarkSortCreatedAt)

	bookmarks, total, err := h.svc.GetBookmarks(c, userID, filter)
	if err != nil {
		log.Error().Err(err).Msg("get bookmarks failed")
		c.JSON(http.StatusInternalServerError, response.InternalServerError)
		return
	}

	data := make([]BookmarkData, 0, len(bookmarks))
	for _, b := range bookmarks {
		data = append(data, toBookmarkData(b))
	}

	limit := filter.EffectiveLimit()

	c.JSON(http.StatusOK, GetBookmarksResponse{
		Data: data,
		Pagination: PaginationData{
			Page:  max(req.Page, 1),
			Limit: limit,
			Total: total,
		},
	})
}
