package entity

import "github.com/google/uuid"

type Wilayah struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	NamaWilayah string    `json:"nama_wilayah" gorm:"type:varchar(50);not null;unique"`
	KodeWilayah string    `json:"kode_wilayah" gorm:"type:varchar(50);not null"`
	Daerah      []Daerah  `json:"-" gorm:"foreignKey:WilayahID"`
}

type Daerah struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	NamaDaerah string    `json:"nama_daerah" gorm:"type:varchar(50);not null;unique"`
	KodeDaerah string    `json:"kode_daerah" gorm:"type:varchar(50);not null"`
	WilayahID  uuid.UUID `json:"-" gorm:"type:uuid;not null"`
	Wilayah    *Wilayah  `json:"-" gorm:"foreignKey:WilayahID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
}
