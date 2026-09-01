package main

import (
	"flag"
	"fmt"
	"log"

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
	appLogger := logger.NewLogger(cfg.GinMode)
	defer appLogger.Sync()

	db := config.NewDB(cfg, appLogger)
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	appLogger.Info("Mulai seeding order-service...")

	metodes := []struct {
		Nama    string
		Tipe    string
		Details []struct {
			Label     string
			Value     string
			IsPrimary bool
		}
	}{
		{
			Nama: "Transfer Bank BCA",
			Tipe: "BANK_TRANSFER",
			Details: []struct {
				Label     string
				Value     string
				IsPrimary bool
			}{
				{"Nomor Rekening", "1234567890", true},
				{"Atas Nama", "PT QMAS Indonesia", false},
			},
		},
		{
			Nama: "Transfer Bank Mandiri",
			Tipe: "BANK_TRANSFER",
			Details: []struct {
				Label     string
				Value     string
				IsPrimary bool
			}{
				{"Nomor Rekening", "0987654321", true},
				{"Atas Nama", "PT QMAS Indonesia", false},
			},
		},
		{
			Nama:    "Bayar di Tempat (COD)",
			Tipe:    "COD",
			Details: nil,
		},
	}

	for _, m := range metodes {
		var existing entity.MetodePembayaran
		if db.Where("nama = ?", m.Nama).First(&existing).Error == nil {
			log.Printf("  skip: metode '%s' sudah ada", m.Nama)
			continue
		}

		metode := entity.MetodePembayaran{
			Nama:     m.Nama,
			Tipe:     m.Tipe,
			IsActive: true,
		}
		if err := db.Create(&metode).Error; err != nil {
			log.Printf("  gagal buat metode '%s': %v", m.Nama, err)
			continue
		}

		for _, d := range m.Details {
			detail := entity.DetailMetodePembayaran{
				MetodeID:  metode.ID,
				Label:     d.Label,
				Value:     d.Value,
				IsPrimary: d.IsPrimary,
			}
			if err := db.Create(&detail).Error; err != nil {
				log.Printf("  gagal buat detail metode '%s': %v", d.Label, err)
			}
		}

		log.Printf("  ✓ %s (%s)", m.Nama, m.Tipe)
	}

	appLogger.Info("Seeding order-service selesai!")
}
