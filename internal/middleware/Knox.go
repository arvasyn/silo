package middleware

import (
	"net/http"
	"strings"

	"github.com/arvasyn/silo/internal/api/response"
	"github.com/arvasyn/silo/internal/services/knox"
	"github.com/gin-gonic/gin"
)

func Knox() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.RequestURI, "/api/v1/knox") ||
			strings.HasPrefix(c.Request.RequestURI, "/swagger") {
			c.Next()
			return
		}

		if knox.IsSealed() {
			response.Error(c, http.StatusInternalServerError, response.ErrKnoxIsSealed)
			return
		}

		c.Next()
		return
	}
}
