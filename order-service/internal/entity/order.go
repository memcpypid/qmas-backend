package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Order struct {
	ID          uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	DataUserID  uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	NomorFaktur string     `gorm:"not null" json:"nomor_faktur"`
	AlamatID    uuid.UUID  `gorm:"type:uuid;not null" json:"alamat_id"`
	TotalHarga  float64    `gorm:"not null" json:"total_harga"`
	Status      string     `gorm:"type:varchar(50);not null;default:'PENDING'" json:"status"`
	OrderItems  []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
	Pembayaran  Pembayaran  `gorm:"foreignKey:OrderID" json:"pembayaran"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type OrderItem struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	OrderID  uuid.UUID `gorm:"type:uuid;not null" json:"order_id"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null" json:"produk_id"`
	GudangID uuid.UUID `gorm:"type:uuid;not null" json:"gudang_id"`
	Jumlah   int       `gorm:"not null" json:"jumlah"`
	Harga    float64   `gorm:"not null" json:"harga"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Keranjang struct {
	ID       uuid.UUID       `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	UserID   uuid.UUID       `gorm:"type:uuid;not null;index" json:"user_id"`
	GudangID uuid.UUID       `gorm:"type:uuid;not null;index" json:"gudang_id"`
	Items    []KeranjangItem `gorm:"foreignKey:KeranjangID" json:"items"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type KeranjangItem struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	KeranjangID uuid.UUID `gorm:"type:uuid;not null;index" json:"keranjang_id"`
	ProdukID    uuid.UUID `gorm:"type:uuid;not null;index" json:"produk_id"`
	Quantity    int       `gorm:"not null;default:1" json:"quantity"`
	Harga       float64   `gorm:"not null" json:"harga"`
	Subtotal    float64   `gorm:"not null" json:"subtotal"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AlamatUser struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	UserDataID uuid.UUID `gorm:"type:uuid;not null" json:"user_data_id"`
	Label      string    `json:"label"`
	Detail     string    `json:"detail"`
	IsDefault  bool      `json:"is_default"`
	DaerahID   uuid.UUID `gorm:"type:uuid;not null" json:"daerah_id"`
	WilayahID  uuid.UUID `gorm:"type:uuid;not null" json:"wilayah_id"`
	Latitude   *float64  `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude  *float64  `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	FotoAlamat *string   `json:"foto_alamat,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
