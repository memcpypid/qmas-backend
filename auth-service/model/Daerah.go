package model

import "github.com/google/uuid"

type Daerah struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	NamaDaerah string    `json:"nama_daerah" gorm:"type:varchar(50);not null;unique"` // Nama Daerah, harus unik
	KodeDaerah string    `json:"kode_daerah" gorm:"type:varchar(50);not null"`        // Kode Daerah (misalnya '11.01' untuk Aceh Selatan)
	WilayahID  uuid.UUID `json:"-" gorm:"type:bigint;not null"`                       // Foreign Key untuk Wilayah (ID wilayah)
	Wilayah    *Wilayah  `json:"-" gorm:"foreignKey:WilayahID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
}
