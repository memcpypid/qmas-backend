package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Keranjang struct {
	ID       uuid.UUID       `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	UserID   uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_user_gudang" json:"user_id"`
	GudangID uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_user_gudang" json:"gudang_id"`
	Items    []KeranjangItem `gorm:"foreignKey:KeranjangID" json:"items"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type KeranjangItem struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	KeranjangID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_produk" json:"keranjang_id"`
	ProdukID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_keranjang_produk" json:"produk_id"`
	Quantity    int       `gorm:"not null;default:1" json:"quantity"`
	Harga       float64   `gorm:"not null" json:"harga"`
	Subtotal    float64   `gorm:"not null" json:"subtotal"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
