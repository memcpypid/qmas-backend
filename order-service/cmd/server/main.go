package main

import (
	"flag"
	"fmt"
	"time"

	"order-service/internal/config"
	"order-service/internal/delivery/http/handler"
	"order-service/internal/delivery/http/route"
	"order-service/internal/logger"
	"order-service/internal/repository"
	"order-service/internal/service"

	"github.com/gin-contrib/cors"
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
	config.AESKey = config.NewAESKey(cfg, log)
	config.InitGudangGRPCClient()
	config.InitProdukGRPCClient()
	config.InitStokGRPCClient()
	defer config.CloseAllGRPCClients()

	orderRepo := repository.NewOrderRepository(config.DB)
	keranjangRepo := repository.NewKeranjangRepository(config.DB)
	metodeRepo := repository.NewMetodeRepository(config.DB)
	pembayaranRepo := repository.NewPembayaranRepository(config.DB)
	poRepo := repository.NewPurchaseOrderRepository(config.DB)
	suratJalanRepo := repository.NewSuratJalanRepository(config.DB)

	orderSvc := service.NewOrderService(orderRepo)
	keranjangSvc := service.NewKeranjangService(keranjangRepo)
	metodeSvc := service.NewMetodeService(metodeRepo)
	pembayaranSvc := service.NewPembayaranService(pembayaranRepo)
	poSvc := service.NewPurchaseOrderService(poRepo, config.DB)
	suratJalanSvc := service.NewSuratJalanService(suratJalanRepo)

	orderHandler := handler.NewOrderHandler(orderSvc, log)
	keranjangHandler := handler.NewKeranjangHandler(keranjangSvc, log)
	pembayaranHandler := handler.NewPembayaranHandler(pembayaranSvc, metodeSvc, log)
	poHandler := handler.NewPurchaseOrderHandler(poSvc, log)
	suratJalanHandler := handler.NewSuratJalanHandler(suratJalanSvc, log)
	checkoutHandler := handler.NewCheckoutHandler(log)

	gin.SetMode(cfg.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.Origin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "Authorization", "Accept", "Cache-Control"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	route.SetupRoutes(router, orderHandler, keranjangHandler, pembayaranHandler, poHandler, suratJalanHandler, checkoutHandler)

	log.Info("order-service running on :" + cfg.Port)
	if err := router.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatal("Gagal menjalankan server: " + err.Error())
	}
}
