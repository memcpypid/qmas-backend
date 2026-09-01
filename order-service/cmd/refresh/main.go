package main

import (
	"flag"
	"fmt"

	"order-service/internal/config"
	"order-service/internal/entity"
	"order-service/internal/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	if cfg.GinMode == "release" {
		fmt.Println("\n[ABORTED] Perintah Refresh dilarang dijalankan di environment production")
		return
	}

	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()

	db := config.NewDB(cfg, log)
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	log.Info("Mulai refresh database order-service...")

	drops := []interface{}{
		&entity.DetailPembayaran{},
		&entity.Pembayaran{},
		&entity.OrderItem{},
		&entity.Order{},
		&entity.AlamatUser{},
		&entity.DetailMetodePembayaran{},
		&entity.MetodePembayaran{},
	}
	for _, model := range drops {
		if db.Migrator().HasTable(model) {
			if err := db.Migrator().DropTable(model); err != nil {
				log.Error(fmt.Sprintf("Gagal drop tabel %T: %v", model, err))
			}
		}
	}

	if err := db.AutoMigrate(
		&entity.AlamatUser{},
		&entity.MetodePembayaran{}, &entity.DetailMetodePembayaran{},
		&entity.Order{}, &entity.OrderItem{},
		&entity.Pembayaran{}, &entity.DetailPembayaran{},
	); err != nil {
		log.Error(fmt.Sprintf("Gagal migrasi ulang: %v", err))
		return
	}

	log.Info("Refresh database order-service selesai! Jalankan seed kembali jika perlu.")
}
