package config

import "os"

type ServiceURLs struct {
	Auth          string
	Berita        string
	Gudang        string
	Notification  string
	Order         string
	Produk        string
	Statistik     string
	Stok          string
	Cart          string
	PurchaseOrder string
	MutasiStok    string
	Minio         string
	MinioBucket   string
}

var Services ServiceURLs

func Load() {
	Services = ServiceURLs{
		Auth:          env("AUTH_SERVICE_URL", "http://localhost:8001"),
		Berita:        env("BERITA_SERVICE_URL", "http://localhost:8002"),
		Gudang:        env("GUDANG_SERVICE_URL", "http://localhost:8003"),
		Notification:  env("NOTIFICATION_SERVICE_URL", "http://localhost:8004"),
		Order:         env("ORDER_SERVICE_URL", "http://localhost:8005"),
		Produk:        env("PRODUK_SERVICE_URL", "http://localhost:8006"),
		Statistik:     env("STATISTIK_SERVICE_URL", "http://localhost:8007"),
		Stok:          env("STOK_SERVICE_URL", "http://localhost:8008"),
		Cart:          env("CART_SERVICE_URL", "http://localhost:8009"),
		PurchaseOrder: env("PURCHASE_ORDER_SERVICE_URL", "http://localhost:8010"),
		MutasiStok:    env("MUTASI_STOK_SERVICE_URL", "http://localhost:8011"),
		Minio:         env("MINIO_URL", "http://localhost:59000"),
		MinioBucket:   env("MINIO_BUCKET", "qmas-media"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
