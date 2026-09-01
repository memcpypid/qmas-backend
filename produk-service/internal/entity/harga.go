package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KategoriHarga struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Nama      string    `gorm:"type:varchar(100);unique;not null"`
	Kode      string    `gorm:"type:varchar(50);unique;not null"`
	Deskripsi string    `gorm:"type:text"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type HargaKategori struct {
	ID           uuid.UUID     `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ProdukID     uuid.UUID     `gorm:"type:uuid;not null"`
	Produk       Produk        `gorm:"foreignKey:ProdukID"`
	KategoriID   uuid.UUID     `gorm:"type:uuid;not null"`
	Kategori     KategoriHarga `gorm:"foreignKey:KategoriID"`
	Harga        float64       `gorm:"not null"`
	Kode         string        `gorm:"type:varchar(50);not null"`
	HargaDefault bool          `gorm:"default:false"`
	GudangID     *uuid.UUID    `gorm:"type:uuid"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
