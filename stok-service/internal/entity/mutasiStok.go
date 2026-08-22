package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MutasiStok struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Tanggal  time.Time `gorm:"not null"`
	UserID   uuid.UUID `gorm:"type:uuid;index"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null"`

	GudangAsalID           uuid.UUID `gorm:"type:uuid;not null"`
	StokAsalMasukHarianID  uuid.UUID `gorm:"type:uuid;not null"`
	StokAsalKeluarHarianID uuid.UUID `gorm:"type:uuid;not null"`

	GudangTujuanID          uuid.UUID  `gorm:"type:uuid;not null"`
	StokTujuanMasukHarianID *uuid.UUID `gorm:"type:uuid"`

	UserVerifikatorID *uuid.UUID `gorm:"type:uuid"`

	Jumlah     int    `gorm:"not null"`
	Status     string `gorm:"type:varchar(30);default:'PENDING'"`
	Keterangan string `gorm:"type:text"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}
