package config

import "github.com/spf13/viper"

type Config struct {
	Port, GinMode, RedisAddr, RedisPassword, GudangURL, ProdukURL, StokURL string
	RedisDB                                                                int
}

func New() Config {
	return Config{Port: viper.GetString("PORT"), GinMode: viper.GetString("GIN_MODE"), RedisAddr: viper.GetString("REDIS_ADDR"), RedisPassword: viper.GetString("REDIS_PASSWORD"), RedisDB: viper.GetInt("REDIS_DB"), GudangURL: viper.GetString("HTTP_GUDANG_URL"), ProdukURL: viper.GetString("HTTP_PRODUK_URL"), StokURL: viper.GetString("HTTP_STOK_URL")}
}
