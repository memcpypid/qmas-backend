package config

import (
	"fmt"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"mutasi-stok-service/internal/entity"
)

// GormDB — akses global read-only untuk handler internal (mis. statistik
// range query) yang tidak lewat repository layer. Diisi main.go setelah DB()
// berhasil connect.
var GormDB *gorm.DB

func DB(cfg Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSL)), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// Tanpa batas eksplisit, database/sql default ke MaxOpenConns=0 (unlimited)
	// — di bawah load tinggi ini bisa membanjiri Postgres sendirian.
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)
	return db, nil
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&entity.MutasiStok{}); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return err
	}
	return nil
}
