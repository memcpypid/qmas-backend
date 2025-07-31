package routes

import (
	"berita-service/auth-service/proto"
	"berita-service/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(authClient proto.AuthServiceClient, router *gin.Engine) {
	static := router.Group("/")
	// static.Use(middleware.CacheControlMiddleware())
	static.Static("/uploads", "./uploads")
	berita := router.Group("/api")
	berita.Use(middleware.AuthMiddleware(authClient))
	berita.Use(gzip.Gzip(gzip.BestCompression))
	BeritaRoutes(berita)
}
