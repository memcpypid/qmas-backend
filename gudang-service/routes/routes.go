package routes

import (
	"gudang-service/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	gudang := router.Group("/api")
	gudang.Use(gzip.Gzip(gzip.BestCompression))
	gudang.Use(middleware.AuthMiddleware)
	GudangRoutes(gudang)
}
