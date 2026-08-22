package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Gudang struct {
	ID        uuid.UUID    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Nama      string       `gorm:"not null"`
	Slug      string       `gorm:"null"`
	Alamat    string       `gorm:"not null"`
	Tipe      string       `gorm:"type:varchar(50);not null;default:'MARKETING'"`
	DaerahID  uuid.UUID    `gorm:"not null"`
	WilayahID uuid.UUID    `gorm:"not null"`
	UserIDs   []GudangUser `gorm:"foreignKey:GudangID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Aktif     bool
}

type GudangUser struct {
	GudangID  uuid.UUID `gorm:"type:uuid;not null;constraint:OnDelete:CASCADE"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uni_user_per_gudang"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
