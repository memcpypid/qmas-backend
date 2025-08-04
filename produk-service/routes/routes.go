package routes

import (
	"produk-service/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	static := router.Group("/")
	// static.Use(middleware.CacheControlMiddleware())
	static.Static("/uploads", "./uploads")
	produk := router.Group("/api")
	produk.Use(middleware.AuthMiddleware)
	produk.Use(gzip.Gzip(gzip.BestCompression))
	ProdukRoutes(produk)
}
