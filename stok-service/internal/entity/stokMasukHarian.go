package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StokMasukHarian struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal  time.Time `gorm:"not null;index:idx_stok_masuk_gudang_produk_tgl,priority:3"`
	GudangID uuid.UUID `gorm:"type:uuid;not null;index:idx_stok_masuk_gudang_produk_tgl,priority:1"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null;index:idx_stok_masuk_gudang_produk_tgl,priority:2"`

	JmlDariPabrik int `gorm:"default:0"`
	JmlDariMutasi int `gorm:"default:0"`
	ReturKonsumen int `gorm:"default:0"`

	StokAkhirBaik  int `gorm:"default:0"`
	StokAkhirRusak int `gorm:"default:0"`
	TotalStokAkhir int `gorm:"default:0"`

	LogsMasuk []LogStokMasuk `gorm:"foreignKey:StokMasukHarianID;references:ID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
