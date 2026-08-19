package config

import "github.com/spf13/viper"

type Config struct {
	Port             string
	GinMode          string
	Origin           string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
	RedisAddr        string
	RedisPassword    string
	AESKey           string
	CookieNameAccess string
	GRPCPort         string
	GRPCGudang       string
	GRPCProduk       string
	HTTPGudangURL    string
	HTTPProdukURL    string
	COMMProtocol     string
}

func NewConfig() *Config {
	return &Config{
		Port:             viper.GetString("PORT"),
		GinMode:          viper.GetString("GIN_MODE"),
		Origin:           viper.GetString("ORIGIN"),
		DBHost:           viper.GetString("DB_HOST"),
		DBPort:           viper.GetString("DB_PORT"),
		DBUser:           viper.GetString("DB_USER"),
		DBPassword:       viper.GetString("DB_PASSWORD"),
		DBName:           viper.GetString("DB_NAME"),
		DBSSLMode:        viper.GetString("DB_SSL_MODE"),
		RedisAddr:        viper.GetString("REDIS_ADDR"),
		RedisPassword:    viper.GetString("REDIS_PASSWORD"),
		AESKey:           viper.GetString("AES_KEY"),
		CookieNameAccess: viper.GetString("COOKIE_NAME_ACCESS"),
		GRPCPort:         viper.GetString("GRPC_PORT"),
		GRPCGudang:       viper.GetString("GRPC_GUDANG"),
		GRPCProduk:       viper.GetString("GRPC_PRODUK"),
		HTTPGudangURL:    viper.GetString("HTTP_GUDANG_URL"),
		HTTPProdukURL:    viper.GetString("HTTP_PRODUK_URL"),
		COMMProtocol:     viper.GetString("COMM_PROTOCOL"),
	}
}
