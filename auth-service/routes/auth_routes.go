package routes

import (
	"auth-service/controller"
	"auth-service/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(auth *gin.RouterGroup) {
	// 🔓 Public Auth Routes
	auth.POST("/register", controller.Register)
	auth.POST("/login", controller.Login)
	auth.POST("/refresh-token", controller.RefreshToken)
	auth.POST("/logout", controller.Logout)

	// 🔒 Protected Routes - Hanya untuk role tertentu
	user := auth.Group("/user")
	user.Use( // ambil token dari cookie
		middleware.CSRFMiddleware(), // validasi token CSRF
		middleware.AuthMiddleware("admin_gudang", "admin_pusat", "distributor"),
	)
	{
		user.GET("/user-auth", controller.GetUser)
	}
}
