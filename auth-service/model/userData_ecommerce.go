package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DataUserEcommerce struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"user_data_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;unique" json:"userId"`
	NamaDepan    string    `json:"nama_depan"`
	NamaBelakang string    `json:"nama_belakang"`
	NoWA         string    `json:"no_wa"`
	Alamat       string    `json:"alamat"`
	Daerah       Daerah    `gorm:"foreignKey:DaerahID" json:"daerah"`
	Wilayah      Wilayah   `gorm:"foreignKey:WilayahID" json:"wilayah"`
	DaerahID     uuid.UUID `gorm:"type:bigint;not null" json:"daerah_id"`
	WilayahID    uuid.UUID `gorm:"type:bigint;not null" json:"wilayah_id"`

	Agent       *Agen        `gorm:"foreignKey:UserDataID" json:"agent,omitempty"`
	Distributor *Distributor `gorm:"foreignKey:UserDataID" json:"distributor,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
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
