package main

import (
	"flag"
	"fmt"

	"stok-service/internal/config"
	"stok-service/internal/logger"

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

	db := config.NewDB(cfg, log)
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	log.Info("Seeding stok-service: tidak ada data awal yang perlu di-seed.")
	log.Info("Data stok harian diinisialisasi secara otomatis saat gudang dan produk pertama kali didaftarkan.")
}
