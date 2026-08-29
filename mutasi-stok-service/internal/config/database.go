package config

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"mutasi-stok-service/internal/entity"
)

func DB(cfg Config) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSL)), &gorm.Config{})
}
func Migrate(db *gorm.DB) error { return db.AutoMigrate(&entity.MutasiStok{}) }
