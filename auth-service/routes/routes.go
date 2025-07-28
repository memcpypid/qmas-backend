package routes

import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// router.Use(middleware.DecryptRequestMiddleware())
	// router.Use(middleware.EncryptResponseMiddleware())
	auth := router.Group("/api")
	AuthRoutes(auth)
	DaerahRoutes(auth)
	WilayahRoutes(auth)
}
