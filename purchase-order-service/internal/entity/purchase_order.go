package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusDiajukan  Status = "PENDING"
	StatusDisetujui Status = "DIPROSES"
	StatusDitolak   Status = "DITOLAK"
	StatusDisiapkan Status = "DIPROSES"
	StatusDikirim   Status = "DIKIRIM"
	StatusDiterima  Status = "DITERIMA"
	StatusSelesai   Status = "SELESAI"
)

type PurchaseOrder struct {
	ID                uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	NomorPO           string              `gorm:"uniqueIndex;not null" json:"nomor_po"`
	NomorFaktur       string              `gorm:"uniqueIndex" json:"nomor_faktur"`
	GudangPemintaID   uuid.UUID           `gorm:"type:uuid;not null;index" json:"gudang_asal_id"`
	GudangPemasokID   uuid.UUID           `gorm:"type:uuid;not null;index" json:"gudang_tujuan_id"`
	GudangAsal        *GudangInfo         `gorm:"-" json:"gudang_asal,omitempty"`
	GudangTujuan      *GudangInfo         `gorm:"-" json:"gudang_tujuan,omitempty"`
	TipePO            string              `gorm:"type:varchar(50);not null" json:"tipe_po"`
	CreatedByID       uuid.UUID           `gorm:"type:uuid;not null" json:"created_by_id"`
	ApprovedByID      *uuid.UUID          `gorm:"type:uuid" json:"approved_by_id,omitempty"`
	Status            Status              `gorm:"type:varchar(30);not null;index" json:"status"`
	Catatan           string              `json:"catatan"`
	MOU               string              `gorm:"type:varchar(50);not null;default:'BELUM BAYAR'" json:"mou"`
	Keterangan        string              `json:"keterangan"`
	TanggalJatuhTempo *time.Time          `json:"tanggal_jatuh_tempo,omitempty"`
	Items             []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE" json:"items"`
	Histories         []StatusHistory     `gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE" json:"histories,omitempty"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
	DeletedAt         gorm.DeletedAt      `gorm:"index" json:"-"`
}

type PurchaseOrderItem struct {
	ID              uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	PurchaseOrderID uuid.UUID   `gorm:"type:uuid;not null;index" json:"purchase_order_id"`
	ProdukID        uuid.UUID   `gorm:"type:uuid;not null" json:"produk_id"`
	Produk          *ProdukInfo `gorm:"-" json:"produk,omitempty"`
	Jumlah          int         `gorm:"not null;check:jumlah > 0" json:"jumlah"`
	HargaSatuan     float64     `gorm:"not null;default:0" json:"harga_satuan"`
	Diskon          int         `gorm:"not null;default:0" json:"diskon"`
	TotalHarga      float64     `gorm:"not null;default:0" json:"total_harga"`
}

type GudangInfo struct {
	ID    string `json:"id"`
	Nama  string `json:"nama"`
	Tipe  string `json:"tipe"`
	Aktif bool   `json:"aktif"`
}

type ProdukInfo struct {
	ID    string  `json:"id"`
	Nama  string  `json:"nama"`
	Harga float64 `json:"harga"`
}

type StatusHistory struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PurchaseOrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"purchase_order_id"`
	FromStatus      Status    `gorm:"type:varchar(30)" json:"from_status"`
	ToStatus        Status    `gorm:"type:varchar(30);not null" json:"to_status"`
	ActorID         uuid.UUID `gorm:"type:uuid;not null" json:"actor_id"`
	Catatan         string    `json:"catatan"`
	CreatedAt       time.Time `json:"created_at"`
}

func (PurchaseOrder) TableName() string     { return "po_purchase_orders" }
func (PurchaseOrderItem) TableName() string { return "po_purchase_order_items" }
func (StatusHistory) TableName() string     { return "po_status_histories" }

type SuratJalan struct {
	ID               uuid.UUID        `gorm:"type:uuid;primaryKey" json:"id"`
	NomorSurat       string           `gorm:"uniqueIndex;not null" json:"nomor_surat"`
	Tanggal          time.Time        `gorm:"not null" json:"tanggal"`
	POID             uuid.UUID        `gorm:"type:uuid;not null;index" json:"po_id"`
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
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	SuratJalanID uuid.UUID `gorm:"type:uuid;not null;index" json:"surat_jalan_id"`
	ProdukID     uuid.UUID `gorm:"type:uuid;not null" json:"produk_id"`
	Jumlah       int       `gorm:"not null" json:"jumlah"`
	Satuan       string    `json:"satuan"`
	Keterangan   string    `json:"keterangan"`
}

func (SuratJalan) TableName() string     { return "po_surat_jalans" }
func (SuratJalanItem) TableName() string { return "po_surat_jalan_items" }
