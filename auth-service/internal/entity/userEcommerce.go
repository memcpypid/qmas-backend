package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserEcommerce struct {
	ID                 uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Email              string    `gorm:"unique"`
	Password           string
	Role               string
	Verified           bool
	VerificationToken  string `gorm:"type:varchar(255);uniqueIndex"`
	ResetPasswordToken string `gorm:"type:varchar(255);uniqueIndex"`
	TokenExpiredAt     *time.Time
	LastLogin          *time.Time
	LastLogout         *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          gorm.DeletedAt    `gorm:"index"`
	DataUser           DataUserEcommerce `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	KategoriHargaID    *uuid.UUID        `gorm:"type:uuid"`
	GudangID           *uuid.UUID        `gorm:"type:uuid"`
}

type DataUserEcommerce struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;unique"`
	NamaDepan    string
	NamaBelakang string
	NoWA         string
	Alamat       string
	Daerah       Daerah       `gorm:"foreignKey:DaerahID"`
	Wilayah      Wilayah      `gorm:"foreignKey:WilayahID"`
	DaerahID     uuid.UUID    `gorm:"type:bigint;not null"`
	WilayahID    uuid.UUID    `gorm:"type:bigint;not null"`
	Agent        *Agen        `gorm:"foreignKey:UserDataID"`
	Distributor  *Distributor `gorm:"foreignKey:UserDataID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

type Agen struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserDataID uuid.UUID `gorm:"type:uuid;not null;unique"`
	NamaAgen   string
	AlamatAgen string
}

type Distributor struct {
	ID                uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserDataID        uuid.UUID `gorm:"type:uuid;not null;unique"`
	NamaDepan         string
	AlamatDistributor string
}
