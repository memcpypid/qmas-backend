package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model/stok_keluar_harian.go
type StokKeluarHarian struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Tanggal  time.Time `gorm:"not null;index" json:"tanggal"`
	GudangID uuid.UUID `gorm:"type:uuid;not null;index" json:"gudang_id"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null;index" json:"produk_id"`

	JmlPenjualan    int `gorm:"default:0" json:"jml_penjualan"`
	JmlMutasiKeluar int `gorm:"default:0" json:"jml_mutasi"`

	CSR           int `gorm:"default:0" json:"csr"`
	Promo         int `gorm:"default:0" json:"promo"`
	Rusak         int `gorm:"default:0" json:"rusak"`
	ReturKePabrik int `gorm:"default:0" json:"retur_ke_pabrik"`

	JumlahKeluar int `gorm:"default:0" json:"jumlah"`

	LogsKeluar []LogStokKeluar `gorm:"foreignKey:StokKeluarHarianID;references:ID;constraint:OnDelete:CASCADE" json:"logs_keluar"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
