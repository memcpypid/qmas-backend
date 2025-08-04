package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model/stok_masuk_harian.go
type StokMasukHarian struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Tanggal  time.Time `gorm:"not null;index" json:"tanggal"`
	GudangID uuid.UUID `gorm:"type:uuid;not null;index" json:"gudang_id"`
	ProdukID uuid.UUID `gorm:"type:uuid;not null;index" json:"produk_id"`

	JmlDariPabrik int `gorm:"default:0" json:"jml_dari_pabrik"`
	JmlDariMutasi int `gorm:"default:0" json:"jml_dari_mutasi"`
	ReturKonsumen int `gorm:"default:0" json:"retur_konsumen"`

	Jumlah int `gorm:"default:0" json:"jumlah"`

	StokAkhirBaik  int `gorm:"default:0" json:"stok_akhir_baik"`
	StokAkhirRusak int `gorm:"default:0" json:"stok_akhir_rusak"`
	TotalStokAkhir int `gorm:"default:0" json:"total_stok_akhir"`

	LogsMasuk []LogStokMasuk `gorm:"foreignKey:StokMasukHarianID;references:ID;constraint:OnDelete:CASCADE" json:"logs_masuk"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
