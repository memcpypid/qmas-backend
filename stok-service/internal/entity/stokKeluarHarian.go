package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StokKeluarHarian struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal  time.Time `gorm:"not null;index:idx_stok_keluar_gudang_produk_tgl,priority:3"`
	GudangID uuid.UUID `gorm:"type:uuid;not null;index:idx_stok_keluar_gudang_produk_tgl,priority:1"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null;index:idx_stok_keluar_gudang_produk_tgl,priority:2"`

	JmlPenjualan    int `gorm:"default:0"`
	JmlMutasiKeluar int `gorm:"default:0"`

	CSR           int `gorm:"default:0"`
	Promo         int `gorm:"default:0"`
	Rusak         int `gorm:"default:0"`
	ReturKePabrik int `gorm:"default:0"`

	LogsKeluar []LogStokKeluar `gorm:"foreignKey:StokKeluarHarianID;references:ID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
