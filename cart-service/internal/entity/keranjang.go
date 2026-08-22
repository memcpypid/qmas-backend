package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Keranjang struct {
	ID       uuid.UUID       `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID   uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_user_gudang"`
	GudangID uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_user_gudang"`
	Items    []KeranjangItem `gorm:"foreignKey:KeranjangID"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type KeranjangItem struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	KeranjangID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_produk"`
	ProdukID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_produk"`
	Quantity    int       `gorm:"not null;default:1"`
	Harga       float64   `gorm:"not null"`
	Subtotal    float64   `gorm:"not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
