package routes

import (
	"stok-service/controller"

	"github.com/gin-gonic/gin"
)

func LogStokRoutes(router *gin.RouterGroup) {
	router.GET("/log-stok", controller.GetAllLogStok)
	router.POST("/log-stok", controller.CreateLogStok)
}
