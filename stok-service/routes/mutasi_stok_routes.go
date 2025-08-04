package routes

import (
	"stok-service/controller"

	"github.com/gin-gonic/gin"
)

func MutasiStok(router *gin.RouterGroup) {
	router.POST("/stok/mutasi-stok", controller.CreateMutasiStok)
	// 	router.GET("/mutasi-stok", controller.GetAllMutasiStok)
	// 	router.GET("/mutasi-stok/:id", controller.GetMutasiStokByID)
	// 	router.DELETE("/mutasi-stok/:id", controller.DeleteMutasiStok)

	// router.PUT("/mutasi/:id/terima/:user_id", controller.TerimaMutasiStok)
	// router.PUT("/mutasi/:id/tolak/:user_id", controller.TolakMutasiStok)
}
