package main

import (
	"flag"
	"fmt"
	"log"

	"mutasi-stok-service/internal/config"
	"mutasi-stok-service/internal/entity"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.New()
	if cfg.GinMode == "release" {
		fmt.Println("\n[ABORTED] Perintah Refresh dilarang dijalankan di environment production")
		return
	}

	db, err := config.DB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Mulai refresh mutasi-stok-service...")

	if db.Migrator().HasTable(&entity.MutasiStok{}) {
		if err := db.Migrator().DropTable(&entity.MutasiStok{}); err != nil {
			log.Fatalf("Gagal drop tabel mutasi_stoks: %v", err)
		}
	}

	if err := config.Migrate(db); err != nil {
		log.Fatalf("Gagal migrasi ulang: %v", err)
	}

	log.Println("Refresh mutasi-stok-service selesai!")
}
