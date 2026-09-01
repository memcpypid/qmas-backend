package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"berita-service/internal/config"
	"berita-service/internal/entity"
	"berita-service/internal/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func main() {
	env := flag.String("env", "development", "Application environment")
	flag.Parse()
	_ = godotenv.Load(fmt.Sprintf(".env.%s", *env))
	viper.AutomaticEnv()

	cfg := config.NewConfig()
	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()

	mongoClient, _ := config.NewMongoDB(cfg, log)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	defer mongoClient.Disconnect(ctx)

	log.Info("Mulai seeding berita-service...")

	coll := mongoClient.Database(cfg.MongoDBName).Collection("berita")

	seeds := []entity.Berita{
		{
			ID:            primitive.NewObjectID(),
			Judul:         "Selamat Datang di QMAS",
			Slug:          "selamat-datang-di-qmas",
			Deskripsi1:    "QMAS adalah platform manajemen distribusi produk terpadu.",
			KontenLengkap: "QMAS hadir untuk membantu tim distribusi dalam mengelola stok, pesanan, dan pengiriman secara efisien.",
			Publish:       true,
			Status:        "published",
			TanggalTerbit: time.Now(),
			Kategori:      "umum",
		},
	}

	for _, b := range seeds {
		count, _ := coll.CountDocuments(ctx, bson.M{"slug": b.Slug})
		if count > 0 {
			fmt.Printf("  skip: berita '%s' sudah ada\n", b.Slug)
			continue
		}
		if _, err := coll.InsertOne(ctx, b); err != nil {
			fmt.Printf("  gagal insert berita '%s': %v\n", b.Slug, err)
			continue
		}
		fmt.Printf("  ✓ berita '%s' berhasil di-seed\n", b.Slug)
	}

	log.Info("Seeding berita-service selesai!")
}
