package main

import (
	"flag"
	"fmt"
	"log"

	"purchase-order-service/internal/config"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.New()
	db, err := config.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Seeding purchase-order-service: tidak ada data awal yang perlu di-seed.")
	log.Println("Purchase Order dibuat melalui proses operasional oleh admin gudang.")
	_ = db
}
