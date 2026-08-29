package main

import (
	"checkout-service/internal/client"
	"checkout-service/internal/config"
	httpdelivery "checkout-service/internal/delivery/http"
	"checkout-service/internal/service"
	"context"
	"flag"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()
	cfg := config.New()
	if cfg.Port == "" {
		cfg.Port = "8012"
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatal(err)
	}
	defer rdb.Close()
	svc := service.New(rdb, client.New(cfg.GudangURL, cfg.ProdukURL, cfg.StokURL))
	h := httpdelivery.New(svc)
	gin.SetMode(cfg.GinMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		if err := rdb.Ping(c).Err(); err != nil {
			c.JSON(503, gin.H{"status": "down"})
			return
		}
		c.JSON(200, gin.H{"status": "ok", "service": "checkout-service"})
	})
	httpdelivery.Routes(r, h)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}
	go func() {
		log.Printf("checkout-service :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
