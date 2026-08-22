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

	router.GET("/health", func(c *gin.Context) {
		status := "ok"
		if sqlDB, err := config.DB.DB(); err != nil || sqlDB.Ping() != nil {
			status = "down"
		}
		c.JSON(http.StatusOK, gin.H{
			"service":   "gudang-service",
			"status":    "ok",
			"db":        status,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	route.SetupRoutes(router, gudangHandler)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Info("gudang-service running on :" + cfg.Port)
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
