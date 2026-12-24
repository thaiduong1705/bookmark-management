package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"bookmark-management/internal/domain"
	"github.com/thaiduong1705/common_pkgs/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// UpdateBookmark overwrites the url and description of a bookmark owned by the authenticated user.
//
// @Summary      Update bookmark
// @Description  Update the url and description of a bookmark. Both fields are overwritten: url is required, an empty description clears it.
// @Tags         bookmarks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                  true  "Bookmark ID"
// @Param        request  body      UpdateBookmarkRequest   true  "Update payload"
// @Success      200      {object}  response.Message        "Bookmark updated"
// @Failure      400      {object}  response.ErrorResponse  "Invalid request"
// @Failure      401      {object}  response.ErrorResponse  "Unauthorized"
// @Failure      404      {object}  response.ErrorResponse  "Bookmark not found"
// @Failure      500      {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/bookmarks/{id} [put]
func (h *handler) UpdateBookmark(c *gin.Context) {
	userID := c.GetString(jwt.UserIDKey)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "invalid bookmark id"))
		return
	}

	var req UpdateBookmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Warn().Err(err).Msg("bind request failed")
		c.JSON(http.StatusBadRequest, response.ParseBindingError(err))
		return
	}

	if err := h.svc.UpdateBookmark(c, &domain.Bookmark{
		ID:          id,
		UserID:      userID,
		URL:         req.URL,
		Description: req.Description,
	}); err != nil {
		switch {
		case errors.Is(err, dbutil.ErrNotFound):
			c.JSON(http.StatusNotFound, response.NewErrorResponse("Bookmark not found", ""))
		case errors.Is(err, dbutil.ErrInvalidInput):
			log.Error().Err(err).Msg("update bookmark failed")
			c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "invalid bookmark data"))
		default:
			log.Error().Err(err).Msg("update bookmark failed")
			c.JSON(http.StatusInternalServerError, response.InternalServerError)
		}
		return
	}

	c.JSON(http.StatusOK, response.NewMessage("Success"))
}
