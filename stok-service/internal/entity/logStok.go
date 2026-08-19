package entity

import (
	"time"

	"github.com/google/uuid"
)

type LogStokMasuk struct {
	ID                uuid.UUID   `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	StokMasukHarianID uuid.UUID   `gorm:"type:uuid;index" json:"stok_masuk_harian_id"`
	Jam               time.Time   `gorm:"not null" json:"jam"`
	TipeMasuk         string      `gorm:"type:varchar(50)" json:"tipe"`
	Jumlah            int         `gorm:"not null" json:"jumlah"`
	Keterangan        string      `gorm:"type:text" json:"keterangan,omitempty"`
	MutasiStokID      *uuid.UUID  `gorm:"type:uuid;index" json:"mutasi_stok_id,omitempty"`
	MutasiStok        *MutasiStok `gorm:"foreignKey:MutasiStokID" json:"mutasi_stok,omitempty"`
	UserID            *uuid.UUID  `gorm:"type:uuid;index" json:"user_id"`
}

type LogStokKeluar struct {
	ID                 uuid.UUID   `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	StokKeluarHarianID uuid.UUID   `gorm:"type:uuid;index" json:"stok_keluar_harian_id"`
	Jam                time.Time   `gorm:"not null" json:"jam"`
	TipeKeluar         string      `gorm:"type:varchar(50)" json:"tipe"`
	Jumlah             int         `gorm:"not null" json:"jumlah"`
	Keterangan         string      `gorm:"type:text" json:"keterangan,omitempty"`
	MutasiStokID       *uuid.UUID  `gorm:"type:uuid;index" json:"mutasi_stok_id,omitempty"`
	MutasiStok         *MutasiStok `gorm:"foreignKey:MutasiStokID" json:"mutasi_stok,omitempty"`
	UserID             *uuid.UUID  `gorm:"type:uuid;index" json:"user_id,omitempty"`
}
