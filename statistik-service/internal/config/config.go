package config

import "github.com/spf13/viper"

type Config struct {
	Port             string
	GinMode          string
	Origin           string
	CookieNameAccess string
	// URL service lain — statistik-service TIDAK punya tabel/DB sendiri,
	// murni agregasi data dari service lain via HTTP (lihat internal/client).
	GudangURL string
	ProdukURL string
	StokURL   string
	OrderURL  string
	MutasiURL string
}

func NewConfig() *Config {
	return &Config{
		Port:             viper.GetString("PORT"),
		GinMode:          viper.GetString("GIN_MODE"),
		Origin:           viper.GetString("ORIGIN"),
		CookieNameAccess: viper.GetString("COOKIE_NAME_ACCESS"),
		GudangURL:        viper.GetString("HTTP_GUDANG_URL"),
		ProdukURL:        viper.GetString("HTTP_PRODUK_URL"),
		StokURL:          viper.GetString("HTTP_STOK_URL"),
		OrderURL:         viper.GetString("HTTP_ORDER_URL"),
		MutasiURL:        viper.GetString("HTTP_MUTASI_STOK_URL"),
	}
}
