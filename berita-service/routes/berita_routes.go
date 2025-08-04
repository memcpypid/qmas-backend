package routes

import (
	"berita-service/controller"

	"github.com/gin-gonic/gin"
)

func BeritaRoutes(router *gin.RouterGroup) {
	router.GET("/berita", controller.GetAllBerita)
	router.GET("/berita/:id", controller.GetBeritaByID)
	router.POST("/berita", controller.CreateBerita)
	router.PUT("/berita/:id", controller.UpdateBerita)
	router.DELETE("/berita/:id", controller.DeleteBerita)
	router.DELETE("/berita-media/:berita_id/media/:media_id", controller.DeleteMediaBerita)

}
