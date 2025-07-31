package routes

import (
	"produk-service/auth-service/proto"
	"produk-service/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(authClient proto.AuthServiceClient, router *gin.Engine) {
	static := router.Group("/")
	// static.Use(middleware.CacheControlMiddleware())
	static.Static("/uploads", "./uploads")
	produk := router.Group("/api")
	produk.Use(middleware.AuthMiddleware(authClient))
	produk.Use(gzip.Gzip(gzip.BestCompression))
	ProdukRoutes(produk)
}
