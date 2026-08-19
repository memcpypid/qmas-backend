package route

import (
	"berita-service/internal/delivery/http/handler"
	"berita-service/internal/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, beritaHandler *handler.BeritaHandler) {
	router.Static("/uploads", "./uploads")

	// Public routes (no auth)
	public := router.Group("/api")
	public.GET("/berita-content", beritaHandler.GetAllBeritaQuery)
	public.GET("/berita-content/:slug", beritaHandler.GetDetailBeritaBySlug)

	// Protected routes
	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware)
	api.Use(gzip.Gzip(gzip.BestCompression))

	api.GET("/berita", beritaHandler.GetAllBerita)
	api.GET("/berita/:id", beritaHandler.GetBeritaByID)
	api.POST("/berita", beritaHandler.CreateBerita)
	api.PUT("/berita/:id", beritaHandler.UpdateBerita)
	api.DELETE("/berita/:id", beritaHandler.DeleteBerita)
	api.DELETE("/berita-media/:berita_id/media/:media_id", beritaHandler.DeleteMediaBerita)
}
