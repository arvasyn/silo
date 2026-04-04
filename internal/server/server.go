package server

import (
	"fmt"
	"log"
	"os"

	_ "github.com/arvasyn/silo/internal/ent/runtime"
	"github.com/arvasyn/silo/internal/services/redis"

	"github.com/arvasyn/silo/internal/api"
	"github.com/arvasyn/silo/internal/ent"
	"github.com/arvasyn/silo/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"

	"github.com/arvasyn/silo/docs"
)

// @contact.name   Arvasyn Support
// @contact.url    https://github.com/arvasyn/silo/issues
// @contact.email  hello@arvasyn.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

func Serve() {
	SetupLogger()

	err := ent.Connect()
	if err != nil {
		log.Fatal(err)
		return
	}

	err = redis.Connect()
	if err != nil {
		log.Fatal(err)
		return
	}

	r := gin.Default()
	r.Use(middleware.Knox())

	api.Route(r)

	docs.SwaggerInfo.Title = "Silo"
	docs.SwaggerInfo.Description = "Silo is a user account and authentication service for authenticating users for Arvasyn services."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api/v1"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf("%s:%s", host, port)

	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
