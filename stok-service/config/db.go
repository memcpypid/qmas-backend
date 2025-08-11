package config

import (
	"fmt"
	"stok-service/model"
	"time"

	"log"
	"os"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port)
	log.Println("🔌 Connecting to PostgreSQL...")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("❌ Failed to get sql.DB from gorm.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		log.Fatalf("❌ Failed to create extension: %v", err)
	}
	if err := db.AutoMigrate(
		&model.StokMasukHarian{},
		&model.LogStokMasuk{},
		&model.MutasiStok{},
		&model.StokKeluarHarian{},
		&model.LogStokKeluar{},
	); err != nil {
		log.Fatalf("❌ AutoMigrate error: %v", err)
	}
	DB = db
	log.Println("✅ Database connected and migrated successfully.")
}

func GenerateStokBesok() {
	fmt.Println("⏳ Mulai generate stok untuk besok:", time.Now())
	hariIni := time.Now()
	besok := hariIni.Add(24 * time.Hour)
	var stokHariIni []model.StokMasukHarian
	if err := DB.Where("DATE(tanggal) = ?", hariIni).Find(&stokHariIni).Error; err != nil {
		fmt.Println("❌ Gagal ambil stok hari ini:", err)
		return
	}
	tx := DB.Begin()
	for _, stok := range stokHariIni {
		var count int64
		tx.Model(&model.StokMasukHarian{}).
			Where("DATE(tanggal) = ? AND gudang_id = ? AND produk_id = ?", besok, stok.GudangID, stok.ProdukID).
			Count(&count)

		if count == 0 {
			newStok := model.StokMasukHarian{
				ID:             uuid.New(),
				Tanggal:        besok,
				GudangID:       stok.GudangID,
				ProdukID:       stok.ProdukID,
				JmlDariPabrik:  stok.JmlDariPabrik,
				JmlDariMutasi:  stok.JmlDariMutasi,
				ReturKonsumen:  stok.ReturKonsumen,
				StokAkhirBaik:  stok.StokAkhirBaik,
				StokAkhirRusak: stok.StokAkhirRusak,
				TotalStokAkhir: stok.TotalStokAkhir,
			}

			if err := tx.Create(&newStok).Error; err != nil {
				tx.Rollback()
				fmt.Println("❌ Gagal insert stok besok:", err)
			} else {
				fmt.Println("✅ Stok besok dibuat untuk Gudang:", stok.GudangID, "Produk:", stok.ProdukID)
			}
			log := model.LogStokMasuk{
				ID:                uuid.New(),
				StokMasukHarianID: newStok.ID,
				Jam:               time.Now(),
				Jumlah:            stok.StokAkhirBaik,
				TipeMasuk:         model.StokAwal,
				Keterangan:        fmt.Sprintf("Stok Baik %d (%s)", stok.StokAkhirBaik, "Stok Awal Pergantian Hari Dari Sistem"),
			}
			if err := tx.Create(&log).Error; err != nil {
				tx.Rollback()
			}
			log2 := model.LogStokMasuk{
				ID:                uuid.New(),
				StokMasukHarianID: newStok.ID,
				Jam:               time.Now(),
				Jumlah:            stok.StokAkhirRusak,
				TipeMasuk:         model.StokAwal,
				Keterangan:        fmt.Sprintf("Stok Rusak %d (%s)", stok.StokAkhirRusak, "Stok Awal Pergantian Hari Dari Sistem"),
			}
			if err := tx.Create(&log2).Error; err != nil {
				tx.Rollback()
			}
		}
	}
	err := tx.Commit().Error
	if err != nil {
		tx.Rollback()
		fmt.Println("❌ Gagal insert stok besok:", err)
	}
	fmt.Println("✅ Proses generate stok besok selesai")
}
