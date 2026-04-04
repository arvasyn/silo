package response

import (
	"net/http"

	"github.com/arvasyn/silo/api/model"
	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context) {
	c.JSON(http.StatusOK, model.SuccessResponse{Success: true})
	return
}
