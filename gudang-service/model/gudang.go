package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Gudang struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama      string    `gorm:"not null" json:"nama"`
	Alamat    string    `gorm:"not null" json:"alamat"`
	DaerahID  uint      `gorm:"not null" json:"daerah_id"`
	WilayahID uint      `gorm:"not null" json:"wilayah_id"`

	UserIDs []GudangUser `gorm:"many2many:gudang_users;joinForeignKey:GudangID;joinReferences:UserID" json:"user_ids"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Soft delete support
}

type GudangUser struct {
	GudangID  uuid.UUID      `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID      `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
