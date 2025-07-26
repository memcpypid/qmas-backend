package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Produk struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama      string         `gorm:"not null" json:"nama"`
	KodeSKU   string         `gorm:"unique;not null" json:"kode_sku"`
	Deskripsi string         `json:"deskripsi"`
	Kategori  string         `json:"kategori"`
	Harga     float64        `gorm:"not null" json:"harga"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
