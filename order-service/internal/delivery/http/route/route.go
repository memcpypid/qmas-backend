package route

import (
	"order-service/internal/delivery/http/handler"
	"order-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	orderHandler *handler.OrderHandler,
	pembayaranHandler *handler.PembayaranHandler,
	checkoutHandler *handler.CheckoutHandler,
) {
	router.Static("/uploads", "./uploads")

	internal := router.Group("/internal")
	internal.GET("/order/items-range", handler.InternalGetOrderItemsRange)

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware)

	// Order routes
	api.GET("/order", orderHandler.GetAllOrder)
	api.GET("/order/user", orderHandler.GetOrdersByUser)
	api.GET("/order/user/count", orderHandler.CountOrdersByUser)
	api.GET("/order/admin", orderHandler.GetOrdersByGudangAdmin)
	api.GET("/order/:id", orderHandler.GetOrderByID)
	api.POST("/order", orderHandler.CreateOrder)
	api.PATCH("/order/:id/status", orderHandler.UpdateStatusOrder)
	api.PATCH("/order/:id/admin-status", orderHandler.UpdateStatusOrderAdmin)
	api.PUT("/order/:id/harga", orderHandler.UpdateHargaItems)
	api.DELETE("/order/:id", orderHandler.DeleteOrder)

	// Alamat routes
	api.GET("/alamat/:user_id", orderHandler.GetAlamatByUser)
	api.POST("/alamat", orderHandler.CreateAlamat)
	api.POST("/alamat-image", orderHandler.CreateAlamatImage)
	api.PUT("/alamat/:id", orderHandler.UpdateAlamat)
	api.PUT("/alamat-image/:id", orderHandler.UpdateAlamatImage)
	api.DELETE("/alamat/:id", orderHandler.DeleteAlamat)

	// Pembayaran routes
	api.GET("/pembayaran/:order_id", pembayaranHandler.GetPembayaranByOrder)
	api.POST("/pembayaran", pembayaranHandler.CreatePembayaran)
	api.POST("/pembayaran/:id/bayar", pembayaranHandler.BayarCicilan)
	api.PATCH("/pembayaran/:id/status", pembayaranHandler.UpdateStatusPembayaran)

	// MetodePembayaran routes
	api.GET("/metode-pembayaran", pembayaranHandler.GetAllMetode)
	api.GET("/metode-pembayaran/aktif", pembayaranHandler.GetMetodePembayaranAktif)
	api.POST("/metode-pembayaran", pembayaranHandler.CreateMetode)
	api.GET("/metode-pembayaran/:id", pembayaranHandler.GetMetodePembayaranByID)
	api.PUT("/metode-pembayaran/:id", pembayaranHandler.UpdateMetode)
	api.DELETE("/metode-pembayaran/:id", pembayaranHandler.DeleteMetode)
	api.GET("/metode-pembayaran/:id/detail", pembayaranHandler.ListDetailMetodePembayaran)
	api.POST("/metode-pembayaran/:id/detail", pembayaranHandler.CreateDetailMetode)
	api.PUT("/metode-pembayaran/:id/detail/:detail_id", pembayaranHandler.UpdateDetailMetodePembayaran)
	api.DELETE("/metode-pembayaran/:id/detail/:detail_id", pembayaranHandler.DeleteDetailMetode)

	// Checkout routes
	api.POST("/checkout", checkoutHandler.CreateCheckout)
	api.GET("/checkout", checkoutHandler.GetCheckout)
	api.DELETE("/checkout", checkoutHandler.ClearCheckout)
}
