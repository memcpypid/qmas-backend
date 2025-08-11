package routes

import (
	"stok-service/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	Stok := router.Group("/api")
	mutasiStok := router.Group("/api")
	Stok.Use(middleware.AuthMiddleware)
	mutasiStok.Use(middleware.AuthMiddleware)

	StokRoutes(Stok)
	MutasiStok(mutasiStok)
}
