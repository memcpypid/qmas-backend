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

	"order-service/internal/config"
	"order-service/internal/delivery/http/handler"
	"order-service/internal/delivery/http/route"
	"order-service/internal/logger"
	"order-service/internal/repository"
	"order-service/internal/service"
	"order-service/internal/storage"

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
	config.RedisClient = config.NewRedis(cfg, log)
	config.CommProtocol = cfg.COMMProtocol
	config.InitAuthEcommerceHTTPClient(cfg.HTTPAuthURL)

	switch cfg.COMMProtocol {
	case "http":
		log.Info("[COMM] Menggunakan HTTP REST client")
		config.InitHTTPClients(cfg.HTTPProdukURL, cfg.HTTPGudangURL, cfg.HTTPStokURL)
	default:
		log.Info("[COMM] Menggunakan gRPC client")
		config.InitGudangGRPCClient()
		config.InitProdukGRPCClient()
		config.InitStokGRPCClient()
		defer config.CloseAllGRPCClients()
	}

	orderRepo := repository.NewOrderRepository(config.DB)
	metodeRepo := repository.NewMetodeRepository(config.DB)
	pembayaranRepo := repository.NewPembayaranRepository(config.DB)
	poRepo := repository.NewPurchaseOrderRepository(config.DB)
	suratJalanRepo := repository.NewSuratJalanRepository(config.DB)

	orderSvc := service.NewOrderService(orderRepo)
	metodeSvc := service.NewMetodeService(metodeRepo)
	pembayaranSvc := service.NewPembayaranService(pembayaranRepo)
	poSvc := service.NewPurchaseOrderService(poRepo, config.DB)
	suratJalanSvc := service.NewSuratJalanService(suratJalanRepo, config.DB)

	mediaStore, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioSecure)
	if err != nil {
		log.Fatal("Gagal terhubung ke MinIO: " + err.Error())
	}
	orderHandler := handler.NewOrderHandler(orderSvc, log, mediaStore)
	pembayaranHandler := handler.NewPembayaranHandler(pembayaranSvc, metodeSvc, log)
	poHandler := handler.NewPurchaseOrderHandler(poSvc, log)
	suratJalanHandler := handler.NewSuratJalanHandler(suratJalanSvc, log)
	checkoutHandler := handler.NewCheckoutHandler(log)

	gin.SetMode(cfg.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		if sqlDB, err := config.DB.DB(); err != nil || sqlDB.Ping() != nil {
			dbStatus = "down"
		}
		redisStatus := "ok"
		if err := config.RedisClient.Ping(config.RedisCtx).Err(); err != nil {
			redisStatus = "down"
		}
		c.JSON(http.StatusOK, gin.H{
			"service":   "order-service",
			"status":    "ok",
			"db":        dbStatus,
			"redis":     redisStatus,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	route.SetupRoutes(router, orderHandler, pembayaranHandler, poHandler, suratJalanHandler, checkoutHandler)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Info("order-service running on :" + cfg.Port)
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
