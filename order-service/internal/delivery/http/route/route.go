package route

import (
	"order-service/internal/delivery/http/handler"
	"order-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	orderHandler *handler.OrderHandler,
	keranjangHandler *handler.KeranjangHandler,
	pembayaranHandler *handler.PembayaranHandler,
	poHandler *handler.PurchaseOrderHandler,
	suratJalanHandler *handler.SuratJalanHandler,
	checkoutHandler *handler.CheckoutHandler,
) {
	router.Static("/uploads", "./uploads")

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
	api.PUT("/alamat/:id", orderHandler.UpdateAlamat)
	api.DELETE("/alamat/:id", orderHandler.DeleteAlamat)

	// Keranjang routes
	api.GET("/keranjang", keranjangHandler.GetKeranjang)
	api.GET("/keranjang/count", keranjangHandler.GetKeranjangCount)
	api.POST("/keranjang/item", keranjangHandler.AddItem)
	api.PUT("/keranjang/item/:id", keranjangHandler.UpdateItem)
	api.DELETE("/keranjang/item/:id", keranjangHandler.RemoveItem)
	api.DELETE("/keranjang/clear", keranjangHandler.ClearKeranjang)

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

	// Purchase Order routes — static paths BEFORE /:id
	api.GET("/purchase-order", poHandler.GetAllPO)
	api.GET("/purchase-order/list", poHandler.ListPOByUser)
	api.GET("/purchase-order/:id", poHandler.GetPOByID)
	api.POST("/purchase-order", poHandler.CreatePO)
	api.PUT("/purchase-order/:id", poHandler.UpdatePO)
	api.PUT("/purchase-order/:id/items", poHandler.UpdateItemsPO)
	api.PUT("/purchase-order/:id/harga-items", poHandler.UpdateHargaItemPO)
	api.PATCH("/purchase-order/:id/status", poHandler.UpdateStatusPO)
	api.PATCH("/purchase-order/:id/faktur", poHandler.UpdateFakturPO)
	api.PATCH("/purchase-order/:id/proses", poHandler.ProsesPO)
	api.PATCH("/purchase-order/:id/tolak", poHandler.TolakPO)
	api.PATCH("/purchase-order/:id/kirim", poHandler.KirimPO)
	api.PATCH("/purchase-order/:id/terima", poHandler.TerimaPO)
	api.DELETE("/purchase-order/:id", poHandler.DeletePO)

	// Surat Jalan routes — static paths BEFORE /:id
	api.GET("/surat-jalan", suratJalanHandler.GetAllSuratJalan)
	api.GET("/surat-jalan/list", suratJalanHandler.GetListSuratJalan)
	api.GET("/surat-jalan/po/:po_id", suratJalanHandler.GetSuratJalanByPO)
	api.GET("/surat-jalan/:id", suratJalanHandler.GetSuratJalanByID)
	api.POST("/surat-jalan", suratJalanHandler.CreateSuratJalan)
	api.PUT("/surat-jalan/:id", suratJalanHandler.UpdateSuratJalan)
	api.DELETE("/surat-jalan/:id", suratJalanHandler.DeleteSuratJalan)
}
