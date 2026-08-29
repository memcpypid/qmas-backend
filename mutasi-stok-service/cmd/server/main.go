package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"mutasi-stok-service/internal/client"
	"mutasi-stok-service/internal/config"
	httpdelivery "mutasi-stok-service/internal/delivery/http"
	"mutasi-stok-service/internal/repository"
	"mutasi-stok-service/internal/service"
)

func main() {
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()
	cfg := config.New()
	if cfg.Port == "" {
		cfg.Port = "8011"
	}
	db, err := config.DB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	clients := client.New(cfg.GudangURL, cfg.ProdukURL, cfg.StokURL)
	svc := service.New(repository.New(db), clients)
	h := httpdelivery.New(svc)
	gin.SetMode(cfg.GinMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		sql, e := db.DB()
		if e != nil || sql.Ping() != nil {
			c.JSON(503, gin.H{"status": "down"})
			return
		}
		c.JSON(200, gin.H{"status": "ok", "service": "mutasi-stok-service"})
	})
	httpdelivery.Routes(r, h)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}
	go func() {
		log.Printf("mutasi-stok-service :%s", cfg.Port)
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
