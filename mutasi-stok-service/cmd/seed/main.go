package main

import (
	"flag"
	"fmt"
	"log"

	"mutasi-stok-service/internal/config"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.New()
	db, err := config.DB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Seeding mutasi-stok-service: tidak ada data awal yang perlu di-seed.")
	log.Println("Mutasi stok dibuat secara otomatis melalui proses operasional.")
	_ = db // db tidak digunakan untuk insert data, koneksi sudah cukup untuk verifikasi
}
