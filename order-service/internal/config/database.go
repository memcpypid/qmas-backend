package config

import (
	"fmt"
	"time"

	"order-service/internal/entity"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func NewDB(cfg *Config, log *zap.Logger) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)
	log.Info("Menghubungkan ke PostgreSQL...")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi database", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(200)
	sqlDB.SetMaxIdleConns(30)
	sqlDB.SetConnMaxLifetime(time.Hour)
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)
	for _, m := range []interface{}{
		&entity.MetodePembayaran{}, &entity.DetailMetodePembayaran{},
		&entity.AlamatUser{},
		&entity.Order{}, &entity.OrderItem{},
		&entity.Pembayaran{}, &entity.DetailPembayaran{},
	} {
		db.AutoMigrate(m)
	}
	log.Info("Database terhubung dan migrasi selesai", zap.String("dbname", cfg.DBName))
	return db
}
