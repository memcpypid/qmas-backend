package main

import (
	"flag"
	"fmt"

	"stok-service/internal/config"
	"stok-service/internal/entity"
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

	log.Info("Mulai refresh database stok-service...")

	drops := []interface{}{
		&entity.LogStokMasuk{},
		&entity.LogStokKeluar{},
		&entity.StokKeluarHarian{},
		&entity.StokMasukHarian{},
		&entity.StokOperation{},
	}
	for _, model := range drops {
		if db.Migrator().HasTable(model) {
			if err := db.Migrator().DropTable(model); err != nil {
				log.Error(fmt.Sprintf("Gagal drop tabel %T: %v", model, err))
			}
		}
	}

	if err := db.AutoMigrate(
		&entity.StokMasukHarian{},
		&entity.LogStokMasuk{},
		&entity.StokKeluarHarian{},
		&entity.LogStokKeluar{},
		&entity.StokOperation{},
	); err != nil {
		log.Error(fmt.Sprintf("Gagal migrasi ulang: %v", err))
		return
	}

	log.Info("Refresh database stok-service selesai!")
}
