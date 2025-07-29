package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogStok struct {
	ID           uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	GudangID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"gudang_id"`
	ProdukID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"produk_id"`
	MutasiStokID *uuid.UUID `gorm:"type:uuid" json:"mutasi_stok_id"`
	Tanggal      time.Time  `gorm:"not null;index" json:"tanggal"`
	Jumlah       int        `gorm:"not null" json:"jumlah"`
	Tipe         string     `gorm:"type:varchar(50);not null" json:"tipe"`
	IsApproved   bool       `gorm:"default:true" json:"is_approved"`
	Keterangan   string     `gorm:"type:text" json:"keterangan"`
	CreatedBy    uuid.UUID  `gorm:"type:uuid" json:"created_by"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
