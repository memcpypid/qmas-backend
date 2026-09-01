package main

import (
	"flag"
	"fmt"

	"auth-service/internal/config"
	"auth-service/internal/entity"
	"auth-service/internal/logger"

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

	log.Info("Mulai refresh database auth-service...")

	drops := []interface{}{
		&entity.Session{},
		&entity.Agen{}, &entity.Distributor{},
		&entity.DataUserEcommerce{}, &entity.UserEcommerce{},
		&entity.DataUserAdmin{}, &entity.UserAdmin{},
		&entity.Daerah{}, &entity.Wilayah{},
	}
	for _, model := range drops {
		if db.Migrator().HasTable(model) {
			if err := db.Migrator().DropTable(model); err != nil {
				log.Error(fmt.Sprintf("Gagal drop tabel %T: %v", model, err))
			}
		}
	}

	if err := db.AutoMigrate(
		&entity.Wilayah{}, &entity.Daerah{},
		&entity.UserAdmin{}, &entity.DataUserAdmin{},
		&entity.UserEcommerce{}, &entity.DataUserEcommerce{},
		&entity.Agen{}, &entity.Distributor{},
		&entity.Session{},
	); err != nil {
		log.Error(fmt.Sprintf("Gagal migrasi ulang: %v", err))
		return
	}

	log.Info("Refresh database auth-service selesai! Jalankan seed kembali jika perlu.")
}
