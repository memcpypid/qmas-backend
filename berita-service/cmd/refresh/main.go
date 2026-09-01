package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"berita-service/internal/config"
	"berita-service/internal/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	if cfg.GinMode == "release" {
		fmt.Println("\n[ABORTED] Perintah Refresh dilarang dijalankan di environment production")
		return
	}

	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()

	mongoClient, _ := config.NewMongoDB(cfg, log)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	defer mongoClient.Disconnect(ctx)

	log.Info("Mulai refresh database berita-service...")

	db := mongoClient.Database(cfg.MongoDBName)

	if err := db.Collection("berita").Drop(ctx); err != nil {
		log.Error(fmt.Sprintf("Gagal drop koleksi berita: %v", err))
	}

	coll := db.Collection("berita")
	indexes := []mongo.IndexModel{
		{Keys: bson.M{"slug": 1}, Options: options.Index().SetUnique(true).SetName("idx_unique_slug")},
		{Keys: bson.M{"tanggal_terbit": -1}, Options: options.Index().SetName("idx_tanggal_terbit")},
		{Keys: bson.M{"kategori": 1}, Options: options.Index().SetName("idx_kategori")},
		{Keys: bson.M{"wilayah_id": 1}, Options: options.Index().SetName("idx_wilayah_id")},
	}
	if _, err := coll.Indexes().CreateMany(ctx, indexes); err != nil {
		log.Error(fmt.Sprintf("Gagal buat indexes: %v", err))
	}

	log.Info("Refresh database berita-service selesai! Jalankan seed kembali jika perlu.")
}
