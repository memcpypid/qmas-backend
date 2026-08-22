package route

import (
	"cart-service/internal/delivery/http/handler"
	"cart-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, keranjangHandler *handler.KeranjangHandler) {
	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware)

	api.GET("/keranjang", keranjangHandler.GetKeranjang)
	api.GET("/keranjang/all", keranjangHandler.GetAllKeranjang)
	api.GET("/keranjang/count", keranjangHandler.GetKeranjangCount)
	api.POST("/keranjang/item", keranjangHandler.AddItem)
	api.PUT("/keranjang/item/:id", keranjangHandler.UpdateItem)
	api.DELETE("/keranjang/item/:id", keranjangHandler.RemoveItem)
	api.DELETE("/keranjang/clear", keranjangHandler.ClearKeranjang)
}
