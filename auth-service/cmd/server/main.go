package main

import (
	"flag"
	"fmt"
	"time"

	grpcserver "auth-service/internal/delivery/grpc"
	"auth-service/internal/config"
	"auth-service/internal/delivery/http/handler"
	"auth-service/internal/delivery/http/route"
	"auth-service/internal/logger"
	"auth-service/internal/repository"
	"auth-service/internal/service"
	"auth-service/internal/utils"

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
	utils.InitJWT()

	if err := grpcserver.InitGRPCServer(); err != nil {
		log.Fatal("gagal init gRPC server: " + err.Error())
	}
	defer grpcserver.StopGRPCServer()
	go grpcserver.StartGRPCServer()

	authRepo := repository.NewAuthRepository(config.DB)
	authSvc := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authSvc, log)
	daerahHandler := handler.NewDaerahHandler(authRepo, log)
	wilayahHandler := handler.NewWilayahHandler(authRepo, log)

	ecommerceRepo := repository.NewEcommerceRepository(config.DB)
	ecommerceSvc := service.NewEcommerceService(ecommerceRepo)
	ecommerceHandler := handler.NewEcommerceHandler(ecommerceSvc, log)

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

	route.SetupRoutes(router, authHandler, daerahHandler, wilayahHandler, ecommerceHandler)

	log.Info("auth-service running on :" + cfg.Port)
	if err := router.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatal("Gagal menjalankan server: " + err.Error())
	}
}
