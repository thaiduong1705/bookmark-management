package bookmark

import (
	"bookmark-management/internal/domain"
	"errors"
	"net/http"

	"github.com/thaiduong1705/common_pkgs/dbutil"
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/response"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// CreateBookmark creates a bookmark with a generated short code for the authenticated user.
//
// @Summary      Create bookmark
// @Description  Shorten a URL into a bookmark owned by the user identified by the access token.
// @Tags         bookmarks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateBookmarkRequest   true  "Create payload"
// @Success      201      {object}  BookmarkResponse        "Created bookmark"
// @Failure      400      {object}  response.ErrorResponse  "Invalid request"
// @Failure      401      {object}  response.ErrorResponse  "Unauthorized"
// @Failure      500      {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/bookmarks [post]
func (h *handler) CreateBookmark(c *gin.Context) {
	userID := c.GetString(jwt.UserIDKey)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
		return
	}

	var req CreateBookmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Warn().Err(err).Msg("bind request failed")
		c.JSON(http.StatusBadRequest, response.ParseBindingError(err))
		return
	}

	bookmark, err := h.svc.CreateBookmark(c, &domain.Bookmark{
		UserID:      userID,
		URL:         req.URL,
		Description: req.Description,
	})
	if err != nil {
		if errors.Is(err, dbutil.ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "invalid bookmark data"))
			return
		}
		log.Error().Err(err).Msg("create bookmark failed")
		c.JSON(http.StatusInternalServerError, response.InternalServerError)
		return
	}

	c.JSON(http.StatusCreated, BookmarkResponse{
		Message: response.NewMessage("Create a bookmark successfully!"),
		Data:    toBookmarkData(bookmark),
	})
}
