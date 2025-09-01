package routes

import (
	"produk-service/controller"

	"github.com/gin-gonic/gin"
)

func ProdukRoutes(router *gin.RouterGroup) {
	router.GET("/produk", controller.GetAllProduk)
	router.GET("/produk/penjualan", controller.GetProdukPenjualan)
	router.GET("/produk/:id", controller.GetProdukByID)
	router.POST("/produk", controller.CreateProduk)
	router.PUT("/produk/:id", controller.UpdateProduk)
	router.DELETE("/produk/:id", controller.DeleteProduk)
	router.DELETE("/produk/foto/:id", controller.DeleteFotoProduk)
}
