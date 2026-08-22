package entity

import (
	"time"

	"github.com/google/uuid"
)

type LogStokMasuk struct {
	ID                uuid.UUID   `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	StokMasukHarianID uuid.UUID   `gorm:"type:uuid;index"`
	Jam               time.Time   `gorm:"not null"`
	TipeMasuk         string      `gorm:"type:varchar(50)"`
	Jumlah            int         `gorm:"not null"`
	Keterangan        string      `gorm:"type:text"`
	MutasiStokID      *uuid.UUID  `gorm:"type:uuid;index"`
	MutasiStok        *MutasiStok `gorm:"foreignKey:MutasiStokID"`
	UserID            *uuid.UUID  `gorm:"type:uuid;index"`
}

type LogStokKeluar struct {
	ID                 uuid.UUID   `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	StokKeluarHarianID uuid.UUID   `gorm:"type:uuid;index"`
	Jam                time.Time   `gorm:"not null"`
	TipeKeluar         string      `gorm:"type:varchar(50)"`
	Jumlah             int         `gorm:"not null"`
	Keterangan         string      `gorm:"type:text"`
	MutasiStokID       *uuid.UUID  `gorm:"type:uuid;index"`
	MutasiStok         *MutasiStok `gorm:"foreignKey:MutasiStokID"`
	UserID             *uuid.UUID  `gorm:"type:uuid;index"`
}
