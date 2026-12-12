package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// UpdateMyInfo updates the email and display name of the authenticated user.
//
// @Summary      Update my info
// @Description  Update the profile of the user identified by the access token. Both fields are overwritten: email is required, an empty display_name clears it.
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      UpdateMyInfoRequest     true  "Update payload"
// @Success      200      {object}  response.Message        "User updated"
// @Failure      400      {object}  response.ErrorResponse  "Invalid request"
// @Failure      401      {object}  response.ErrorResponse  "Unauthorized"
// @Failure      404      {object}  response.ErrorResponse  "My info not found"
// @Failure      409      {object}  response.ErrorResponse  "User already exists"
// @Failure      500      {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/self/info [put]
func (h *handler) UpdateMyInfo(c *gin.Context) {
	userId := c.GetString(domain.UserIDKey)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", ""))
		return
	}

	var req UpdateMyInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ParseBindingError(err))
		return
	}
	if err := h.svc.UpdateMyInfo(c, &domain.User{
		ID:          userId,
		DisplayName: req.DisplayName,
		Email:       req.Email,
	}); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			c.JSON(http.StatusNotFound, response.NewErrorResponse("My info not found", ""))
		case errors.Is(err, domain.ErrAlreadyExists):
			detail := ""
			if dupErr, ok := errors.AsType[*domain.DuplicateError](err); ok {
				detail = dupErr.Error()
			}
			c.JSON(http.StatusConflict, response.NewErrorResponse("User already exists", detail))
		case errors.Is(err, domain.ErrInvalidInput):
			log.Error().Err(err).Msg("update my info failed")
			c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "invalid user data"))
		default:
			log.Error().Err(err).Msg("update my info failed")
			c.JSON(http.StatusInternalServerError, response.InternalServerError)
		}
		return
	}

	c.JSON(http.StatusOK, response.NewMessage("Edit current user successfully!"))
}
