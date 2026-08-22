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
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)
	// NOTE: entity.StokMasukHarian/StokKeluarHarian/LogStokMasuk/LogStokKeluar
	// sengaja TIDAK di-migrate di sini — skema tabel itu dimiliki stok-service
	// (shared DB), order-service hanya menulis ke tabel yang sama.
	db.AutoMigrate(
		&entity.Order{}, &entity.OrderItem{}, &entity.AlamatUser{},
		&entity.MetodePembayaran{}, &entity.DetailMetodePembayaran{},
		&entity.Pembayaran{}, &entity.DetailPembayaran{},
		&entity.PurchaseOrder{}, &entity.PurchaseOrderItem{},
		&entity.SuratJalan{}, &entity.SuratJalanItem{},
	)
	log.Info("Database terhubung dan migrasi selesai", zap.String("dbname", cfg.DBName))
	return db
}
