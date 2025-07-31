package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StokGudang struct {
	ID          uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	GudangID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"gudang_id"`
	ProdukID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"produk_id"`
	Jumlah      int            `gorm:"not null;default:0" json:"jumlah"`
	JumlahRusak int            `gorm:"not null;default:0" json:"jumlah_rusak"`
	MinimumStok int            `gorm:"default:0" json:"minimum_stok"`
	MaximumStok int            `gorm:"default:0" json:"maximum_stok"`
	IsAktif     bool           `gorm:"default:true" json:"is_aktif"`
	
	UpdatedBy   uuid.UUID      `gorm:"type:uuid" json:"updated_by"`
	
	UpdatedAt   time.Time      `json:"updated_at"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
