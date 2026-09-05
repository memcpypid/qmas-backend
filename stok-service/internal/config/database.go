package config

import (
	"fmt"
	"time"

	"stok-service/internal/entity"

	"github.com/google/uuid"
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
		&entity.StokMasukHarian{}, &entity.LogStokMasuk{},
		&entity.StokKeluarHarian{}, &entity.LogStokKeluar{},
		&entity.StokOperation{},
	} {
		db.AutoMigrate(m)
	}
	log.Info("Database terhubung dan migrasi selesai")
	return db
}

func GenerateStokBesok(log *zap.Logger) {
	log.Info("Mulai generate stok untuk besok")
	hariIni := time.Now()
	hariIniStart := time.Date(hariIni.Year(), hariIni.Month(), hariIni.Day(), 0, 0, 0, 0, hariIni.Location())
	hariIniEnd := hariIniStart.Add(24 * time.Hour)
	besok := hariIniEnd
	besokEnd := besok.Add(24 * time.Hour)
	var stokHariIni []entity.StokMasukHarian
	if err := DB.Where("tanggal >= ? AND tanggal < ?", hariIniStart, hariIniEnd).Find(&stokHariIni).Error; err != nil {
		log.Error("Gagal ambil stok hari ini", zap.Error(err))
		return
	}
	tx := DB.Begin()
	for _, stok := range stokHariIni {
		var count int64
		tx.Model(&entity.StokMasukHarian{}).
			Where("tanggal >= ? AND tanggal < ? AND gudang_id = ? AND produk_id = ?", besok, besokEnd, stok.GudangID, stok.ProdukID).
			Count(&count)
		if count > 0 {
			continue
		}
		newStok := entity.StokMasukHarian{
			ID: uuid.New(), Tanggal: besok,
			GudangID: stok.GudangID, ProdukID: stok.ProdukID,
			JmlDariPabrik: stok.JmlDariPabrik, JmlDariMutasi: stok.JmlDariMutasi,
			ReturKonsumen: stok.ReturKonsumen, StokAkhirBaik: stok.StokAkhirBaik,
			StokAkhirRusak: stok.StokAkhirRusak, TotalStokAkhir: stok.TotalStokAkhir,
		}
		if err := tx.Create(&newStok).Error; err != nil {
			tx.Rollback()
			log.Error("Gagal insert stok besok", zap.Error(err))
			return
		}
		logBaik := entity.LogStokMasuk{
			ID: uuid.New(), StokMasukHarianID: newStok.ID, Jam: hariIni,
			Jumlah: stok.StokAkhirBaik, TipeMasuk: entity.StokAwal,
			Keterangan: fmt.Sprintf("Stok Baik %d (Stok Awal Pergantian Hari)", stok.StokAkhirBaik),
		}
		logRusak := entity.LogStokMasuk{
			ID: uuid.New(), StokMasukHarianID: newStok.ID, Jam: hariIni,
			Jumlah: stok.StokAkhirRusak, TipeMasuk: entity.StokAwal,
			Keterangan: fmt.Sprintf("Stok Rusak %d (Stok Awal Pergantian Hari)", stok.StokAkhirRusak),
		}
		if err := tx.Create(&logBaik).Error; err != nil {
			tx.Rollback()
			return
		}
		if err := tx.Create(&logRusak).Error; err != nil {
			tx.Rollback()
			return
		}
	}
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		log.Error("Gagal commit generate stok besok", zap.Error(err))
	}
	log.Info("Proses generate stok besok selesai")
}
