package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// GetMyInfo responds with the profile of the authenticated user.
//
// @Summary      Get my info
// @Description  Return the profile of the user identified by the access token.
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  MyInfoResponse          "My info"
// @Failure      401  {object}  response.ErrorResponse  "Unauthorized"
// @Failure      500  {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/self/info [get]
func (h *handler) GetMyInfo(c *gin.Context) {
	userId := c.GetString(domain.UserIDKey)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
		return
	}

	user, err := h.svc.GetMyInfo(c, userId)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
			return
		default:
			log.Error().Err(err).Str("userId", userId).Msg("get user info failed")
			c.JSON(http.StatusInternalServerError, response.InternalServerError)
		}
		return
	}

	c.JSON(http.StatusOK, MyInfoResponse{
		Message: response.NewMessage(""),
		Data: RegisterData{
			ID:          user.ID,
			Username:    user.Username,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			CreatedAt:   user.CreatedAt.Format("02-01-2006 15:04:05"),
			UpdatedAt:   user.UpdatedAt.Format("02-01-2006 15:04:05"),
		},
	})
}
