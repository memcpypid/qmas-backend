package model

import "github.com/google/uuid"

type Wilayah struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	NamaWilayah string    `json:"nama_wilayah" gorm:"type:varchar(50);not null;unique"` // Nama Provinsi, harus unik
	KodeWilayah string    `json:"kode_wilayah" gorm:"type:varchar(50);not null"`        // Kode Wilayah
	Daerah      []Daerah  `json:"-" gorm:"foreignKey:WilayahID"`
}
