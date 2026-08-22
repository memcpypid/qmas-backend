package dto

import (
	"produk-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type KategoriHargaResponse struct {
	ID        uuid.UUID `json:"id"`
	Nama      string    `json:"nama"`
	Kode      string    `json:"kode"`
	Deskripsi string    `json:"deskripsi,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HargaKategoriResponse struct {
	ID           uuid.UUID              `json:"id"`
	ProdukID     uuid.UUID              `json:"produk_id"`
	KategoriID   uuid.UUID              `json:"kategori_id"`
	Kategori     KategoriHargaResponse  `json:"kategori"`
	Harga        float64                `json:"harga"`
	Kode         string                 `json:"kode"`
	HargaDefault bool                   `json:"harga_default"`
	GudangID     *uuid.UUID             `json:"gudang_id,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

func FromKategoriHarga(k *entity.KategoriHarga) KategoriHargaResponse {
	return KategoriHargaResponse{
		ID:        k.ID,
		Nama:      k.Nama,
		Kode:      k.Kode,
		Deskripsi: k.Deskripsi,
		CreatedAt: k.CreatedAt,
		UpdatedAt: k.UpdatedAt,
	}
}

func FromKategoriHargaList(list []entity.KategoriHarga) []KategoriHargaResponse {
	out := make([]KategoriHargaResponse, 0, len(list))
	for i := range list {
		out = append(out, FromKategoriHarga(&list[i]))
	}
	return out
}

func FromHargaKategori(h *entity.HargaKategori) HargaKategoriResponse {
	return HargaKategoriResponse{
		ID:           h.ID,
		ProdukID:     h.ProdukID,
		KategoriID:   h.KategoriID,
		Kategori:     FromKategoriHarga(&h.Kategori),
		Harga:        h.Harga,
		Kode:         h.Kode,
		HargaDefault: h.HargaDefault,
		GudangID:     h.GudangID,
		CreatedAt:    h.CreatedAt,
		UpdatedAt:    h.UpdatedAt,
	}
}

func FromHargaKategoriList(list []entity.HargaKategori) []HargaKategoriResponse {
	out := make([]HargaKategoriResponse, 0, len(list))
	for i := range list {
		out = append(out, FromHargaKategori(&list[i]))
	}
	return out
}
