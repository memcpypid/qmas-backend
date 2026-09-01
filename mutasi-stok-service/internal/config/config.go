package config

import "github.com/spf13/viper"

type Config struct {
	Port, GinMode                                     string
	DBHost, DBPort, DBUser, DBPassword, DBName, DBSSL string
	Protocol                                          string
	GudangURL, ProdukURL, StokURL                     string
	GudangGRPC, ProdukGRPC, StokGRPC                  string
}

func New() Config {
	return Config{
		Port: viper.GetString("PORT"), GinMode: viper.GetString("GIN_MODE"),
		DBHost: viper.GetString("DB_HOST"), DBPort: viper.GetString("DB_PORT"),
		DBUser: viper.GetString("DB_USER"), DBPassword: viper.GetString("DB_PASSWORD"),
		DBName: viper.GetString("DB_NAME"), DBSSL: viper.GetString("DB_SSL_MODE"),
		Protocol:   viper.GetString("COMM_PROTOCOL"),
		GudangURL:  viper.GetString("HTTP_GUDANG_URL"),
		ProdukURL:  viper.GetString("HTTP_PRODUK_URL"),
		StokURL:    viper.GetString("HTTP_STOK_URL"),
		GudangGRPC: viper.GetString("GRPC_GUDANG"),
		ProdukGRPC: viper.GetString("GRPC_PRODUK"),
		StokGRPC:   viper.GetString("GRPC_STOK"),
	}
}
