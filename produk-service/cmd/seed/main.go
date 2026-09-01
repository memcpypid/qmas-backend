package main

import (
	"flag"
	"fmt"
	"log"

	"produk-service/internal/config"
	"produk-service/internal/entity"
	"produk-service/internal/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	appLogger := logger.NewLogger(cfg.GinMode)
	defer appLogger.Sync()

	db := config.NewDB(cfg, appLogger)
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	appLogger.Info("Mulai seeding produk-service...")

	kategoriHargas := []entity.KategoriHarga{
		{Nama: "Harga Eceran", Kode: "ECERAN", Deskripsi: "Harga untuk konsumen umum / eceran"},
		{Nama: "Harga Agen", Kode: "AGEN", Deskripsi: "Harga khusus untuk agen resmi"},
		{Nama: "Harga Distributor", Kode: "DISTRIBUTOR", Deskripsi: "Harga khusus untuk distributor"},
	}

	for _, k := range kategoriHargas {
		var existing entity.KategoriHarga
		if db.Where("kode = ?", k.Kode).First(&existing).Error == nil {
			log.Printf("  skip: kategori harga '%s' sudah ada", k.Kode)
			continue
		}
		if err := db.Create(&k).Error; err != nil {
			log.Printf("  gagal buat kategori harga '%s': %v", k.Kode, err)
			continue
		}
		log.Printf("  ✓ %s (%s)", k.Nama, k.Kode)
	}

	appLogger.Info("Seeding produk-service selesai!")
}
