package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Request ---

type CreateStokMasukRequest struct {
	GudangID       string  `json:"gudang_id" binding:"required"`
	ProdukID       string  `json:"produk_id" binding:"required"`
	Tanggal        string  `json:"tanggal" binding:"required"`
	Tipe           string  `json:"tipe" binding:"required"`
	Jumlah         int     `json:"jumlah" binding:"required"`
	StokAkhirRusak *int    `json:"stok_akhir_rusak"`
	Keterangan     *string `json:"keterangan"`
}

type CreateStokKeluarRequest struct {
	GudangID   uuid.UUID `json:"gudang_id" binding:"required"`
	ProdukID   uuid.UUID `json:"produk_id" binding:"required"`
	Tanggal    string    `json:"tanggal" binding:"required"`
	Tipe       string    `json:"tipe" binding:"required"`
	Jumlah     int       `json:"jumlah" binding:"required"`
	Keterangan *string   `json:"keterangan"`
}

type CreateMutasiRequest struct {
	ProdukID          uuid.UUID `json:"produk_id" binding:"required"`
	GudangAsalID      uuid.UUID `json:"gudang_asal_id" binding:"required"`
	GudangTujuanID    uuid.UUID `json:"gudang_tujuan_id" binding:"required"`
	StokMasukHarianID uuid.UUID `json:"stok_harian_masuk_id" binding:"required"`
	Jumlah            int       `json:"jumlah" binding:"required"`
	Tanggal           string    `json:"tanggal" binding:"required"`
	Keterangan        *string   `json:"keterangan"`
}

// --- Input (service layer) ---

type CreateStokMasukInput struct {
	GudangID       string
	ProdukID       string
	Tanggal        string
	Tipe           string
	Jumlah         int
	StokAkhirRusak *int
	Keterangan     *string
	UserID         string
}

type CreateStokKeluarInput struct {
	GudangID   uuid.UUID
	ProdukID   uuid.UUID
	Tanggal    string
	Tipe       string
	Jumlah     int
	Keterangan *string
	UserID     string
}

type GetStokGudangInput struct {
	UserID  string
	Tanggal time.Time
}

type CreateMutasiInput struct {
	ProdukID          uuid.UUID
	GudangAsalID      uuid.UUID
	GudangTujuanID    uuid.UUID
	StokMasukHarianID uuid.UUID
	Jumlah            int
	Tanggal           string
	Keterangan        *string
	UserID            string
}

// --- Output ---

type StokGudangResult struct {
	Produk     *ProdukInfo                `json:"produk,omitempty"`
	StokMasuk  []StokMasukHarianResponse  `json:"stok_masuk"`
	StokKeluar []StokKeluarHarianResponse `json:"stok_keluar"`
}

type MutasiListResult struct {
	Produk      *ProdukInfo         `json:"produk,omitempty"`
	Mutasi      MutasiStokResponse  `json:"mutasi"`
	GudangLawan *GudangInfo         `json:"gudang_lawan,omitempty"`
}
