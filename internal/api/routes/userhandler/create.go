package userhandler

import (
	"net/http"

	"github.com/arvasyn/silo/api/model"
	"github.com/arvasyn/silo/internal/api/response"
	"github.com/arvasyn/silo/internal/pkg/user"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// Create godoc
// @Summary      Create a user account
// @Description  Create a user account
// @Tags         v1 user
// @Produce      json
// @Success      200  {object}  ent.Account
// @Failure      400  {object}  response.APIError "Possible codes: USER_ALREADY_EXISTS"
// @Failure      500  {object}  response.APIError "Possible codes: KNOX_IS_SEALED, USER_CREATION_FAILED"
// @Router       /user/create [get]
func Create(c *gin.Context) {
	var create model.ActionAccountCreate

	if ok := response.Validate(c, &create, true); !ok {
		return
	}

	if user.Exists(c.Request.Context(), create.Email) {
		response.Error(c, http.StatusBadRequest, response.ErrUserAlreadyExists)
		return
	}

	user, err := user.Create(c.Request.Context(), create)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create user")
		response.Error(c, http.StatusInternalServerError, response.ErrUserCreationFailed)
		return
	}

	c.JSON(http.StatusOK, user)
}
