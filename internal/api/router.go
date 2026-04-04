package api

import (
	"github.com/arvasyn/silo/internal/api/routes"
	"github.com/arvasyn/silo/internal/api/routes/knoxhandler"
	"github.com/arvasyn/silo/internal/api/routes/userhandler"
	"github.com/gin-gonic/gin"
)

func Route(c *gin.Engine) {
	v1 := c.Group("/api/v1")
	{
		v1.GET("/ping", routes.Ping)
	}

	knoxRoute := v1.Group("/knox")
	{
		knoxRoute.GET("/status", knoxhandler.Status)
		knoxRoute.POST("/unseal", knoxhandler.Unseal)
		knoxRoute.POST("/seal", knoxhandler.Seal)
	}

	userRoute := v1.Group("/user")
	{
		userRoute.POST("/create", userhandler.Create)
	}
}
