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

	"berita-service/internal/config"
	"berita-service/internal/delivery/http/handler"
	"berita-service/internal/delivery/http/route"
	"berita-service/internal/logger"
	"berita-service/internal/repository"
	"berita-service/internal/service"
	"berita-service/internal/storage"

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

	config.Mongo, config.MongoDatabase = config.NewMongoDB(cfg, log)
	config.CommProtocol = cfg.COMMProtocol
	config.HTTPAuthURL = cfg.HTTPAuthURL

	switch cfg.COMMProtocol {
	case "http":
		log.Info("[COMM] Menggunakan HTTP REST client")
	default:
		log.Info("[COMM] Menggunakan gRPC client")
		config.InitAuthGRPCClient()
		defer config.CloseAuthGRPCClient()
	}

	beritaRepo := repository.NewBeritaRepository()
	beritaSvc := service.NewBeritaService(beritaRepo)
	mediaStore, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioSecure)
	if err != nil {
		log.Fatal("Gagal terhubung ke MinIO: " + err.Error())
	}
	beritaHandler := handler.NewBeritaHandler(beritaSvc, log, mediaStore)

	gin.SetMode(cfg.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		status := "ok"
		storageStatus := "ok"
		pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := config.Mongo.Ping(pingCtx, nil); err != nil {
			dbStatus = "down"
			status = "down"
		}
		if !mediaStore.Healthy(pingCtx) {
			storageStatus = "down"
			status = "down"
		}
		c.JSON(http.StatusOK, gin.H{
			"service":   "berita-service",
			"status":    status,
			"db":        dbStatus,
			"storage":   storageStatus,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	route.SetupRoutes(router, beritaHandler)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Info("berita-service running on :" + cfg.Port)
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
