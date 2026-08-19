package main

import (
	"flag"
	"fmt"
	"time"

	grpcserver "gudang-service/internal/delivery/grpc"
	"gudang-service/internal/config"
	"gudang-service/internal/delivery/http/handler"
	"gudang-service/internal/delivery/http/route"
	"gudang-service/internal/logger"
	"gudang-service/internal/repository"
	"gudang-service/internal/service"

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
	go grpcserver.StartGRPCServer()

	gudangRepo := repository.NewGudangRepository(config.DB)
	gudangSvc := service.NewGudangService(gudangRepo)
	gudangHandler := handler.NewGudangHandler(gudangSvc, log)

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

	route.SetupRoutes(router, gudangHandler)

	log.Info("gudang-service running on :" + cfg.Port)
	if err := router.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatal("Gagal menjalankan server: " + err.Error())
	}
}
