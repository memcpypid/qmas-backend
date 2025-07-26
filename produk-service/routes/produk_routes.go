package routes

import (
	"produk-service/controller"

	"github.com/gin-gonic/gin"
)

func ProdukRoutes(r *gin.Engine) {
	produk := r.Group("/produk")
	{
		produk.GET("/", controller.GetAllProduk)
		produk.GET("/:id", controller.GetProdukByID)
		produk.POST("/", controller.CreateProduk)
		produk.PUT("/:id", controller.UpdateProduk)
		produk.DELETE("/:id", controller.DeleteProduk)
	}
}
