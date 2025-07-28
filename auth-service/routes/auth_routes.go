package routes

import (
	"auth-service/controller"
	"auth-service/middleware"
	"auth-service/utils"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(auth *gin.RouterGroup) {
	// 🔓 Public Auth Routes
	auth.POST("/refresh-token", utils.RefreshToken)
	auth.POST("/login", controller.Login)
	auth.POST("/logout", middleware.AuthMiddleware("admin_gudang", "admin_pusat", "distributor"), controller.Logout)

	auth.POST("/register/admin-gudang", middleware.AuthMiddleware("admin_pusat"), controller.RegisterAdminGudang)
	auth.PUT("/user/admin-gudang/:user_id", middleware.AuthMiddleware("admin_pusat"), controller.UpdateAdminGudang)

	auth.GET("/user/admin", middleware.AuthMiddleware("admin_pusat"), controller.GetAllUserAdmin)
	auth.GET("/user/user-auth", middleware.AuthMiddleware("admin_gudang", "admin_pusat", "distributor"), controller.GetUserAuth)

}
