package main

import (
	"flag"
	"fmt"
	"time"

	grpcserver "produk-service/internal/delivery/grpc"
	"produk-service/internal/config"
	"produk-service/internal/delivery/http/handler"
	"produk-service/internal/delivery/http/route"
	"produk-service/internal/logger"
	"produk-service/internal/repository"
	"produk-service/internal/service"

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
	config.AESKey = config.NewAESKey(cfg, log)
	config.InitGudangGRPCClient()
	config.InitStokGRPCClient()
	defer config.CloseGudangGRPCClient()
	defer config.CloseStokGRPCClient()
	go grpcserver.StartGRPCServer()

	produkRepo := repository.NewProdukRepository(config.DB)
	produkSvc := service.NewProdukService(produkRepo)
	produkHandler := handler.NewProdukHandler(produkSvc, log)

	kategoriHargaRepo := repository.NewKategoriHargaRepository(config.DB)
	hargaRepo := repository.NewHargaRepository(config.DB)
	hargaSvc := service.NewHargaService(kategoriHargaRepo, hargaRepo)
	hargaHandler := handler.NewHargaHandler(hargaSvc, log)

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

	route.SetupRoutes(router, produkHandler, hargaHandler)

	log.Info("produk-service running on :" + cfg.Port)
	if err := router.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatal("Gagal menjalankan server: " + err.Error())
	}
}
