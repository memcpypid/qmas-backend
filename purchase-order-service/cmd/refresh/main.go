package main

import (
	"flag"
	"fmt"
	"log"

	"purchase-order-service/internal/config"
	"purchase-order-service/internal/entity"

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

	db, err := config.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Mulai refresh purchase-order-service...")

	drops := []interface{}{
		&entity.SuratJalanItem{},
		&entity.SuratJalan{},
		&entity.StatusHistory{},
		&entity.PurchaseOrderItem{},
		&entity.PurchaseOrder{},
	}
	for _, model := range drops {
		if db.Migrator().HasTable(model) {
			if err := db.Migrator().DropTable(model); err != nil {
				log.Printf("Gagal drop tabel %T: %v", model, err)
			}
		}
	}

	if err := config.Migrate(db); err != nil {
		log.Fatalf("Gagal migrasi ulang: %v", err)
	}

	log.Println("Refresh purchase-order-service selesai!")
}
