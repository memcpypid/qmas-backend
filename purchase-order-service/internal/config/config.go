package config

import "github.com/spf13/viper"

type Config struct {
	Port, GinMode                                     string
	DBHost, DBPort, DBUser, DBPassword, DBName, DBSSL string
	Protocol                                          string
	GudangHTTP, ProdukHTTP, StokHTTP                  string
	GudangGRPC, ProdukGRPC, StokGRPC                  string
}

func New() Config {
	return Config{
		Port: viper.GetString("PORT"), GinMode: viper.GetString("GIN_MODE"),
		DBHost: viper.GetString("DB_HOST"), DBPort: viper.GetString("DB_PORT"),
		DBUser: viper.GetString("DB_USER"), DBPassword: viper.GetString("DB_PASSWORD"),
		DBName: viper.GetString("DB_NAME"), DBSSL: viper.GetString("DB_SSL_MODE"),
		Protocol:   viper.GetString("COMM_PROTOCOL"),
		GudangHTTP: viper.GetString("HTTP_GUDANG_URL"), ProdukHTTP: viper.GetString("HTTP_PRODUK_URL"), StokHTTP: viper.GetString("HTTP_STOK_URL"),
		GudangGRPC: viper.GetString("GRPC_GUDANG"), ProdukGRPC: viper.GetString("GRPC_PRODUK"), StokGRPC: viper.GetString("GRPC_STOK"),
	}
}
