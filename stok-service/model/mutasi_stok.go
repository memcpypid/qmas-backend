package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// type MutasiStok struct {
// 	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
// 	Tanggal  time.Time `gorm:"not null" json:"tanggal"`
// 	UserID   uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
// 	ProdukID uuid.UUID `gorm:"type:uuid;not null" json:"produk_id"`

// 	GudangAsalID           uuid.UUID `gorm:"type:uuid;not null" json:"gudang_asal_id"`
// 	StokAsalMasukHarianID  uuid.UUID `gorm:"type:uuid;not null" json:"stok_asal_harian_masuk_id"`
// 	StokAsalKeluarHarianID uuid.UUID `gorm:"type:uuid;not null" json:"stok_asal_harian_keluar_id"`

// 	GudangTujuanID           uuid.UUID  `gorm:"type:uuid;not null" json:"gudang_tujuan_id,omitempty"`
// 	StokTujuanMasukHarianID  *uuid.UUID `gorm:"type:uuid" json:"stok_tujuan_harian_masuk_id,omitempty"`
// 	StokTujuanKeluarHarianID *uuid.UUID `gorm:"type:uuid" json:"stok_tujuan_harian_harian_id,omitempty"`
// 	UserVerifikatorID        *uuid.UUID `gorm:"type:uuid" json:"user_verifikator_id,omitempty"`

//		Jumlah     int            `gorm:"not null" json:"jumlah"`
//		Status     string         `gorm:"type:varchar(30);default:'PENDING'" json:"status"`
//		Keterangan string         `gorm:"type:text" json:"keterangan,omitempty"`
//		CreatedAt  time.Time      `json:"created_at"`
//		UpdatedAt  time.Time      `json:"updated_at"`
//		DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
//	}
type MutasiStok struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Tanggal  time.Time `gorm:"not null" json:"tanggal"`
	UserID   uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null" json:"produk_id"`

	GudangAsalID           uuid.UUID `gorm:"type:uuid;not null" json:"gudang_asal_id"`
	StokAsalMasukHarianID  uuid.UUID `gorm:"type:uuid;not null" json:"stok_asal_harian_masuk_id"`
	StokAsalKeluarHarianID uuid.UUID `gorm:"type:uuid;not null" json:"stok_asal_harian_keluar_id"`

	GudangTujuanID          uuid.UUID  `gorm:"type:uuid;not null" json:"gudang_tujuan_id"`
	StokTujuanMasukHarianID *uuid.UUID `gorm:"type:uuid" json:"stok_tujuan_harian_masuk_id,omitempty"`

	UserVerifikatorID *uuid.UUID `gorm:"type:uuid" json:"user_verifikator_id,omitempty"`

	Jumlah     int            `gorm:"not null" json:"jumlah"`
	Status     string         `gorm:"type:varchar(30);default:'PENDING'" json:"status"`
	Keterangan string         `gorm:"type:text" json:"keterangan"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
