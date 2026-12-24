package bookmark

import (
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"github.com/thaiduong1705/common_pkgs/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// DeleteBookmark deletes a bookmark owned by the authenticated user.
//
// @Summary      Delete bookmark
// @Description  Delete a bookmark owned by the user identified by the access token.
// @Tags         bookmarks
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string                  true  "Bookmark ID"
// @Success      200  {object}  response.Message        "Bookmark deleted"
// @Failure      400  {object}  response.ErrorResponse  "Invalid request"
// @Failure      401  {object}  response.ErrorResponse  "Unauthorized"
// @Failure      404  {object}  response.ErrorResponse  "Bookmark not found"
// @Failure      500  {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/bookmarks/{id} [delete]
func (h *handler) DeleteBookmark(c *gin.Context) {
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

	if err := h.svc.DeleteBookmark(c, id, userID); err != nil {
		if errors.Is(err, dbutil.ErrNotFound) {
			c.JSON(http.StatusNotFound, response.NewErrorResponse("Bookmark not found", ""))
			return
		}
		log.Error().Err(err).Msg("delete bookmark failed")
		c.JSON(http.StatusInternalServerError, response.InternalServerError)
		return
	}

	c.JSON(http.StatusOK, response.NewMessage("Success"))
}
