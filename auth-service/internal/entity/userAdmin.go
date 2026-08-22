package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserAdmin struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Email      string    `gorm:"unique"`
	Password   string
	Role       string
	Verified   bool
	IsAdmin    bool
	LastLogin  *time.Time
	LastLogout *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	DataUser   DataUserAdmin  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type DataUserAdmin struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;unique"`
	NamaDepan    string
	NamaBelakang string
	NoWA         string
	Alamat       string
	Daerah       Daerah    `gorm:"foreignKey:DaerahID"`
	Wilayah      Wilayah   `gorm:"foreignKey:WilayahID"`
	DaerahID     uuid.UUID `gorm:"type:bigint;not null"`
	WilayahID    uuid.UUID `gorm:"type:bigint;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
