package routes

import "github.com/gin-gonic/gin"

// Ping godoc
// @Summary      Ping Pong
// @Description  Ping Pong
// @Tags         v1
// @Produce      json
// @Failure      500  {object}  response.APIError "Possible codes: KNOX_IS_SEALED"
// @Router       /ping [get]
func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
