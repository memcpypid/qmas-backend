package config

import (
	"fmt"
	"purchase-order-service/internal/entity"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDB(cfg Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSL)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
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
	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&entity.PurchaseOrder{}, &entity.PurchaseOrderItem{}, &entity.StatusHistory{},
		&entity.SuratJalan{}, &entity.SuratJalanItem{},
	)
}
