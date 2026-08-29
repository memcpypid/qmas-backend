package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StatusPending  = "PENDING"
	StatusDiproses = "DIPROSES"
	StatusDikirim  = "DIKIRIM"
	StatusDiterima = "DITERIMA"
	StatusDitolak  = "DITOLAK"
)

type MutasiStok struct {
	ID                      uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Tanggal                 time.Time      `gorm:"not null;index" json:"tanggal"`
	UserID                  uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	ProdukID                uuid.UUID      `gorm:"type:uuid;not null;index" json:"produk_id"`
	GudangAsalID            uuid.UUID      `gorm:"type:uuid;not null;index" json:"gudang_asal_id"`
	StokAsalMasukHarianID   uuid.UUID      `gorm:"type:uuid;not null" json:"stok_asal_harian_masuk_id"`
	StokAsalKeluarHarianID  uuid.UUID      `gorm:"type:uuid;not null" json:"stok_asal_harian_keluar_id"`
	GudangTujuanID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"gudang_tujuan_id"`
	StokTujuanMasukHarianID *uuid.UUID     `gorm:"type:uuid" json:"stok_tujuan_harian_masuk_id,omitempty"`
	UserVerifikatorID       *uuid.UUID     `gorm:"type:uuid" json:"user_verifikator_id,omitempty"`
	Jumlah                  int            `gorm:"not null;check:jumlah > 0" json:"jumlah"`
	Status                  string         `gorm:"type:varchar(30);not null;index" json:"status"`
	Keterangan              string         `gorm:"type:text" json:"keterangan"`
	CreatedAt               time.Time      `json:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at"`
	DeletedAt               gorm.DeletedAt `gorm:"index" json:"-"`
}

func (MutasiStok) TableName() string { return "mutasi_stoks" }

type GudangInfo struct {
	ID        string `json:"id"`
	Nama      string `json:"nama"`
	Alamat    string `json:"alamat"`
	Tipe      string `json:"tipe"`
	WilayahID string `json:"wilayah_id"`
	Aktif     bool   `json:"aktif"`
}
type ProdukInfo struct {
	ID      string  `json:"id"`
	Nama    string  `json:"nama"`
	Kemasan string  `json:"kemasan"`
	Satuan  string  `json:"satuan"`
	Harga   float64 `json:"harga"`
}
type ListResult struct {
	Produk      *ProdukInfo `json:"produk,omitempty"`
	Mutasi      MutasiStok  `json:"mutasi"`
	GudangLawan *GudangInfo `json:"gudang_lawan,omitempty"`
}
