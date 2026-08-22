package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PurchaseOrder struct {
	ID                uuid.UUID           `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	NomorPO           string              `gorm:"uniqueIndex;not null"`
	NomorFaktur       string              `gorm:"uniqueIndex;null"`
	GudangAsalID      uuid.UUID           `gorm:"type:uuid;not null"`
	GudangTujuanID    uuid.UUID           `gorm:"type:uuid;not null"`
	CreatedByID       uuid.UUID           `gorm:"type:uuid;not null"`
	VerifiedByID      *uuid.UUID          `gorm:"type:uuid"`
	Items             []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE"`
	Tanggal           time.Time           `gorm:"not null"`
	Status            string              `gorm:"type:varchar(50);default:'PENDING'"`
	Catatan           string
	TanggalJatuhTempo *time.Time
	MOU               string `gorm:"type:varchar(50);not null"`
	Keterangan        string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`
}

type PurchaseOrderItem struct {
	ID              uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	PurchaseOrderID uuid.UUID `gorm:"type:uuid;not null"`
	ProdukID        uuid.UUID `gorm:"type:uuid;not null"`
	Jumlah          int       `gorm:"not null"`
	HargaSatuan     float64   `gorm:"not null"`
	TotalHarga      float64   `gorm:"not null"`
	Diskon          *int      `gorm:"type:int"`
}

type SuratJalan struct {
	ID               uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	NomorSurat       string    `gorm:"uniqueIndex;not null"`
	Tanggal          time.Time `gorm:"not null"`
	POID             uuid.UUID `gorm:"type:uuid;not null"`
	Customer         string
	Alamat           string
	Telepon          string
	DibuatOlehID     uuid.UUID `gorm:"type:uuid;not null"`
	Keuangan         *string
	Logistik         *string
	Driver           *string
	CustomerPenerima *string
	Items            []SuratJalanItem `gorm:"foreignKey:SuratJalanID;constraint:OnDelete:CASCADE"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}

type SuratJalanItem struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	SuratJalanID uuid.UUID `gorm:"type:uuid;not null"`
	ProdukID     uuid.UUID `gorm:"type:uuid;not null"`
	Jumlah       int       `gorm:"not null"`
	Satuan       string
	Keterangan   string
}
