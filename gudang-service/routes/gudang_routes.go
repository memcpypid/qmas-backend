package routes

import (
	"gudang-service/controller"

	"github.com/gin-gonic/gin"
)

func GudangRoutes(router *gin.RouterGroup) {

	router.POST("/gudang", controller.CreateGudang)
	router.GET("/gudang", controller.GetAllGudang)
	router.GET("/gudang/:id", controller.GetGudangByID)
	router.PUT("/gudang/:id", controller.UpdateGudang)
	router.DELETE("/gudang/:id", controller.DeleteGudang)

}
