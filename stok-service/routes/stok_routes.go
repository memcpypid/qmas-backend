package routes

import (
	"stok-service/controller"

	"github.com/gin-gonic/gin"
)

func StokRoutes(router *gin.RouterGroup) {
	router.POST("/stok/stok-masuk", controller.CreateStokMasuk)
	router.POST("/stok/stok-keluar", controller.CreateStokKeluar)
	router.GET("/stok/gudang", controller.GetStokGudang)                             //mengambil Stok Pada Gudang Dengan Tanggal
	router.GET("/stok/produk/gudang", controller.GetAllStokProdukGudang)             //mengambil semua data stok pada gudang
	router.GET("/stok/produk/gudang/terbaru", controller.GetStokProdukGudangTerbaru) //mengambil semua data stok terbaru pada gudang
	router.GET("/stok/stok-masuk", controller.GetStokMasuk)
	router.GET("/stok/stok-keluar", controller.GetStokKeluar)
}
