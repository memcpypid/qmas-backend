package config

import "github.com/spf13/viper"

type Config struct{ Port, GinMode, DBHost, DBPort, DBUser, DBPassword, DBName, DBSSL, GudangURL, ProdukURL, StokURL string }

func New() Config {
	return Config{Port: viper.GetString("PORT"), GinMode: viper.GetString("GIN_MODE"), DBHost: viper.GetString("DB_HOST"), DBPort: viper.GetString("DB_PORT"), DBUser: viper.GetString("DB_USER"), DBPassword: viper.GetString("DB_PASSWORD"), DBName: viper.GetString("DB_NAME"), DBSSL: viper.GetString("DB_SSL_MODE"), GudangURL: viper.GetString("HTTP_GUDANG_URL"), ProdukURL: viper.GetString("HTTP_PRODUK_URL"), StokURL: viper.GetString("HTTP_STOK_URL")}
}
