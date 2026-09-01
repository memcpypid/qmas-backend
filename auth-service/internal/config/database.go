package config

import (
	"auth-service/internal/entity"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDB(cfg *Config, log *zap.Logger) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)
	log.Info("Menghubungkan ke PostgreSQL...")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi database", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)
	for _, m := range []interface{}{
		&entity.UserAdmin{}, &entity.DataUserAdmin{},
		&entity.Wilayah{}, &entity.Daerah{},
		&entity.UserEcommerce{}, &entity.DataUserEcommerce{},
		&entity.Agen{}, &entity.Distributor{},
		&entity.Session{},
	} {
		db.AutoMigrate(m)
	}
	log.Info("Database terhubung dan migrasi selesai")
	return db
}
