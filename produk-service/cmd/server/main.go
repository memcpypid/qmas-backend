package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"produk-service/internal/config"
	grpcserver "produk-service/internal/delivery/grpc"
	"produk-service/internal/delivery/http/handler"
	"produk-service/internal/delivery/http/route"
	"produk-service/internal/logger"
	"produk-service/internal/repository"
	"produk-service/internal/service"
	"produk-service/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	time.Local = loc

	env := flag.String("env", "development", "Application environment")
	flag.Parse()

	envFile := fmt.Sprintf(".env.%s", *env)
	if err := godotenv.Load(envFile); err != nil {
		// fallback ke env sistem (Docker/OS)
	}
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()

	config.DB = config.NewDB(cfg, log)
	config.CommProtocol = cfg.COMMProtocol
	config.HTTPGudangURL = cfg.HTTPGudangURL
	config.HTTPStokURL = cfg.HTTPStokURL

	switch cfg.COMMProtocol {
	case "http":
		log.Info("[COMM] Menggunakan HTTP REST client")
	default:
		log.Info("[COMM] Menggunakan gRPC client")
		config.InitGudangGRPCClient()
		config.InitStokGRPCClient()
		defer config.CloseGudangGRPCClient()
		defer config.CloseStokGRPCClient()
	}
	go grpcserver.StartGRPCServer()

	produkRepo := repository.NewProdukRepository(config.DB)
	produkSvc := service.NewProdukService(produkRepo)
	mediaStore, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioSecure)
	if err != nil {
		log.Fatal("Gagal terhubung ke MinIO: " + err.Error())
	}
	produkHandler := handler.NewProdukHandler(produkSvc, log, mediaStore)

	kategoriHargaRepo := repository.NewKategoriHargaRepository(config.DB)
	hargaRepo := repository.NewHargaRepository(config.DB)
	hargaSvc := service.NewHargaService(kategoriHargaRepo, hargaRepo)
	hargaHandler := handler.NewHargaHandler(hargaSvc, log)

	gin.SetMode(cfg.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		status := "ok"
		storageStatus := "ok"
		if sqlDB, err := config.DB.DB(); err != nil || sqlDB.Ping() != nil {
			dbStatus = "down"
			status = "down"
		}
		if !mediaStore.Healthy(c.Request.Context()) {
			storageStatus = "down"
			status = "down"
		}
		c.JSON(http.StatusOK, gin.H{
			"service":   "produk-service",
			"status":    status,
			"db":        dbStatus,
			"storage":   storageStatus,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	route.SetupRoutes(router, produkHandler, hargaHandler)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Info("produk-service running on :" + cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Gagal menjalankan server: " + err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Menerima sinyal shutdown, mematikan server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Gagal shutdown server: " + err.Error())
	}
	log.Info("Server berhasil dimatikan")
}
