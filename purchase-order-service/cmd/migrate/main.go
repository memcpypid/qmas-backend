package main

import (
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"log"
	"purchase-order-service/internal/config"
)

func main() {
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()
	db, err := config.NewDB(config.New())
	if err != nil {
		log.Fatal(err)
	}
	if err = config.Migrate(db); err != nil {
		log.Fatal(err)
	}
	log.Print("migrasi purchase-order-service berhasil")
}
