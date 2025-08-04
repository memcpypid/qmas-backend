package routes

import (
	"auth-service/controller"
	"auth-service/middleware"
	"auth-service/utils"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(auth *gin.RouterGroup) {
	// 🔓 Public Auth Routes
	auth.GET("/user/user-auth-admin", middleware.AuthMiddleware([]string{"admin_pusat"}, []bool{true, false}), controller.GetUserAuthAdmin)
	auth.GET("/user/user-auth-gudang", middleware.AuthMiddleware([]string{"admin_gudang"}, []bool{true, false}), controller.GetUserAuthGudang)

	auth.POST("/refresh-token", utils.RefreshToken)
	auth.POST("/login", controller.Login)
	auth.POST("/logout", middleware.AuthMiddleware([]string{"admin_gudang", "admin_pusat", "distributor"}, []bool{true, false}), controller.Logout)

	auth.POST("/user/register/admin", middleware.AuthMiddleware([]string{"admin_pusat"}, []bool{true, false}), controller.RegisterAdmin)
	auth.PUT("/user/admin/:user_id", middleware.AuthMiddleware([]string{"admin_pusat"}, []bool{true, false}), controller.UpdateAdminGudang)

	auth.GET("/user/admin", middleware.AuthMiddleware([]string{"admin_pusat"}, []bool{true, false}), controller.GetAllUserAdmin)

	auth.DELETE("/user/admin/:user_id", middleware.AuthMiddleware([]string{"admin_pusat"}, []bool{true}), controller.DeleteUser)
}
