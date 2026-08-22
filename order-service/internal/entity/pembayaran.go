package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MetodePembayaran struct {
	ID       uuid.UUID                `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Nama     string                   `gorm:"type:varchar(100);not null"`
	Tipe     string                   `gorm:"type:varchar(50);not null"`
	IsActive bool                     `gorm:"default:true"`
	Details  []DetailMetodePembayaran `gorm:"foreignKey:MetodeID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type DetailMetodePembayaran struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	MetodeID  uuid.UUID `gorm:"type:uuid;not null"`
	Label     string    `gorm:"type:varchar(100)"`
	Value     string    `gorm:"type:text"`
	IsPrimary bool      `gorm:"default:false"`
	Url       string    `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type Pembayaran struct {
	ID      uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;unique"`

	NomorInvoice     string  `gorm:"not null"`
	Tipe             string  `gorm:"not null"`
	Status           string  `gorm:"type:varchar(50);not null;default:'PENDING'"`
	TotalPembayaran  float64 `gorm:"not null"`
	JumlahPembayaran float64 `gorm:"not null"`
	JatuhTempo       *time.Time

	DetailBayar []DetailPembayaran `gorm:"foreignKey:PembayaranID"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type DetailPembayaran struct {
	ID             uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	PembayaranID   uuid.UUID `gorm:"type:uuid;not null"`
	Status         string    `gorm:"not null;default:'PENDING'"`
	JumlahBayar    float64   `gorm:"not null"`
	DetailMetodeID uuid.UUID `gorm:"type:uuid;not null"`
	BuktiBayar     string
	TanggalBayar   time.Time `gorm:"not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
