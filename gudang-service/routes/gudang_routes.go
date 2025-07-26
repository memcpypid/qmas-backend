package routes

import (
	"gudang-service/controller"

	"github.com/gin-gonic/gin"
)

func GudangRoutes(r *gin.Engine) {
	g := r.Group("/gudang")
	{
		g.POST("/", controller.CreateGudang)
		g.GET("/", controller.GetAllGudang)
		g.GET("/:id", controller.GetGudangByID)
		g.PUT("/:id", controller.UpdateGudang)
		g.DELETE("/:id", controller.DeleteGudang)
	}
}
