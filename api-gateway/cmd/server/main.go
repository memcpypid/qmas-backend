package main

import (
	"api-gateway/internal/config"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func isMutasiStokPath(path string) bool {
	return path == "/api/stok/mutasi-stok" || strings.HasPrefix(path, "/api/stok/mutasi-stok/")
}

func main() {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	time.Local = loc

	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	if err := godotenv.Load(fmt.Sprintf(".env.%s", *env)); err != nil {
		log.Printf("env file tidak ditemukan, pakai env sistem: %v", err)
	}

	config.Load()
	redisClient, err := config.NewRedis()
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()

	gin.SetMode(os.Getenv("GIN_MODE"))
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())
	router.Use(middleware.JWTAuth(redisClient))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"services": gin.H{
				"auth":           config.Services.Auth,
				"berita":         config.Services.Berita,
				"gudang":         config.Services.Gudang,
				"notification":   config.Services.Notification,
				"order":          config.Services.Order,
				"produk":         config.Services.Produk,
				"statistik":      config.Services.Statistik,
				"stok":           config.Services.Stok,
				"cart":           config.Services.Cart,
				"purchase_order": config.Services.PurchaseOrder,
				"mutasi_stok":    config.Services.MutasiStok,
			},
		})
	})

	// ── Auth Service ─────────────────────────────────────────────
	authProxy := proxy.To(config.Services.Auth)
	router.Any("/api/user/*path", authProxy)
	router.Any("/api/refresh-token", authProxy)
	router.Any("/api/daerah/*path", authProxy)
	router.Any("/api/daerah", authProxy)
	router.Any("/api/wilayah/*path", authProxy)
	router.Any("/api/wilayah", authProxy)
	router.Any("/api/ecommerce/*path", authProxy)

	// ── Berita Service ───────────────────────────────────────────
	beritaProxy := proxy.To(config.Services.Berita)
	router.Any("/api/berita/*path", beritaProxy)
	router.Any("/api/berita", beritaProxy)
	router.Any("/api/berita-content/*path", beritaProxy)
	router.Any("/api/berita-content", beritaProxy)
	router.Any("/api/berita-media/*path", beritaProxy)

	// ── Cart Service ─────────────────────────────────────────────
	cartProxy := proxy.To(config.Services.Cart)
	router.Any("/api/keranjang/*path", cartProxy)
	router.Any("/api/keranjang", cartProxy)

	// ── Gudang Service ───────────────────────────────────────────
	gudangProxy := proxy.To(config.Services.Gudang)
	router.Any("/api/gudang/*path", gudangProxy)
	router.Any("/api/gudang", gudangProxy)
	router.Any("/api/lokasi/*path", gudangProxy)
	router.Any("/api/gudang-user/*path", gudangProxy)

	// ── Notification Service ─────────────────────────────────────
	notifProxy := proxy.To(config.Services.Notification)
	router.Any("/api/push/*path", notifProxy)

	// ── Order Service ─────────────────────────────────────────────
	orderProxy := proxy.To(config.Services.Order)
	router.Any("/api/order/*path", orderProxy)
	router.Any("/api/order", orderProxy)
	router.Any("/api/pembayaran/*path", orderProxy)
	router.Any("/api/pembayaran", orderProxy)
	router.Any("/api/surat-jalan/*path", orderProxy)
	router.Any("/api/surat-jalan", orderProxy)
	router.Any("/api/checkout/*path", orderProxy)
	router.Any("/api/checkout", orderProxy)
	router.Any("/api/alamat/*path", orderProxy)
	router.Any("/api/alamat", orderProxy)
	router.Any("/api/metode-pembayaran/*path", orderProxy)
	router.Any("/api/metode-pembayaran", orderProxy)

	// ── Produk Service ────────────────────────────────────────────
	produkProxy := proxy.To(config.Services.Produk)
	router.Any("/api/produk/*path", produkProxy)
	router.Any("/api/produk", produkProxy)
	router.Any("/api/kategori-harga/*path", produkProxy)
	router.Any("/api/kategori-harga", produkProxy)
	router.Any("/api/harga-kategori/*path", produkProxy)
	router.Any("/api/harga-kategori", produkProxy)

	// ── Statistik Service ─────────────────────────────────────────
	statistikProxy := proxy.To(config.Services.Statistik)
	router.Any("/api/statistik/*path", statistikProxy)

	// ── Stok Service ──────────────────────────────────────────────
	stokProxy := proxy.To(config.Services.Stok)
	mutasiStokProxy := proxy.To(config.Services.MutasiStok)
	router.Any("/api/stok/*path", func(c *gin.Context) {
		if isMutasiStokPath(c.Request.URL.Path) {
			mutasiStokProxy(c)
			return
		}
		stokProxy(c)
	})

	// ── Purchase Order Service ────────────────────────────────────
	purchaseOrderProxy := proxy.To(config.Services.PurchaseOrder)
	router.Any("/api/purchase-order/*path", purchaseOrderProxy)
	router.Any("/api/purchase-order", purchaseOrderProxy)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	srv := &http.Server{
		Addr:    "0.0.0.0:" + port,
		Handler: router,
	}

	go func() {
		log.Printf("API Gateway running on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Menerima sinyal shutdown, mematikan server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Gagal shutdown server: " + err.Error())
	}
	log.Println("Server berhasil dimatikan")
}
