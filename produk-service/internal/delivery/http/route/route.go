package route

import (
	"produk-service/internal/delivery/http/handler"
	"produk-service/internal/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, produkHandler *handler.ProdukHandler, hargaHandler *handler.HargaHandler) {
	router.Static("/uploads", "./uploads")

	// Public routes (no auth) — dipakai landing page publik
	public := router.Group("/api")
	public.Use(gzip.Gzip(gzip.BestCompression))
	public.GET("/produk/foto", produkHandler.GetAllFotoProduk)

	api := router.Group("/api")
	api.Use(gzip.Gzip(gzip.BestCompression))
	api.Use(middleware.AuthMiddleware)

	api.GET("/produk", produkHandler.GetAllProduk)
	api.GET("/produk/penjualan", produkHandler.GetProdukPenjualan)
	api.GET("/produk/kemasan", produkHandler.GetAllKemasanProduk)
	api.GET("/produk/satuan", produkHandler.GetAllSatuanProduk)
	api.GET("/produk/kategori", produkHandler.GetAllKategoriProduk)
	api.GET("/produk/detail-gudang", produkHandler.GetDetailProdukGudangPenjualan)
	api.GET("/produk/filter/gudang", produkHandler.GetFilterGudang)
	api.GET("/produk/filter/provinsi", produkHandler.GetFilterProvinsi)
	api.GET("/produk/filter/kota", produkHandler.GetFilterKota)
	api.GET("/produk/filter/kemasan", produkHandler.GetFilterKemasan)
	api.GET("/produk/filter/kategori", produkHandler.GetFilterKategori)
	api.GET("/produk/:id", produkHandler.GetProdukByID)
	api.POST("/produk", produkHandler.CreateProduk)
	api.PUT("/produk/:id", produkHandler.UpdateProduk)
	api.DELETE("/produk/:id", produkHandler.DeleteProduk)
	api.DELETE("/produk/foto/:id", produkHandler.DeleteFotoProduk)

	// KategoriHarga
	api.GET("/kategori-harga", hargaHandler.GetAllKategoriHarga)
	api.GET("/kategori-harga/:id", hargaHandler.GetKategoriHargaByID)
	api.POST("/kategori-harga", hargaHandler.CreateKategoriHarga)
	api.PUT("/kategori-harga/:id", hargaHandler.UpdateKategoriHarga)
	api.DELETE("/kategori-harga/:id", hargaHandler.DeleteKategoriHarga)

	// HargaKategori
	api.GET("/harga-kategori", hargaHandler.GetAllHargaKategori)
	api.GET("/harga-kategori/:id", hargaHandler.GetHargaKategoriByID)
	api.GET("/harga-kategori/:id/:produk_id", hargaHandler.GetHargaByKategoriAndProduk)
	api.POST("/harga-kategori", hargaHandler.CreateHargaKategori)
	api.PUT("/harga-kategori/:id", hargaHandler.UpdateHargaKategori)
	api.DELETE("/harga-kategori/:id", hargaHandler.DeleteHargaKategori)

	// Internal routes (no auth)
	internal := router.Group("/internal")
	internal.GET("/produk/by-id/:id", produkHandler.InternalGetProdukByID)
	internal.POST("/produk/by-ids", produkHandler.InternalGetProdukByIDList)
	internal.POST("/harga-kategori/by-category", hargaHandler.InternalGetPricesByCategory)
}
