package main

import (
	"flag"
	"fmt"
	"time"

	"berita-service/internal/config"
	"berita-service/internal/delivery/http/handler"
	"berita-service/internal/delivery/http/route"
	"berita-service/internal/logger"
	"berita-service/internal/repository"
	"berita-service/internal/service"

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

	config.Mongo, config.MongoDatabase = config.NewMongoDB(cfg, log)
	config.InitAuthGRPCClient()
	defer config.CloseAuthGRPCClient()

	beritaRepo := repository.NewBeritaRepository()
	beritaSvc := service.NewBeritaService(beritaRepo)
	beritaHandler := handler.NewBeritaHandler(beritaSvc, log)

	gin.SetMode(cfg.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.Origin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "Accept", "Cache-Control", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	route.SetupRoutes(router, beritaHandler)

	log.Info("berita-service running on :" + cfg.Port)
	if err := router.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatal("Gagal menjalankan server: " + err.Error())
	}
}
