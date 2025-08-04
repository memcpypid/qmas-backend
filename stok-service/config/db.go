package config

import (
	"fmt"
	"stok-service/model"
	"time"

	"log"
	"os"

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

	// 1. Koneksi awal ke GORM
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// 2. Ambil koneksi sql.DB untuk atur pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("❌ Failed to get sql.DB from gorm.DB: %v", err)
	}

	// 3. Atur konfigurasi koneksi
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 4. Eksekusi query khusus (opsional, tergantung database)
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		log.Fatalf("❌ Failed to create extension: %v", err)
	}

	// 5. AutoMigrate
	if err := db.AutoMigrate(
		&model.StokMasukHarian{},
		&model.LogStokMasuk{},
		&model.MutasiStok{},
		&model.StokKeluarHarian{},
		&model.LogStokKeluar{},
	); err != nil {
		log.Fatalf("❌ AutoMigrate error: %v", err)
	}

	// 6. Simpan global variabel DB
	DB = db
	log.Println("✅ Database connected and migrated successfully.")
}
