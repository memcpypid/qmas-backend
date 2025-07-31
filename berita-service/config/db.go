package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Mongo *mongo.Client
var MongoDatabase *mongo.Database

func ConnectDatabase() {
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DB_NAME")

	if mongoURI == "" || dbName == "" {
		log.Fatal("MONGO_URI or MONGO_DB_NAME not set in environment")
	}

	clientOptions := options.Client().
		ApplyURI(mongoURI).
		SetConnectTimeout(10 * time.Second)
	client, err := mongo.NewClient(clientOptions)
	if err != nil {
		log.Fatalf("Failed to create MongoDB client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err = client.Connect(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}

	Mongo = client
	MongoDatabase = client.Database(dbName)

	fmt.Println("✅ Connected to MongoDB:", mongoURI)
	AutoMigrate(ctx, MongoDatabase)
}

func AutoMigrate(ctx context.Context, db *mongo.Database) {
	beritaColl := db.Collection("berita")

	indexModels := []mongo.IndexModel{
		{
			Keys:    bson.M{"slug": 1},
			Options: options.Index().SetUnique(true).SetName("idx_unique_slug"),
		},
		{
			Keys:    bson.M{"tanggal_terbit": -1},
			Options: options.Index().SetName("idx_tanggal_terbit"),
		},
		{
			Keys:    bson.M{"kategori": 1},
			Options: options.Index().SetName("idx_kategori"),
		},
		{
			Keys:    bson.M{"wilayah_id": 1},
			Options: options.Index().SetName("idx_wilayah_id"),
		},
	}

	_, err := beritaColl.Indexes().CreateMany(ctx, indexModels)
	if err != nil {
		log.Fatalf("❌ Gagal membuat index: %v", err)
	}

	fmt.Println("✅ Auto migration selesai: index berhasil dibuat")
}
