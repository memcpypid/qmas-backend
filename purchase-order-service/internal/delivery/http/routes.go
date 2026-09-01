package httpdelivery

import "github.com/gin-gonic/gin"

func Routes(router *gin.Engine, h *Handler) {
	api := router.Group("/api/purchase-order")
	api.Use(func(c *gin.Context) {
		if c.GetHeader("X-User-ID") == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "identity gateway tidak tersedia"})
			return
		}
		c.Next()
	})
	api.GET("", h.List)
	api.POST("", h.Create)
	api.GET("/admin-pusat", h.List)
	api.GET("/:id", h.Get)
	api.PUT("/:id", h.Update)
	api.PUT("/:id/harga-items", h.UpdateHarga)
	api.PATCH("/:id/ajukan", h.Ajukan)
	api.PATCH("/:id/setujui", h.Setujui)
	api.PATCH("/:id/proses", h.Proses)
	api.PATCH("/:id/tolak", h.Tolak)
	api.PATCH("/:id/siapkan", h.Siapkan)
	api.PATCH("/:id/kirim", h.Kirim)
	api.PATCH("/:id/terima", h.Terima)

	sj := router.Group("/api/surat-jalan")
	sj.Use(func(c *gin.Context) {
		if c.GetHeader("X-User-ID") == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "identity gateway tidak tersedia"})
			return
		}
		c.Next()
	})
	sj.GET("", h.SuratJalanList)
	sj.GET("/list", h.SuratJalanByUser)
	sj.GET("/po/:po_id", h.SuratJalanByPO)
	sj.GET("/:id", h.SuratJalanGet)
	sj.POST("", h.SuratJalanCreate)
	sj.PUT("/:id", h.SuratJalanUpdate)
	sj.DELETE("/:id", h.SuratJalanDelete)
}
