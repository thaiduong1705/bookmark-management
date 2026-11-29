package user

import (
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// Login verifies the user's credentials and responds with an access token.
//
// @Summary      Log in
// @Description  Verify username and password, then return a JWT access token.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest            true  "Login payload"
// @Success      200      {object}  LoginResponse           "Access token"
// @Failure      400      {object}  response.ErrorResponse  "Invalid request"
// @Failure      401      {object}  response.ErrorResponse  "Wrong password"
// @Failure      404      {object}  response.ErrorResponse  "User not found"
// @Failure      500      {object}  response.ErrorResponse  "Internal server error"
// @Router       /v1/users/login [post]
func (h *handler) Login(c *gin.Context) {
	var loginRequest LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		log.Warn().Err(err).Msg("bind request failed")
		c.JSON(http.StatusBadRequest, response.ParseBindingError(err))
		return
	}
	token, err := h.svc.Login(c, loginRequest.Username, loginRequest.Password)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, response.NewErrorResponse("User not found", ""))
			return
		}
		if errors.Is(err, domain.ErrWrongPassword) {
			c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Wrong password", ""))
			return
		}
		log.Error().Err(err).Msg("login failed")
		c.JSON(http.StatusInternalServerError, response.InternalServerError)
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Message: response.NewMessage("Logged in successfully!"),
		Data:    token,
	})
}
