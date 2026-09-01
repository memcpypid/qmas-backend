package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"berita-service/internal/config"
	"berita-service/internal/logger"
	"berita-service/internal/storage"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "tampilkan rencana tanpa mengubah MinIO/database")
	dir := flag.String("dir", "uploads/berita", "direktori upload berita lama")
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(".env." + *env)
	viper.AutomaticEnv()
	cfg := config.NewConfig()
	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()
	client, _ := config.NewMongoDB(cfg, log)
	coll := client.Database(cfg.MongoDBName).Collection("berita")
	media, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioSecure)
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	var migrated, skipped, failed int
	err = filepath.WalkDir(*dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			failed++
			fmt.Printf("FAIL %s: %v\n", path, walkErr)
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		oldURL := "/uploads/berita/" + filepath.Base(path)
		count, err := coll.CountDocuments(ctx, bson.M{"media.image_url": oldURL})
		if err != nil {
			failed++
			return nil
		}
		if count == 0 {
			skipped++
			return nil
		}
		if *dryRun {
			fmt.Printf("DRY %s (%d dokumen)\n", oldURL, count)
			migrated++
			return nil
		}
		newURL, err := media.UploadPath(ctx, "berita", path)
		if err != nil {
			failed++
			fmt.Printf("FAIL %s: %v\n", path, err)
			return nil
		}
		updateOptions := options.Update().SetArrayFilters(options.ArrayFilters{Filters: []interface{}{bson.M{"item.image_url": oldURL}}})
		_, err = coll.UpdateMany(ctx, bson.M{"media.image_url": oldURL}, bson.M{"$set": bson.M{"media.$[item].image_url": newURL}}, updateOptions)
		if err != nil {
			_ = media.DeleteURL(ctx, newURL)
			failed++
			return nil
		}
		migrated++
		fmt.Printf("OK %s -> %s\n", oldURL, newURL)
		return nil
	})
	if err != nil && !strings.Contains(err.Error(), "no such file") {
		panic(err)
	}
	fmt.Printf("Selesai: migrated=%d skipped=%d failed=%d dry_run=%t\n", migrated, skipped, failed, *dryRun)
	if failed > 0 {
		os.Exit(1)
	}
}
