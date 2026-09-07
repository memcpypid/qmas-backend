package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"purchase-order-service/internal/client"
	"purchase-order-service/internal/config"
	httpdelivery "purchase-order-service/internal/delivery/http"
	"purchase-order-service/internal/port"
	"purchase-order-service/internal/repository"
	"purchase-order-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	time.Local = loc

	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()
	cfg := config.New()
	if cfg.Port == "" {
		cfg.Port = "8010"
	}
	if cfg.Protocol == "" {
		cfg.Protocol = "grpc"
	}
	db, err := config.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := config.Migrate(db); err != nil {
		log.Fatal(err)
	}
	var gudang port.GudangClient
	var produk port.ProdukClient
	var stok port.StokClient
	var closer port.Closers
	if strings.EqualFold(cfg.Protocol, "http") {
		c := client.NewHTTP(cfg.GudangHTTP, cfg.ProdukHTTP, cfg.StokHTTP)
		gudang = c
		produk = c
		stok = c
	} else {
		c, e := client.NewGRPC(cfg.GudangGRPC, cfg.ProdukGRPC, cfg.StokGRPC, cfg.GudangHTTP, cfg.ProdukHTTP, cfg.StokHTTP)
		if e != nil {
			log.Fatal(e)
		}
		gudang = c
		produk = c
		stok = c
		closer = c
	}
	if closer != nil {
		defer closer.Close()
	}
	svc := service.New(repository.New(db), gudang, produk, stok)
	handler := httpdelivery.New(svc)
	gin.SetMode(cfg.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		sqlDB, e := db.DB()
		if e != nil || sqlDB.Ping() != nil {
			c.JSON(503, gin.H{"status": "down"})
			return
		}
		c.JSON(200, gin.H{"status": "ok", "protocol": cfg.Protocol})
	})
	httpdelivery.Routes(router, handler)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router}
	go func() {
		log.Printf("purchase-order-service :%s protocol=%s", cfg.Port, cfg.Protocol)
		if e := srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
			log.Fatal(e)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
