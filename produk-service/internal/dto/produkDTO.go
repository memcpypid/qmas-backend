package dto

import (
	"produk-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type ProdukFotoResponse struct {
	ID        uuid.UUID `json:"id"`
	ProdukID  uuid.UUID `json:"produk_id"`
	URL       string    `json:"url"`
	IsUtama   bool      `json:"is_utama"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProdukResponse struct {
	ID         uuid.UUID            `json:"id"`
	Nama       string               `json:"nama"`
	Slug       string               `json:"slug"`
	Kemasan    string               `json:"kemasan"`
	JumlahIsi  int                  `json:"jumlah_isi"`
	Satuan     string               `json:"satuan"`
	KodeSKU    string               `json:"kode_sku"`
	Deskripsi  string               `json:"deskripsi"`
	Kategori   string               `json:"kategori"`
	Harga      float64              `json:"harga"`
	FotoProduk []ProdukFotoResponse `json:"foto_produk"`
	CreatedAt  time.Time            `json:"created_at"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

func FromProdukFoto(f *entity.ProdukFoto) ProdukFotoResponse {
	return ProdukFotoResponse{
		ID:        f.ID,
		ProdukID:  f.ProdukID,
		URL:       f.URL,
		IsUtama:   f.IsUtama,
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
	}
}

func FromProdukFotoList(list []entity.ProdukFoto) []ProdukFotoResponse {
	out := make([]ProdukFotoResponse, 0, len(list))
	for i := range list {
		out = append(out, FromProdukFoto(&list[i]))
	}
	return out
}

func FromProduk(p *entity.Produk) ProdukResponse {
	return ProdukResponse{
		ID:         p.ID,
		Nama:       p.Nama,
		Slug:       p.Slug,
		Kemasan:    p.Kemasan,
		JumlahIsi:  p.JumlahIsi,
		Satuan:     p.Satuan,
		KodeSKU:    p.KodeSKU,
		Deskripsi:  p.Deskripsi,
		Kategori:   p.Kategori,
		Harga:      p.Harga,
		FotoProduk: FromProdukFotoList(p.FotoProduk),
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

func FromProdukList(list []entity.Produk) []ProdukResponse {
	out := make([]ProdukResponse, 0, len(list))
	for i := range list {
		out = append(out, FromProduk(&list[i]))
	}
	return out
}
