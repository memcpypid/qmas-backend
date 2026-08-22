package entity

import "github.com/google/uuid"

type Wilayah struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	NamaWilayah string    `gorm:"type:varchar(50);not null;unique"`
	KodeWilayah string    `gorm:"type:varchar(50);not null"`
	Daerah      []Daerah  `gorm:"foreignKey:WilayahID"`
}

type Daerah struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	NamaDaerah string    `gorm:"type:varchar(50);not null;unique"`
	KodeDaerah string    `gorm:"type:varchar(50);not null"`
	WilayahID  uuid.UUID `gorm:"type:uuid;not null"`
	Wilayah    *Wilayah  `gorm:"foreignKey:WilayahID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
}
