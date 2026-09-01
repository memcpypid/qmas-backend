package route

import (
	"notification-service/internal/delivery/http/handler"
	"notification-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, h *handler.NotificationHandler) {
	api := router.Group("/api")

	// Public
	api.GET("/push/vapid-key", h.GetVAPIDPublicKey)

	// Authenticated
	auth := api.Group("")
	auth.Use(middleware.AuthMiddleware)
	auth.POST("/push/subscribe", h.Subscribe)
	// POST dipertahankan untuk kompatibilitas dengan klien monolith.
	auth.POST("/push/unsubscribe", h.Unsubscribe)
	auth.POST("/push/unsubscribe-all", h.UnsubscribeAll)
	auth.DELETE("/push/unsubscribe", h.Unsubscribe)
	auth.DELETE("/push/unsubscribe-all", h.UnsubscribeAll)
	auth.POST("/push/test", h.TestNotification)

	// Internal routes (no auth middleware - dipanggil oleh service lain)
	internal := router.Group("/internal")
	internal.POST("/notification/send", h.InternalSendNotification)
}
