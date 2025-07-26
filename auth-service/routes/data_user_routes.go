package routes

import (
	"auth-service/controller"

	"github.com/gin-gonic/gin"
)

func DataUserRoutes(r *gin.RouterGroup) {
	dataUser := r.Group("/data-user")
	{
		dataUser.POST("/", controller.CreateDataUser)
		dataUser.GET("/", controller.GetAllDataUsers)
		dataUser.GET("/:id", controller.GetDataUserByID)
		dataUser.PUT("/:id", controller.UpdateDataUser)
		dataUser.DELETE("/:id", controller.DeleteDataUser)
	}
}
