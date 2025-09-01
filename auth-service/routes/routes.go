package routes

import (
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// router.Use(middleware.DecryptRequestMiddleware())
	// router.Use(middleware.EncryptResponseMiddleware())
	auth := router.Group("/api")
	auth.Use(gzip.Gzip(gzip.BestCompression))
	AuthRoutes(auth)
	DaerahRoutes(auth)
	WilayahRoutes(auth)
	AuthEcommerceRoutes(auth)
}
