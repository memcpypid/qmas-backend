package routes

import (
	"berita-service/controller"
	"berita-service/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	static := router.Group("/")
	static.Static("/uploads", "./uploads")
	berita := router.Group("/api")
	berita.GET("/berita-content", controller.GetAllBeritaQuery)
	berita.GET("/berita-content/:slug", controller.GetDetailBeritaBySlug)
	berita.Use(middleware.AuthMiddleware)
	berita.Use(gzip.Gzip(gzip.BestCompression))
	BeritaRoutes(berita)
}
