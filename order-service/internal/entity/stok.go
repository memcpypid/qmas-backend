package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Minimal stok entity structs for direct DB access in TerimaPurchaseOrder.
// These map to the same tables used by stok-service (shared DB).

type StokMasukHarian struct {
	ID             uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal        time.Time      `gorm:"not null;index"`
	GudangID       uuid.UUID      `gorm:"type:uuid;not null;index"`
	ProdukID       uuid.UUID      `gorm:"type:uuid;not null;index"`
	JmlDariPabrik  int            `gorm:"default:0"`
	JmlDariMutasi  int            `gorm:"default:0"`
	ReturKonsumen  int            `gorm:"default:0"`
	StokAkhirBaik  int            `gorm:"default:0"`
	StokAkhirRusak int            `gorm:"default:0"`
	TotalStokAkhir int            `gorm:"default:0"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

type StokKeluarHarian struct {
	ID              uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal         time.Time      `gorm:"not null;index"`
	GudangID        uuid.UUID      `gorm:"type:uuid;not null;index"`
	ProdukID        uuid.UUID      `gorm:"type:uuid;not null;index"`
	JmlPenjualan    int            `gorm:"default:0"`
	JmlMutasiKeluar int            `gorm:"default:0"`
	CSR             int            `gorm:"default:0"`
	Promo           int            `gorm:"default:0"`
	Rusak           int            `gorm:"default:0"`
	ReturKePabrik   int            `gorm:"default:0"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt `gorm:"index"`
}

type LogStokMasuk struct {
	ID                uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	StokMasukHarianID uuid.UUID  `gorm:"type:uuid;index"`
	Jam               time.Time  `gorm:"not null"`
	TipeMasuk         string     `gorm:"type:varchar(50)"`
	Jumlah            int        `gorm:"not null"`
	Keterangan        string     `gorm:"type:text"`
	UserID            *uuid.UUID `gorm:"type:uuid;index"`
}

type LogStokKeluar struct {
	ID                 uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	StokKeluarHarianID uuid.UUID  `gorm:"type:uuid;index"`
	Jam                time.Time  `gorm:"not null"`
	TipeKeluar         string     `gorm:"type:varchar(50)"`
	Jumlah             int        `gorm:"not null"`
	Keterangan         string     `gorm:"type:text"`
	UserID             *uuid.UUID `gorm:"type:uuid;index"`
}
