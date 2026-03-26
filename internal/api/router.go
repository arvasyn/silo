package api

import (
	"github.com/arvasyn/silo/internal/api/routes"
	"github.com/arvasyn/silo/internal/api/routes/knox"
	"github.com/gin-gonic/gin"
)

func Route(c *gin.Engine) {
	v1 := c.Group("/api/v1")
	{
		v1.GET("/ping", routes.Ping)
	}

	knoxRoute := v1.Group("/knox")
	{
		knoxRoute.GET("/status", knox.Status)
		knoxRoute.POST("/unseal", knox.Unseal)
	}
}
