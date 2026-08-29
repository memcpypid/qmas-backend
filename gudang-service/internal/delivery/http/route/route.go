package route

import (
	"gudang-service/internal/delivery/http/handler"
	"gudang-service/internal/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, gudangHandler *handler.GudangHandler) {
	api := router.Group("/api")
	api.Use(gzip.Gzip(gzip.BestCompression))
	api.Use(middleware.AuthMiddleware)

	api.GET("/gudang", gudangHandler.GetAllGudang)
	api.GET("/gudang/pabrik", gudangHandler.GetAllGudangPabrik)
	api.GET("/gudang/marketing", gudangHandler.GetAllGudangMarketing)
	api.GET("/gudang/pabrik-return", gudangHandler.GetPabrikReturn)
	api.GET("/gudang/:id", gudangHandler.GetGudangByID)
	api.GET("/gudang/user/me", gudangHandler.GetGudangByUserID)
	api.GET("/gudang/mutasi/list", gudangHandler.GetGudangMutasi)
	api.POST("/gudang", gudangHandler.CreateGudang)
	api.PUT("/gudang/:id", gudangHandler.UpdateGudang)
	api.DELETE("/gudang/:id", gudangHandler.DeleteGudang)

	// Internal routes (no auth middleware)
	internal := router.Group("/internal")
	internal.GET("/gudang/by-id/:id", gudangHandler.InternalGetGudangByID)
	internal.GET("/gudang/by-user/:userId", gudangHandler.InternalGetGudangByUserID)
	internal.GET("/gudang/by-user/:userId/all", gudangHandler.InternalGetAllGudangByUserID)
	internal.GET("/gudang/all", gudangHandler.InternalGetAllGudang)
}
