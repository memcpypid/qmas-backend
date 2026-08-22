package dto

import (
	"stok-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type LogStokMasukResponse struct {
	ID                uuid.UUID  `json:"id"`
	StokMasukHarianID uuid.UUID  `json:"stok_masuk_harian_id"`
	Jam               time.Time  `json:"jam"`
	TipeMasuk         string     `json:"tipe"`
	Jumlah            int        `json:"jumlah"`
	Keterangan        string     `json:"keterangan,omitempty"`
	MutasiStokID      *uuid.UUID `json:"mutasi_stok_id,omitempty"`
	UserID            *uuid.UUID `json:"user_id"`
}

type LogStokKeluarResponse struct {
	ID                 uuid.UUID  `json:"id"`
	StokKeluarHarianID uuid.UUID  `json:"stok_keluar_harian_id"`
	Jam                time.Time  `json:"jam"`
	TipeKeluar         string     `json:"tipe"`
	Jumlah             int        `json:"jumlah"`
	Keterangan         string     `json:"keterangan,omitempty"`
	MutasiStokID       *uuid.UUID `json:"mutasi_stok_id,omitempty"`
	UserID             *uuid.UUID `json:"user_id,omitempty"`
}

type StokMasukHarianResponse struct {
	ID             uuid.UUID              `json:"id"`
	Tanggal        time.Time              `json:"tanggal"`
	GudangID       uuid.UUID              `json:"gudang_id"`
	ProdukID       uuid.UUID              `json:"produk_id"`
	JmlDariPabrik  int                    `json:"jml_dari_pabrik"`
	JmlDariMutasi  int                    `json:"jml_dari_mutasi"`
	ReturKonsumen  int                    `json:"retur_konsumen"`
	StokAkhirBaik  int                    `json:"stok_akhir_baik"`
	StokAkhirRusak int                    `json:"stok_akhir_rusak"`
	TotalStokAkhir int                    `json:"total_stok_akhir"`
	LogsMasuk      []LogStokMasukResponse `json:"logs_masuk"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type StokKeluarHarianResponse struct {
	ID              uuid.UUID               `json:"id"`
	Tanggal         time.Time               `json:"tanggal"`
	GudangID        uuid.UUID               `json:"gudang_id"`
	ProdukID        uuid.UUID               `json:"produk_id"`
	JmlPenjualan    int                     `json:"jml_penjualan"`
	JmlMutasiKeluar int                     `json:"jml_mutasi"`
	CSR             int                     `json:"csr"`
	Promo           int                     `json:"promo"`
	Rusak           int                     `json:"rusak"`
	ReturKePabrik   int                     `json:"retur_ke_pabrik"`
	LogsKeluar      []LogStokKeluarResponse `json:"logs_keluar"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

type MutasiStokResponse struct {
	ID                      uuid.UUID  `json:"id"`
	Tanggal                 time.Time  `json:"tanggal"`
	UserID                  uuid.UUID  `json:"user_id"`
	ProdukID                uuid.UUID  `json:"produk_id"`
	GudangAsalID            uuid.UUID  `json:"gudang_asal_id"`
	StokAsalMasukHarianID   uuid.UUID  `json:"stok_asal_harian_masuk_id"`
	StokAsalKeluarHarianID  uuid.UUID  `json:"stok_asal_harian_keluar_id"`
	GudangTujuanID          uuid.UUID  `json:"gudang_tujuan_id"`
	StokTujuanMasukHarianID *uuid.UUID `json:"stok_tujuan_harian_masuk_id,omitempty"`
	UserVerifikatorID       *uuid.UUID `json:"user_verifikator_id,omitempty"`
	Jumlah                  int        `json:"jumlah"`
	Status                  string     `json:"status"`
	Keterangan              string     `json:"keterangan"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

func FromLogStokMasuk(l *entity.LogStokMasuk) LogStokMasukResponse {
	return LogStokMasukResponse{
		ID:                l.ID,
		StokMasukHarianID: l.StokMasukHarianID,
		Jam:               l.Jam,
		TipeMasuk:         l.TipeMasuk,
		Jumlah:            l.Jumlah,
		Keterangan:        l.Keterangan,
		MutasiStokID:      l.MutasiStokID,
		UserID:            l.UserID,
	}
}

func FromLogStokMasukList(list []entity.LogStokMasuk) []LogStokMasukResponse {
	out := make([]LogStokMasukResponse, 0, len(list))
	for i := range list {
		out = append(out, FromLogStokMasuk(&list[i]))
	}
	return out
}

func FromLogStokKeluar(l *entity.LogStokKeluar) LogStokKeluarResponse {
	return LogStokKeluarResponse{
		ID:                 l.ID,
		StokKeluarHarianID: l.StokKeluarHarianID,
		Jam:                l.Jam,
		TipeKeluar:         l.TipeKeluar,
		Jumlah:             l.Jumlah,
		Keterangan:         l.Keterangan,
		MutasiStokID:       l.MutasiStokID,
		UserID:             l.UserID,
	}
}

func FromLogStokKeluarList(list []entity.LogStokKeluar) []LogStokKeluarResponse {
	out := make([]LogStokKeluarResponse, 0, len(list))
	for i := range list {
		out = append(out, FromLogStokKeluar(&list[i]))
	}
	return out
}

func FromStokMasukHarian(s *entity.StokMasukHarian) StokMasukHarianResponse {
	return StokMasukHarianResponse{
		ID:             s.ID,
		Tanggal:        s.Tanggal,
		GudangID:       s.GudangID,
		ProdukID:       s.ProdukID,
		JmlDariPabrik:  s.JmlDariPabrik,
		JmlDariMutasi:  s.JmlDariMutasi,
		ReturKonsumen:  s.ReturKonsumen,
		StokAkhirBaik:  s.StokAkhirBaik,
		StokAkhirRusak: s.StokAkhirRusak,
		TotalStokAkhir: s.TotalStokAkhir,
		LogsMasuk:      FromLogStokMasukList(s.LogsMasuk),
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}
}

func FromStokMasukHarianList(list []entity.StokMasukHarian) []StokMasukHarianResponse {
	out := make([]StokMasukHarianResponse, 0, len(list))
	for i := range list {
		out = append(out, FromStokMasukHarian(&list[i]))
	}
	return out
}

func FromStokKeluarHarian(s *entity.StokKeluarHarian) StokKeluarHarianResponse {
	return StokKeluarHarianResponse{
		ID:              s.ID,
		Tanggal:         s.Tanggal,
		GudangID:        s.GudangID,
		ProdukID:        s.ProdukID,
		JmlPenjualan:    s.JmlPenjualan,
		JmlMutasiKeluar: s.JmlMutasiKeluar,
		CSR:             s.CSR,
		Promo:           s.Promo,
		Rusak:           s.Rusak,
		ReturKePabrik:   s.ReturKePabrik,
		LogsKeluar:      FromLogStokKeluarList(s.LogsKeluar),
		CreatedAt:       s.CreatedAt,
		UpdatedAt:       s.UpdatedAt,
	}
}

func FromStokKeluarHarianList(list []entity.StokKeluarHarian) []StokKeluarHarianResponse {
	out := make([]StokKeluarHarianResponse, 0, len(list))
	for i := range list {
		out = append(out, FromStokKeluarHarian(&list[i]))
	}
	return out
}

func FromMutasiStok(m *entity.MutasiStok) MutasiStokResponse {
	return MutasiStokResponse{
		ID:                      m.ID,
		Tanggal:                 m.Tanggal,
		UserID:                  m.UserID,
		ProdukID:                m.ProdukID,
		GudangAsalID:            m.GudangAsalID,
		StokAsalMasukHarianID:   m.StokAsalMasukHarianID,
		StokAsalKeluarHarianID:  m.StokAsalKeluarHarianID,
		GudangTujuanID:          m.GudangTujuanID,
		StokTujuanMasukHarianID: m.StokTujuanMasukHarianID,
		UserVerifikatorID:       m.UserVerifikatorID,
		Jumlah:                  m.Jumlah,
		Status:                  m.Status,
		Keterangan:              m.Keterangan,
		CreatedAt:               m.CreatedAt,
		UpdatedAt:               m.UpdatedAt,
	}
}
