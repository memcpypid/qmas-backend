package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Produk struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Nama       string    `gorm:"not null"`
	Slug       string    `gorm:"null"`
	Kemasan    string    `gorm:"not null"`
	JumlahIsi  int       `gorm:"not null"`
	Satuan     string    `gorm:"not null;default:'per karton'"`
	KodeSKU    string    `gorm:"not null"`
	Deskripsi  string
	Kategori   string       `gorm:"not null"`
	Harga      float64      `gorm:"not null"`
	FotoProduk []ProdukFoto `gorm:"foreignKey:ProdukID"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

type ProdukFoto struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ProdukID  uuid.UUID `gorm:"type:uuid;not null;index"`
	URL       string    `gorm:"not null"`
	IsUtama   bool      `gorm:"default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
