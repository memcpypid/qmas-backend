package config

import (
	"context"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var RedisClient *redis.Client
var RedisCtx = context.Background()

func NewRedis(cfg *Config, log *zap.Logger) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       0,
	})
	if _, err := client.Ping(RedisCtx).Result(); err != nil {
		log.Fatal("Gagal koneksi ke Redis", zap.Error(err))
	}
	log.Info("Redis terhubung", zap.String("addr", cfg.RedisAddr))
	RedisClient = client
	return client
}
