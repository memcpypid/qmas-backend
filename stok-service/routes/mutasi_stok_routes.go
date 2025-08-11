package routes

import (
	"stok-service/controller"

	"github.com/gin-gonic/gin"
)

func MutasiStok(router *gin.RouterGroup) {
	router.POST("/stok/mutasi-stok", controller.CreateMutasiStok)
	router.GET("/stok/mutasi-stok/keluar", controller.GetMutasiStokGudangKeluar)
	router.GET("/stok/mutasi-stok/masuk", controller.GetMutasiStokGudangMasuk)

	router.PUT("/stok/mutasi-stok/terima/:id", controller.TerimaMutasiStok)
	router.PUT("/stok/mutasi-stok/tolak/:id", controller.TolakMutasiStok)
	// 	router.DELETE("/mutasi-stok/:id", controller.DeleteMutasiStok)
}
