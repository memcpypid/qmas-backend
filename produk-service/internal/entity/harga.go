package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KategoriHarga struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama      string    `gorm:"type:varchar(100);unique;not null" json:"nama"`
	Kode      string    `gorm:"type:varchar(50);unique;not null" json:"kode"`
	Deskripsi string    `gorm:"type:text" json:"deskripsi,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HargaKategori struct {
	ID           uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	ProdukID     uuid.UUID      `gorm:"type:uuid;not null" json:"produk_id"`
	Produk       Produk         `gorm:"foreignKey:ProdukID" json:"produk"`
	KategoriID   uuid.UUID      `gorm:"type:uuid;not null" json:"kategori_id"`
	Kategori     KategoriHarga  `gorm:"foreignKey:KategoriID" json:"kategori"`
	Harga        float64        `gorm:"not null" json:"harga"`
	Kode         string         `gorm:"type:varchar(50);not null" json:"kode"`
	HargaDefault bool           `gorm:"default:false" json:"harga_default"`
	GudangID     *uuid.UUID     `gorm:"type:uuid" json:"gudang_id,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
