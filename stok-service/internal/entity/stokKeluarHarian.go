package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StokKeluarHarian struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal  time.Time `gorm:"not null;index"`
	GudangID uuid.UUID `gorm:"type:uuid;not null;index"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null;index"`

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
