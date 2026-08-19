package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PurchaseOrder struct {
	ID             uuid.UUID           `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	NomorPO        string              `gorm:"uniqueIndex;not null" json:"nomor_po"`
	NomorFaktur    string              `gorm:"uniqueIndex;null" json:"nomor_faktur"`
	GudangAsalID   uuid.UUID           `gorm:"type:uuid;not null" json:"gudang_asal_id"`
	GudangTujuanID uuid.UUID           `gorm:"type:uuid;not null" json:"gudang_tujuan_id"`
	CreatedByID    uuid.UUID           `gorm:"type:uuid;not null" json:"created_by_id"`
	VerifiedByID   *uuid.UUID          `gorm:"type:uuid" json:"verified_by_id,omitempty"`
	Items          []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE" json:"items"`
	Tanggal        time.Time           `gorm:"not null" json:"tanggal"`
	Status         string              `gorm:"type:varchar(50);default:'PENDING'" json:"status"`
	Catatan        string              `json:"catatan"`
	TanggalJatuhTempo *time.Time      `json:"tanggal_jatuh_tempo,omitempty"`
	MOU            string              `gorm:"type:varchar(50);not null" json:"mou"`
	Keterangan     string              `json:"keterangan"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
	DeletedAt      gorm.DeletedAt      `gorm:"index" json:"-"`
}

type PurchaseOrderItem struct {
	ID              uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	PurchaseOrderID uuid.UUID `gorm:"type:uuid;not null" json:"purchase_order_id"`
	ProdukID        uuid.UUID `gorm:"type:uuid;not null" json:"produk_id"`
	Jumlah          int       `gorm:"not null" json:"jumlah"`
	HargaSatuan     float64   `gorm:"not null" json:"harga_satuan"`
	TotalHarga      float64   `gorm:"not null" json:"total_harga"`
	Diskon          *int      `gorm:"type:int" json:"diskon,omitempty"`
}

type SuratJalan struct {
	ID               uuid.UUID        `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	NomorSurat       string           `gorm:"uniqueIndex;not null" json:"nomor_surat"`
	Tanggal          time.Time        `gorm:"not null" json:"tanggal"`
	POID             uuid.UUID        `gorm:"type:uuid;not null" json:"po_id"`
	Customer         string           `json:"customer"`
	Alamat           string           `json:"alamat"`
	Telepon          string           `json:"telepon"`
	DibuatOlehID     uuid.UUID        `gorm:"type:uuid;not null" json:"dibuat_oleh_id"`
	Keuangan         *string          `json:"keuangan,omitempty"`
	Logistik         *string          `json:"logistik,omitempty"`
	Driver           *string          `json:"driver,omitempty"`
	CustomerPenerima *string          `json:"customer_penerima,omitempty"`
	Items            []SuratJalanItem `gorm:"foreignKey:SuratJalanID;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	DeletedAt        gorm.DeletedAt   `gorm:"index" json:"-"`
}

type SuratJalanItem struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	SuratJalanID uuid.UUID `gorm:"type:uuid;not null" json:"surat_jalan_id"`
	ProdukID     uuid.UUID `gorm:"type:uuid;not null" json:"produk_id"`
	Jumlah       int       `gorm:"not null" json:"jumlah"`
	Satuan       string    `json:"satuan"`
	Keterangan   string    `json:"keterangan"`
}
