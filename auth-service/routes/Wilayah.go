package routes

import (
	"auth-service/controller"

	"github.com/gin-gonic/gin"
)

func WilayahRoutes(api *gin.RouterGroup) {
	api.GET("/wilayah", controller.GetAllWilayah)        // Get User by ID
	api.GET("/wilayah/:id", controller.GetWilayahByID)   // Get User by ID
	api.POST("/wilayah", controller.CreateWilayah)       // Create Wilayah Admin
	api.PUT("/wilayah/:id", controller.UpdateWilayah)    // Update Wilayah Admin
	api.DELETE("/wilayah/:id", controller.DeleteWilayah) // Delete Wilayah 	Admin
	api.POST("/wilayah/import", controller.ImportWilayah)

}
