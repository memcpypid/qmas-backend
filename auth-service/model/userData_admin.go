package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DataUserAdmin struct {
	ID           uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"user_data_id"`
	UserID       uuid.UUID      `gorm:"type:uuid;not null;unique" json:"userId"` // One-to-One
	NamaDepan    string         `json:"nama_depan"`
	NamaBelakang string         `json:"nama_belakang"`
	NoWA         string         `json:"no_wa"`
	Alamat       string         `json:"alamat"`
	Daerah       Daerah         `gorm:"foreignKey:DaerahID" json:"daerah"`
	Wilayah      Wilayah        `gorm:"foreignKey:WilayahID" json:"wilayah"`
	DaerahID     uuid.UUID      `gorm:"type:bigint;not null" json:"daerah_id"`  // Foreign Key ke Daerah
	WilayahID    uuid.UUID      `gorm:"type:bigint;not null" json:"wilayah_id"` // Foreign Key ke Wilayah
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
