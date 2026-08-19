package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Gudang struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama      string         `gorm:"not null" json:"nama"`
	Slug      string         `gorm:"null" json:"slug"`
	Alamat    string         `gorm:"not null" json:"alamat"`
	Tipe      string         `gorm:"type:varchar(50);not null;default:'MARKETING'" json:"tipe"`
	DaerahID  uuid.UUID      `gorm:"not null" json:"daerah_id"`
	WilayahID uuid.UUID      `gorm:"not null" json:"wilayah_id"`
	UserIDs   []GudangUser   `gorm:"foreignKey:GudangID" json:"user_ids"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Aktif     bool           `json:"aktif"`
}

type GudangUser struct {
	GudangID  uuid.UUID `gorm:"type:uuid;not null;constraint:OnDelete:CASCADE" json:"gudang_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uni_user_per_gudang" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
