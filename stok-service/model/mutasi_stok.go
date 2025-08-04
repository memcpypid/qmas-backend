package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MutasiStok struct {
	ID                uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Tanggal           time.Time      `gorm:"not null" json:"tanggal"`
	UserID            uuid.UUID      `gorm:"type:uuid;index" json:"user_id"` // yang mengajukan
	GudangAsalID      uuid.UUID      `gorm:"type:uuid;not null" json:"gudang_asal_id"`
	GudangTujuanID    uuid.UUID      `gorm:"type:uuid;not null" json:"gudang_tujuan_id"`
	ProdukID          uuid.UUID      `gorm:"type:uuid;not null" json:"produk_id"`
	Jumlah            int            `gorm:"not null" json:"jumlah"`
	Status            string         `gorm:"type:varchar(30);default:'PENDING'" json:"status"`
	Keterangan        string         `gorm:"type:text" json:"keterangan,omitempty"`
	UserVerifikatorID *uuid.UUID     `gorm:"type:uuid" json:"user_verifikator_id,omitempty"` // << tambahan
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
