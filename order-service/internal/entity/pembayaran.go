package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MetodePembayaran struct {
	ID       uuid.UUID                `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Nama     string                   `gorm:"type:varchar(100);not null" json:"nama"`
	Tipe     string                   `gorm:"type:varchar(50);not null" json:"tipe"`
	IsActive bool                     `gorm:"default:true" json:"is_active"`
	Details  []DetailMetodePembayaran `gorm:"foreignKey:MetodeID" json:"details"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DetailMetodePembayaran struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	MetodeID  uuid.UUID `gorm:"type:uuid;not null" json:"metode_id"`
	Label     string    `gorm:"type:varchar(100)" json:"label"`
	Value     string    `gorm:"type:text" json:"value"`
	IsPrimary bool      `gorm:"default:false" json:"is_primary"`
	Url       string    `gorm:"type:text" json:"url"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Pembayaran struct {
	ID      uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;unique" json:"order_id"`

	NomorInvoice     string     `gorm:"not null" json:"nomor_invoice"`
	Tipe             string     `gorm:"not null" json:"tipe"`
	Status           string     `gorm:"type:varchar(50);not null;default:'PENDING'" json:"status"`
	TotalPembayaran  float64    `gorm:"not null" json:"total_bayar"`
	JumlahPembayaran float64    `gorm:"not null" json:"jumlah_bayar"`
	JatuhTempo       *time.Time `json:"jatuh_tempo,omitempty"`

	DetailBayar []DetailPembayaran `gorm:"foreignKey:PembayaranID" json:"detail_bayar"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type DetailPembayaran struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	PembayaranID uuid.UUID `gorm:"type:uuid;not null" json:"pembayaran_id"`
	Status       string    `gorm:"not null;default:'PENDING'" json:"status"`
	JumlahBayar  float64   `gorm:"not null" json:"jumlah_bayar"`
	DetailMetodeID uuid.UUID `gorm:"type:uuid;not null" json:"detail_metode_pembayaran_id"`
	BuktiBayar   string    `json:"bukti_bayar,omitempty"`
	TanggalBayar time.Time `gorm:"not null" json:"tanggal_bayar"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
