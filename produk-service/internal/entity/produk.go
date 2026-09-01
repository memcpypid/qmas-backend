package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Produk struct {
	ID         uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama       string         `gorm:"not null" json:"nama"`
	Slug       string         `gorm:"null" json:"slug"`
	Kemasan    string         `gorm:"not null" json:"kemasan"`
	JumlahIsi  int            `gorm:"not null" json:"jumlah_isi"`
	Satuan     string         `gorm:"not null;default:'karton'" json:"satuan"`
	KodeSKU    string         `gorm:"not null" json:"kode_sku"`
	Deskripsi  string         `json:"deskripsi"`
	Kategori   string         `gorm:"not null" json:"kategori"`
	Harga      float64        `gorm:"not null" json:"harga"`
	FotoProduk []ProdukFoto   `gorm:"foreignKey:ProdukID" json:"foto_produk"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type ProdukFoto struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	ProdukID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"produk_id"`
	URL       string         `gorm:"not null" json:"url"`
	IsUtama   bool           `gorm:"default:false" json:"is_utama"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type KategoriProduk struct {
	NamaKategori string         `gorm:"not null" json:"nama_kategori"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type SatuanProduk struct {
	NamaSatuan string         `gorm:"not null" json:"nama_satuan"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type KemasanProduk struct {
	NamaKemasan string         `gorm:"not null" json:"nama_kemasan"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
