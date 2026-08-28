package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"berita-service/internal/config"
	"berita-service/internal/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()

	mongoClient, _ := config.NewMongoDB(cfg, log)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	defer mongoClient.Disconnect(ctx)
	log.Info("Migrasi berita-service berhasil")
}
