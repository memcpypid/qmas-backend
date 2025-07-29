package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MutasiStok struct {
	ID                uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	KodeMutasi        string         `gorm:"type:varchar(100);uniqueIndex" json:"kode_mutasi"` // e.g. MUT-20250729-0001
	ProdukID          uuid.UUID      `gorm:"type:uuid;not null" json:"produk_id"`
	GudangAsalID      uuid.UUID      `gorm:"type:uuid;not null" json:"gudang_asal_id"`
	GudangTujuanID    uuid.UUID      `gorm:"type:uuid;not null" json:"gudang_tujuan_id"`
	Jumlah            int            `gorm:"not null" json:"jumlah"`
	Status            string         `gorm:"type:varchar(20);default:'PENDING'" json:"status"` // PENDING, DITERIMA, DITOLAK
	Catatan           string         `gorm:"type:text" json:"catatan"`
	CreatedBy         uuid.UUID      `gorm:"type:uuid" json:"created_by"`
	VerifiedBy        *uuid.UUID     `gorm:"type:uuid" json:"verified_by"` // admin gudang tujuan
	TanggalVerifikasi *time.Time     `json:"tanggal_verifikasi,omitempty"` // kapan disetujui
	TanggalDikirim    *time.Time     `json:"tanggal_dikirim,omitempty"`
	TanggalDiterima   *time.Time     `json:"tanggal_diterima,omitempty"`
	AlasanPenolakan   string         `gorm:"type:text" json:"alasan_penolakan,omitempty"`
	
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
