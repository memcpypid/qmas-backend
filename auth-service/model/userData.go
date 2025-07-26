package model

import (
	"github.com/google/uuid"
)

type DataUser struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;unique"` // One-to-One
	NamaDepan    string
	NamaBelakang string
	NoWA         string
	Alamat       string
	DaerahID     uint    `json:"daerahId" gorm:"type:bigint;not null"` // Foreign Key ke Daerah (wajib)
	Daerah       Daerah  `json:"daerah" gorm:"foreignKey:DaerahID"`
	WilayahID    uint    `json:"wilayahId" gorm:"type:bigint;not null"` // Foreign Key ke Wilayah (wajib)
	Wilayah      Wilayah `json:"wilayah" gorm:"foreignKey:WilayahID"`
}
