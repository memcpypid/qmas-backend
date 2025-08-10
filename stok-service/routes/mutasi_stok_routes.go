package routes

import (
	"stok-service/controller"

	"github.com/gin-gonic/gin"
)

func MutasiStok(router *gin.RouterGroup) {
	router.POST("/stok/mutasi-stok", controller.CreateMutasiStok)
	router.GET("/stok/mutasi-stok", controller.GetMutasiStokGudang)
	router.GET("/stok/mutasi-stok/tujuan", controller.GetMutasiStokGudangTujuan)
	// 	router.DELETE("/mutasi-stok/:id", controller.DeleteMutasiStok)

	// router.PUT("/mutasi/:id/terima/:user_id", controller.TerimaMutasiStok)
	// router.PUT("/mutasi/:id/tolak/:user_id", controller.TolakMutasiStok)
}
