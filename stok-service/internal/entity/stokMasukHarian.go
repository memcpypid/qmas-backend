package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StokMasukHarian struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal  time.Time `gorm:"not null;index"`
	GudangID uuid.UUID `gorm:"type:uuid;not null;index"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null;index"`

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
