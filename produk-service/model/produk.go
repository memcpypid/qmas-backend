package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Produk struct {
	ID         uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama       string         `gorm:"not null" json:"nama"`                        // Contoh: Q-Mas M
	Kemasan    string         `gorm:"not null" json:"kemasan"`                     // Contoh: 120 ML
	JumlahIsi  int            `gorm:"not null" json:"jumlah_isi"`                  // Contoh: 48
	Satuan     string         `gorm:"not null;default:'per karton'" json:"satuan"` // per karton, per galon, dll
	KodeSKU    string         `gorm:"unique;not null" json:"kode_sku"`
	Deskripsi  string         `json:"deskripsi"`
	Kategori   string         `gorm:"not null" json:"kategori"` // Misal: air-mineral, galon, kemasan
	Harga      float64        `gorm:"not null" json:"harga"`
	FotoProduk []ProdukFoto   `gorm:"foreignKey:ProdukID" json:"foto_produk"` // Relasi ke FotoProduk
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
type ProdukFoto struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	ProdukID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"produk_id"`
	URL       string         `gorm:"not null" json:"url"`           // path ke gambar, misal: /uploads/produk/abc.jpg
	IsUtama   bool           `gorm:"default:false" json:"is_utama"` // true jika ini gambar utama
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
