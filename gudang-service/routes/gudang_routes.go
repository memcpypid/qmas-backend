package routes

import (
	"gudang-service/controller"

	"github.com/gin-gonic/gin"
)

func GudangRoutes(router *gin.RouterGroup) {

	router.POST("/gudang", controller.CreateGudang)
	router.GET("/gudang/_admin", controller.GetAllGudang)
	router.GET("/gudang/mutasi", controller.GetGudangMutasi)
	router.GET("/gudang/:id", controller.GetGudangByID)
	router.GET("/gudang/auth/_user-auth", controller.GetGudangByUserID)
	router.PUT("/gudang/:id", controller.UpdateGudang)
	router.DELETE("/gudang/:id", controller.DeleteGudang)

}
