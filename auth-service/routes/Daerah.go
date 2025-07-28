package routes

import (
	"auth-service/controller"

	"github.com/gin-gonic/gin"
)

func DaerahRoutes(api *gin.RouterGroup) {
	api.GET("/daerah", controller.GetAllDaerah)                     // Get Daerah by ID
	api.GET("/daerah/wilayah/:id", controller.GetDaerahByIDWilayah) // Get Daerah by ID
	api.GET("/daerah/:id", controller.GetDaerahByID)                // Get Daerah by ID
	api.POST("/daerah", controller.CreateDaerah)                    // Create Daerah  Admin
	api.PUT("/daerah/:id", controller.UpdateDaerah)                 // Update Daerah Admin
	api.DELETE("/daerah/:id", controller.DeleteDaerah)              // Delete Daerah Admin
}
