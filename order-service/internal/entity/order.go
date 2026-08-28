package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Order struct {
	ID          uuid.UUID   `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	DataUserID  uuid.UUID   `gorm:"type:uuid;not null"`
	NomorFaktur string      `gorm:"not null;uniqueIndex"`
	AlamatID    uuid.UUID   `gorm:"type:uuid;not null"`
	TotalHarga  float64     `gorm:"not null"`
	Status      string      `gorm:"type:varchar(50);not null;default:'PENDING'"`
	OrderItems  []OrderItem `gorm:"foreignKey:OrderID"`
	Pembayaran  Pembayaran  `gorm:"foreignKey:OrderID"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type OrderItem struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	OrderID    uuid.UUID `gorm:"type:uuid;not null"`
	ProdukID   uuid.UUID `gorm:"type:uuid;not null"`
	GudangID   uuid.UUID `gorm:"type:uuid;not null"`
	Jumlah     int       `gorm:"not null"`
	Harga      float64   `gorm:"not null"`
	NamaProduk string    `gorm:"type:varchar(255);not null;default:''"`
	KodeSKU    string    `gorm:"type:varchar(100);not null;default:''"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type AlamatUser struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserDataID uuid.UUID `gorm:"type:uuid;not null"`
	Label      string
	Detail     string
	IsDefault  bool
	DaerahID   uuid.UUID `gorm:"type:uuid;not null"`
	WilayahID  uuid.UUID `gorm:"type:uuid;not null"`
	Latitude   *float64  `gorm:"type:decimal(10,8)"`
	Longitude  *float64  `gorm:"type:decimal(11,8)"`
	FotoAlamat *string

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
