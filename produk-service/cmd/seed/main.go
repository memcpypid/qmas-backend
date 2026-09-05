package main

import (
	"flag"
	"fmt"
	"log"

	"produk-service/internal/config"
	"produk-service/internal/entity"
	"produk-service/internal/logger"

	"github.com/google/uuid"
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

	kategoriProdukList := []entity.KategoriProduk{
		{NamaKategori: "air-mineral"},
		{NamaKategori: "galon"},
	}
	for _, k := range kategoriProdukList {
		var existing entity.KategoriProduk
		if db.Where("nama_kategori = ?", k.NamaKategori).First(&existing).Error == nil {
			log.Printf("  skip: kategori produk '%s' sudah ada", k.NamaKategori)
			continue
		}
		if err := db.Create(&k).Error; err != nil {
			log.Printf("  gagal buat kategori produk '%s': %v", k.NamaKategori, err)
			continue
		}
		log.Printf("  ✓ kategori produk: %s", k.NamaKategori)
	}

	satuanProdukList := []entity.SatuanProduk{
		{NamaSatuan: "karton"},
		{NamaSatuan: "dus"},
		{NamaSatuan: "pcs"},
	}
	for _, s := range satuanProdukList {
		var existing entity.SatuanProduk
		if db.Where("nama_satuan = ?", s.NamaSatuan).First(&existing).Error == nil {
			log.Printf("  skip: satuan produk '%s' sudah ada", s.NamaSatuan)
			continue
		}
		if err := db.Create(&s).Error; err != nil {
			log.Printf("  gagal buat satuan produk '%s': %v", s.NamaSatuan, err)
			continue
		}
		log.Printf("  ✓ satuan produk: %s", s.NamaSatuan)
	}

	kemasanProdukList := []entity.KemasanProduk{
		{NamaKemasan: "Botol"},
		{NamaKemasan: "Galon"},
		{NamaKemasan: "Gelas"},
		{NamaKemasan: "Pouch"},
	}
	for _, km := range kemasanProdukList {
		var existing entity.KemasanProduk
		if db.Where("nama_kemasan = ?", km.NamaKemasan).First(&existing).Error == nil {
			log.Printf("  skip: kemasan produk '%s' sudah ada", km.NamaKemasan)
			continue
		}
		if err := db.Create(&km).Error; err != nil {
			log.Printf("  gagal buat kemasan produk '%s': %v", km.NamaKemasan, err)
			continue
		}
		log.Printf("  ✓ kemasan produk: %s", km.NamaKemasan)
	}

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

	// Benchmark produk untuk k6 testing (UUID tetap agar bisa di-hardcode di script)
	benchProdukID := uuid.MustParse("00000000-0000-0000-0000-000000000010")
	var existingProduk entity.Produk
	if db.Where("id = ?", benchProdukID).First(&existingProduk).Error == nil {
		log.Printf("  skip: benchmark produk sudah ada")
	} else {
		benchProduk := entity.Produk{
			ID:        benchProdukID,
			Nama:      "QMAS Air Mineral Benchmark",
			Slug:      "qmas-air-mineral-benchmark",
			Kemasan:   "Botol",
			JumlahIsi: 24,
			Satuan:    "karton",
			KodeSKU:   "BENCH-001",
			Deskripsi: "Produk untuk k6 benchmark testing",
			Kategori:  "air-mineral",
			Harga:     50000,
		}
		if err := db.Create(&benchProduk).Error; err != nil {
			log.Printf("  warning: gagal buat benchmark produk: %v", err)
		} else {
			log.Printf("  ✓ benchmark produk: %s (ID: %s)", benchProduk.Nama, benchProdukID)
		}
	}

	appLogger.Info("Seeding produk-service selesai!")
}
