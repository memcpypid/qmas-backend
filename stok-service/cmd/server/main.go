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

	grpcclient "stok-service/internal/client/grpc"
	httpclient "stok-service/internal/client/http"
	"stok-service/internal/config"
	grpcserver "stok-service/internal/delivery/grpc"
	"stok-service/internal/delivery/http/handler"
	"stok-service/internal/delivery/http/route"
	"stok-service/internal/logger"
	"stok-service/internal/repository"
	"stok-service/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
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

	jakartaTime, _ := time.LoadLocation("Asia/Jakarta")
	scheduler := cron.New(cron.WithLocation(jakartaTime))
	defer scheduler.Stop()
	scheduler.AddFunc("59 23 * * *", func() { config.GenerateStokBesok(log) })
	go scheduler.Start()

	go grpcserver.StartGRPCServerStok()

	var (
		produkClient service.ProdukClient
		gudangClient service.GudangClient
	)
	switch cfg.COMMProtocol {
	case "http":
		log.Info("[COMM] Menggunakan HTTP REST client")
		produkClient = httpclient.NewProdukHTTPClient(cfg.HTTPProdukURL)
		gudangClient = httpclient.NewGudangHTTPClient(cfg.HTTPGudangURL)
	default:
		log.Info("[COMM] Menggunakan gRPC client")
		config.InitProdukGRPCClient()
		config.InitGudangGRPCClient()
		defer config.CloseProdukGRPCClient()
		defer config.CloseGudangGRPCClient()
		produkClient = grpcclient.NewProdukGRPCClient(config.ProdukGRPCClient)
		gudangClient = grpcclient.NewGudangGRPCClient(config.GudangGRPCClient)
	}

	stokRepo := repository.NewStokRepository(config.DB)
	stokSvc := service.NewStokService(stokRepo, config.DB, produkClient, gudangClient)
	mutasiSvc := service.NewMutasiService(stokRepo, config.DB, gudangClient, produkClient)

	stokHandler := handler.NewStokHandler(stokSvc, log)
	mutasiHandler := handler.NewMutasiHandler(mutasiSvc, log)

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
			"service":   "stok-service",
			"status":    "ok",
			"db":        dbStatus,
			"redis":     redisStatus,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	route.SetupRoutes(router, stokHandler, mutasiHandler)

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Info("[COMM] Protocol: " + cfg.COMMProtocol)
		log.Info("stok-service running on :" + cfg.Port)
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
