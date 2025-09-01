package config

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client
var RedisCtx = context.Background()

func InitRedis() {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),     // e.g. "localhost:6379"
		Password: os.Getenv("REDIS_PASSWORD"), // kosong jika tanpa password
		DB:       0,                           // default DB
	})

	// Ping untuk cek koneksi
	_, err := RedisClient.Ping(RedisCtx).Result()
	if err != nil {
		panic("Gagal koneksi ke Redis: " + err.Error())
	}
}
