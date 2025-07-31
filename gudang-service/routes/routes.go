package routes

import (
	"gudang-service/auth-service/proto"
	"gudang-service/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(authClient proto.AuthServiceClient, router *gin.Engine) {
	gudang := router.Group("/api")
	gudang.Use(gzip.Gzip(gzip.BestCompression))
	gudang.Use(middleware.AuthMiddleware(authClient))
	GudangRoutes(gudang)
}
