package route

import (
	"statistik-service/internal/delivery/http/handler"
	"statistik-service/internal/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, h *handler.StatistikHandler) {
	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware)
	api.Use(gzip.Gzip(gzip.BestCompression))

	api.GET("/statistik/harian", h.GetHarian)
	api.GET("/statistik/bulanan", h.GetBulanan)
	api.GET("/statistik/low-stock", h.GetLowStockAlert)
}
