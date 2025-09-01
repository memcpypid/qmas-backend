package routes

import (
	"auth-service/controller"
	"auth-service/middleware"

	"github.com/gin-gonic/gin"
)

func AuthEcommerceRoutes(auth *gin.RouterGroup) {
	auth.POST("/ecommerce/auth/_register", controller.RegisterEcommerce)
	auth.POST("/ecommerce/auth/_login", controller.LoginEcommerce)
	auth.DELETE("/ecommerce/auth/_logout", controller.LogoutEcommerce)
	auth.POST("/ecomerce/auth/_verifikasi", controller.VerifikasiAkunEcommerce)
	auth.GET("/ecomerce/auth/_user-auth", middleware.AuthMiddleware(), controller.GetUserAuthEcommerce)
}
