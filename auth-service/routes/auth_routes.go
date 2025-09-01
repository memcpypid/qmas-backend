package routes

import (
	"auth-service/controller"
	"auth-service/middleware"
	"auth-service/utils"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(auth *gin.RouterGroup) {

	auth.GET("/user/user-auth-admin", middleware.AuthMiddleware(), controller.GetUserAuthAdmin)
	auth.GET("/user/user-auth-gudang", middleware.AuthMiddleware(), controller.GetUserAuthGudang)

	auth.POST("/refresh-token", utils.RefreshToken)
	auth.POST("user/_login", controller.Login)
	auth.DELETE("/user/_logout", middleware.AuthMiddleware(), controller.Logout)

	auth.POST("/user/_register/admin", middleware.AuthMiddleware(), controller.RegisterAdmin)
	auth.PUT("/user/admin/:user_id", middleware.AuthMiddleware(), controller.UpdateAdminGudang)

	auth.GET("/user/admin", middleware.AuthMiddleware(), controller.GetAllUserAdmin)

	auth.DELETE("/user/admin/:user_id", middleware.AuthMiddleware(), controller.DeleteUser)
}
