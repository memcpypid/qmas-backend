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
	// Compatibility routes untuk klien monolith. Path diubah ke kontrak service baru.
	cartProxy := proxy.To(config.Services.Cart)
	orderProxy := proxy.To(config.Services.Order)
	rewrite := func(path string, next gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Request.URL.Path = path
			next(c)
		}
	}
	router.GET("/api/ecommerce/cart", rewrite("/api/keranjang", cartProxy))
	router.GET("/api/ecommerce/cart/countItem", rewrite("/api/keranjang/count", cartProxy))
	router.POST("/api/ecommerce/cart", rewrite("/api/keranjang/item", cartProxy))
	router.PUT("/api/ecommerce/cart/item/:itemID", func(c *gin.Context) {
		c.Request.URL.Path = "/api/keranjang/item/" + c.Param("itemID")
		cartProxy(c)
	})
	router.DELETE("/api/ecommerce/cart/item/:itemID", func(c *gin.Context) {
		c.Request.URL.Path = "/api/keranjang/item/" + c.Param("itemID")
		cartProxy(c)
	})
	router.GET("/api/ecommerce/checkout", rewrite("/api/checkout", orderProxy))
	router.POST("/api/ecommerce/checkout", rewrite("/api/checkout", orderProxy))
	router.POST("/api/ecommerce/auth/alamat", rewrite("/api/alamat", orderProxy))
	router.POST("/api/ecommerce/auth/alamat-image", rewrite("/api/alamat-image", orderProxy))
	router.PUT("/api/ecommerce/auth/alamat/:id", func(c *gin.Context) {
		c.Request.URL.Path = "/api/alamat/" + c.Param("id")
		orderProxy(c)
	})
	router.PUT("/api/ecommerce/auth/alamat-image/:id", func(c *gin.Context) {
		c.Request.URL.Path = "/api/alamat-image/" + c.Param("id")
		orderProxy(c)
	})
	router.DELETE("/api/ecommerce/auth/alamat/:id", func(c *gin.Context) {
		c.Request.URL.Path = "/api/alamat/" + c.Param("id")
		orderProxy(c)
	})
	router.Any("/api/ecommerce/metode-pembayaran", rewrite("/api/metode-pembayaran", orderProxy))
	router.Any("/api/ecommerce/metode-pembayaran/:id", func(c *gin.Context) {
		c.Request.URL.Path = "/api/metode-pembayaran/" + c.Param("id")
		orderProxy(c)
	})
	router.POST("/api/ecommerce/_orders", rewrite("/api/order", orderProxy))
	router.GET("/api/ecommerce/_orders/auth", rewrite("/api/order/user", orderProxy))
	router.GET("/api/ecommerce/_orders/count/auth", rewrite("/api/order/user/count", orderProxy))
	router.GET("/api/order-ecommerce/admin-pusat", rewrite("/api/order", orderProxy))
	router.GET("/api/order-ecommerce/admin", rewrite("/api/order/admin", orderProxy))
	router.GET("/api/ecommerce/_orders/:id", func(c *gin.Context) {
		c.Request.URL.Path = "/api/order/" + c.Param("id")
		orderProxy(c)
	})
	router.PUT("/api/ecommerce/_orders/status/:id", func(c *gin.Context) {
		c.Request.Method = http.MethodPatch
		c.Request.URL.Path = "/api/order/" + c.Param("id") + "/status"
		orderProxy(c)
	})
	router.PUT("/api/ecommerce/_admin/_orders/status/:id", func(c *gin.Context) {
		c.Request.Method = http.MethodPatch
		c.Request.URL.Path = "/api/order/" + c.Param("id") + "/admin-status"
		orderProxy(c)
	})
	router.Any("/api/user/*path", authProxy)
	router.Any("/api/refresh-token", authProxy)
	router.Any("/api/daerah/*path", authProxy)
	router.Any("/api/daerah", authProxy)
	router.Any("/api/wilayah/*path", authProxy)
	router.Any("/api/wilayah", authProxy)

	// Ecommerce auth routes → auth-service
	router.POST("/api/ecommerce/_login", authProxy)
	router.POST("/api/ecommerce/refresh-token", authProxy)
	router.DELETE("/api/ecommerce/_logout", authProxy)
	router.GET("/api/ecommerce/me", authProxy)
	router.GET("/api/ecommerce/user-auth", authProxy)
	router.POST("/api/ecommerce/verify", authProxy)
	router.GET("/api/ecommerce/user", authProxy)
	router.POST("/api/ecommerce/user/_register", authProxy)
	router.DELETE("/api/ecommerce/user/batch", authProxy)
	router.GET("/api/ecommerce/user/:user_id", authProxy)
	router.PUT("/api/ecommerce/user/:user_id", authProxy)
	router.DELETE("/api/ecommerce/user/:user_id", authProxy)

	// ── Berita Service ───────────────────────────────────────────
	beritaProxy := proxy.To(config.Services.Berita)
	router.Any("/api/berita/*path", beritaProxy)
	router.Any("/api/berita", beritaProxy)
	router.Any("/api/berita-content/*path", beritaProxy)
	router.Any("/api/berita-content", beritaProxy)
	router.Any("/api/berita-media/*path", beritaProxy)

	// ── Cart Service ─────────────────────────────────────────────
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
	router.Any("/api/order/*path", orderProxy)
	router.Any("/api/order", orderProxy)
	router.Any("/api/pembayaran/*path", orderProxy)
	router.Any("/api/pembayaran", orderProxy)
	router.Any("/api/checkout/*path", orderProxy)
	router.Any("/api/checkout", orderProxy)
	router.Any("/api/alamat/*path", orderProxy)
	router.Any("/api/alamat", orderProxy)
	router.Any("/api/metode-pembayaran/*path", orderProxy)
	router.Any("/api/metode-pembayaran", orderProxy)

	// ── Produk Service ────────────────────────────────────────────
	produkProxy := proxy.To(config.Services.Produk)
	router.Any("/uploads/produk/*path", produkProxy)
	router.Any("/api/harga-produk", rewrite("/api/harga-kategori", produkProxy))
	router.Any("/api/harga-produk/*path", func(c *gin.Context) {
		path := strings.Replace(c.Param("path"), "/produk/", "/", 1)
		c.Request.URL.Path = "/api/harga-kategori" + path
		produkProxy(c)
	})
	router.Any("/api/produk/*path", produkProxy)
	router.Any("/api/produk", produkProxy)
	router.Any("/api/kategori-harga/*path", produkProxy)
	router.Any("/api/kategori-harga", produkProxy)
	router.Any("/api/harga-kategori/*path", produkProxy)
	router.Any("/api/harga-kategori", produkProxy)

	// File upload tetap dapat diakses melalui host API Gateway.
	router.Any("/uploads/berita/*path", beritaProxy)
	router.Any("/uploads/alamat/*path", orderProxy)
	minioProxy := proxy.To(config.Services.Minio)
	router.GET("/storage/*path", func(c *gin.Context) {
		c.Request.URL.Path = "/" + config.Services.MinioBucket + "/" + strings.TrimPrefix(c.Param("path"), "/")
		minioProxy(c)
	})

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
	router.Any("/api/surat-jalan/*path", purchaseOrderProxy)
	router.Any("/api/surat-jalan", purchaseOrderProxy)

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
