package routes

import "github.com/gin-gonic/gin"

// Ping godoc
// @Summary      Ping Pong
// @Description  Ping Pong
// @Tags         v1
// @Produce      json
// @Router       /ping [get]
func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
