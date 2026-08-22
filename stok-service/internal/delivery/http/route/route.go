package route

import (
	"stok-service/internal/delivery/http/handler"
	"stok-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	stokHandler *handler.StokHandler,
	mutasiHandler *handler.MutasiHandler,
) {
	// Internal routes (no auth middleware) - for inter-service HTTP calls
	internal := router.Group("/internal")
	internal.GET("/stok/penjualan", stokHandler.InternalGetStokPenjualan)
	internal.GET("/stok/masuk-harian", stokHandler.InternalGetStokMasukHarian)
	internal.POST("/stok/transaksi", stokHandler.InternalTransaksiStok)

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware)

	// Stok
	api.POST("/stok/stok-masuk", stokHandler.CreateStokMasuk)
	api.POST("/stok/stok-keluar", stokHandler.CreateStokKeluar)
	api.GET("/stok/gudang", stokHandler.GetStokGudang)
	api.GET("/stok/produk/gudang", stokHandler.GetAllStokProdukGudang)
	api.GET("/stok/produk/gudang/terbaru", stokHandler.GetStokProdukGudangTerbaru)
	api.GET("/stok/stok-masuk", stokHandler.GetStokMasuk)
	api.GET("/stok/stok-keluar", stokHandler.GetStokKeluar)

	// Mutasi
	api.POST("/stok/mutasi-stok", mutasiHandler.CreateMutasiStok)
	api.GET("/stok/mutasi-stok/masuk", mutasiHandler.GetMutasiGudangMasuk)
	api.GET("/stok/mutasi-stok/keluar", mutasiHandler.GetMutasiGudangKeluar)
	api.PATCH("/stok/mutasi-stok/:id/proses", mutasiHandler.ProsesMutasiStok)
	api.PATCH("/stok/mutasi-stok/:id/kirim", mutasiHandler.KirimMutasiStok)
	api.PUT("/stok/mutasi-stok/terima/:id", mutasiHandler.TerimaMutasiStok)
	api.PUT("/stok/mutasi-stok/tolak/:id", mutasiHandler.TolakMutasiStok)
}
