package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserEcommerce struct {
	ID                 uuid.UUID         `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Email              string            `gorm:"unique" json:"email"`
	Password           string            `json:"-"`
	Role               string            `json:"role"`
	Verified           bool              `json:"verified"`
	VerificationToken  string            `gorm:"type:varchar(255);uniqueIndex" json:"-"`
	ResetPasswordToken string            `gorm:"type:varchar(255);uniqueIndex" json:"-"`
	TokenExpiredAt     *time.Time        `json:"token_expired_at,omitempty"`
	LastLogin          *time.Time        `json:"last_login,omitempty"`
	LastLogout         *time.Time        `json:"last_logout,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	DeletedAt       gorm.DeletedAt    `gorm:"index" json:"-"`
	DataUser        DataUserEcommerce `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"data_user"`
	KategoriHargaID *uuid.UUID        `gorm:"type:uuid" json:"kategori_harga_id,omitempty"`
	GudangID        *uuid.UUID        `gorm:"type:uuid" json:"gudang_id,omitempty"`
}

type DataUserEcommerce struct {
	ID           uuid.UUID    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"user_data_id"`
	UserID       uuid.UUID    `gorm:"type:uuid;not null;unique" json:"userId"`
	NamaDepan    string       `json:"nama_depan"`
	NamaBelakang string       `json:"nama_belakang"`
	NoWA         string       `json:"no_wa"`
	Alamat       string       `json:"alamat"`
	Daerah       Daerah       `gorm:"foreignKey:DaerahID" json:"daerah"`
	Wilayah      Wilayah      `gorm:"foreignKey:WilayahID" json:"wilayah"`
	DaerahID     uuid.UUID    `gorm:"type:bigint;not null" json:"daerah_id"`
	WilayahID    uuid.UUID    `gorm:"type:bigint;not null" json:"wilayah_id"`
	Agent        *Agen        `gorm:"foreignKey:UserDataID" json:"agent,omitempty"`
	Distributor  *Distributor `gorm:"foreignKey:UserDataID" json:"distributor,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Agen struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"agent_id"`
	UserDataID uuid.UUID `gorm:"type:uuid;not null;unique" json:"user_data_id"`
	NamaAgen   string    `json:"nama_agen"`
	AlamatAgen string    `json:"alamat"`
}

type Distributor struct {
	ID                uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"distributor_id"`
	UserDataID        uuid.UUID `gorm:"type:uuid;not null;unique" json:"user_data_id"`
	NamaDepan         string    `json:"nama_distributor"`
	AlamatDistributor string    `json:"alamat"`
}
