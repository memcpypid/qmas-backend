package routes

import (
	"stok-service/controller"

	"github.com/gin-gonic/gin"
)

func StokRoutes(router *gin.RouterGroup) {
	router.GET("/stok", controller.GetAllLogStok)
	router.GET("/stok/:id", controller.GetStokByID)
	router.POST("/stok", controller.CreateStok)
	router.PUT("/stok/:id", controller.UpdateStok)
	router.DELETE("/stok/:id", controller.DeleteStok)
}
