package routes

import (
	"stok-service/auth-service/proto"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(authClient proto.AuthServiceClient, router *gin.Engine) {
	LogStok := router.Group("/api")
	Stok := router.Group("/api")
	mutasiStok := router.Group("/api")
	// LogStok.Use(middleware.AuthMiddleware(authClient))
	// Stok.Use(middleware.AuthMiddleware(authClient))
	// mutasiStok.Use(middleware.AuthMiddleware(authClient))

	LogStokRoutes(LogStok)
	StokRoutes(Stok)
	MutasiStok(mutasiStok)
}
