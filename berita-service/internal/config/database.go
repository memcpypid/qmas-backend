package config

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

var (
	Mongo         *mongo.Client
	MongoDatabase *mongo.Database
)

func NewMongoDB(cfg *Config, log *zap.Logger) (*mongo.Client, *mongo.Database) {
	if cfg.MongoURI == "" || cfg.MongoDBName == "" {
		log.Fatal("MONGO_URI atau MONGO_DB_NAME tidak dikonfigurasi")
	}
	clientOptions := options.Client().ApplyURI(cfg.MongoURI).SetConnectTimeout(10 * time.Second)
	client, err := mongo.NewClient(clientOptions)
	if err != nil {
		log.Fatal("Gagal membuat MongoDB client", zap.Error(err))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err = client.Connect(ctx); err != nil {
		log.Fatal("Gagal konek MongoDB", zap.Error(err))
	}
	if err = client.Ping(ctx, nil); err != nil {
		log.Fatal("MongoDB ping gagal", zap.Error(err))
	}
	db := client.Database(cfg.MongoDBName)
	autoMigrateMongo(ctx, db, log)
	log.Info("MongoDB terhubung", zap.String("uri", cfg.MongoURI))
	return client, db
}

func autoMigrateMongo(ctx context.Context, db *mongo.Database, log *zap.Logger) {
	coll := db.Collection("berita")
	indexes := []mongo.IndexModel{
		{Keys: bson.M{"slug": 1}, Options: options.Index().SetUnique(true).SetName("idx_unique_slug")},
		{Keys: bson.M{"tanggal_terbit": -1}, Options: options.Index().SetName("idx_tanggal_terbit")},
		{Keys: bson.M{"kategori": 1}, Options: options.Index().SetName("idx_kategori")},
		{Keys: bson.M{"wilayah_id": 1}, Options: options.Index().SetName("idx_wilayah_id")},
	}
	if _, err := coll.Indexes().CreateMany(ctx, indexes); err != nil {
		log.Fatal("Gagal membuat index MongoDB", zap.Error(err))
	}
	log.Info("Auto migration MongoDB selesai")
}
