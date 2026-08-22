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

	router.GET("/health", func(c *gin.Context) {
		status := "ok"
		if sqlDB, err := config.DB.DB(); err != nil || sqlDB.Ping() != nil {
			status = "down"
		}
		c.JSON(http.StatusOK, gin.H{
			"service":   "auth-service",
			"status":    "ok",
			"db":        status,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	route.SetupRoutes(router, authHandler, daerahHandler, wilayahHandler, ecommerceHandler)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Info("auth-service running on :" + cfg.Port)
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
