package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"produk-service/internal/config"
	"produk-service/internal/entity"
	"produk-service/internal/logger"
	"produk-service/internal/storage"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "tampilkan rencana tanpa mengubah MinIO/database")
	dir := flag.String("dir", "uploads/produk", "direktori upload produk lama")
	env := flag.String("env", "development", "environment")
	flag.Parse()
	_ = godotenv.Load(".env." + *env)
	viper.AutomaticEnv()
	cfg := config.NewConfig()
	log := logger.NewLogger(cfg.GinMode)
	defer log.Sync()
	db := config.NewDB(cfg, log)
	media, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioSecure)
	if err != nil {
		panic(err)
	}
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
		oldURL := "/uploads/produk/" + filepath.Base(path)
		var count int64
		if err := db.Model(&entity.ProdukFoto{}).Where("url = ?", oldURL).Count(&count).Error; err != nil {
			failed++
			return nil
		}
		if count == 0 {
			skipped++
			return nil
		}
		if *dryRun {
			fmt.Printf("DRY %s (%d referensi)\n", oldURL, count)
			migrated++
			return nil
		}
		newURL, err := media.UploadPath(context.Background(), "produk", path)
		if err != nil {
			failed++
			fmt.Printf("FAIL %s: %v\n", path, err)
			return nil
		}
		if err = db.Model(&entity.ProdukFoto{}).Where("url = ?", oldURL).Update("url", newURL).Error; err != nil {
			_ = media.DeleteURL(context.Background(), newURL)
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
