package routes

import (
	"produk-service/auth-service/proto"
	"produk-service/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(authClient proto.AuthServiceClient, router *gin.Engine) {
	static := router.Group("/")
	static.Static("/uploads", "./uploads")
	gudang := router.Group("/api")
	gudang.Use(middleware.AuthMiddleware(authClient))
	ProdukRoutes(gudang)
}
