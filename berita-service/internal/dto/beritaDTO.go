package dto

import (
	"berita-service/internal/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MediaBeritaResponse struct {
	ID        primitive.ObjectID `json:"id"`
	ImageURL  string             `json:"image_url"`
	Deskripsi string             `json:"deskripsi,omitempty"`
}

type BeritaResponse struct {
	ID            primitive.ObjectID    `json:"id"`
	Judul         string                `json:"judul"`
	Slug          string                `json:"slug"`
	Deskripsi1    string                `json:"deskripsi1"`
	Deskripsi2    string                `json:"deskripsi2,omitempty"`
	Deskripsi3    string                `json:"deskripsi3,omitempty"`
	KontenLengkap string                `json:"konten_lengkap,omitempty"`
	Publish       bool                  `json:"publish"`
	Status        string                `json:"status"`
	TanggalTerbit time.Time             `json:"tanggal_terbit"`
	Kategori      string                `json:"kategori"`
	WilayahID     string                `json:"wilayah_id"`
	DaerahID      string                `json:"daerah_id"`
	PenulisID     string                `json:"penulis_id"`
	Media         []MediaBeritaResponse `json:"media,omitempty"`
	ViewCount     int64                 `json:"view_count"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     time.Time             `json:"updated_at"`
}

// BeritaWithPenulisResponse adalah tampilan berita dengan nama penulis yang
// sudah di-resolve (bukan 1:1 dengan entity, dipakai khusus GetAllBerita).
type BeritaWithPenulisResponse struct {
	ID            primitive.ObjectID    `json:"id"`
	Judul         string                `json:"judul"`
	Slug          string                `json:"slug"`
	Deskripsi1    string                `json:"deskripsi1"`
	Deskripsi2    string                `json:"deskripsi2,omitempty"`
	Deskripsi3    string                `json:"deskripsi3,omitempty"`
	KontenLengkap string                `json:"konten_lengkap,omitempty"`
	Publish       bool                  `json:"publish"`
	Status        string                `json:"status"`
	TanggalTerbit time.Time             `json:"tanggal_terbit"`
	Kategori      string                `json:"kategori"`
	WilayahID     string                `json:"wilayah_id"`
	DaerahID      string                `json:"daerah_id"`
	Penulis       string                `json:"penulis"`
	Media         []MediaBeritaResponse `json:"media,omitempty"`
	ViewCount     int64                 `json:"view_count"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     time.Time             `json:"updated_at"`
}

func fromMediaList(media []entity.MediaBerita) []MediaBeritaResponse {
	out := make([]MediaBeritaResponse, 0, len(media))
	for _, m := range media {
		out = append(out, MediaBeritaResponse{
			ID:        m.ID,
			ImageURL:  m.ImageURL,
			Deskripsi: m.Deskripsi,
		})
	}
	return out
}

func FromBerita(b *entity.Berita) BeritaResponse {
	return BeritaResponse{
		ID:            b.ID,
		Judul:         b.Judul,
		Slug:          b.Slug,
		Deskripsi1:    b.Deskripsi1,
		Deskripsi2:    b.Deskripsi2,
		Deskripsi3:    b.Deskripsi3,
		KontenLengkap: b.KontenLengkap,
		Publish:       b.Publish,
		Status:        b.Status,
		TanggalTerbit: b.TanggalTerbit,
		Kategori:      b.Kategori,
		WilayahID:     b.WilayahID,
		DaerahID:      b.DaerahID,
		PenulisID:     b.PenulisID,
		Media:         fromMediaList(b.Media),
		ViewCount:     b.ViewCount,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
}

func FromBeritaList(list []entity.Berita) []BeritaResponse {
	out := make([]BeritaResponse, 0, len(list))
	for i := range list {
		out = append(out, FromBerita(&list[i]))
	}
	return out
}

func FromBeritaWithPenulis(b *entity.Berita, penulis string) BeritaWithPenulisResponse {
	return BeritaWithPenulisResponse{
		ID:            b.ID,
		Judul:         b.Judul,
		Slug:          b.Slug,
		Deskripsi1:    b.Deskripsi1,
		Deskripsi2:    b.Deskripsi2,
		Deskripsi3:    b.Deskripsi3,
		KontenLengkap: b.KontenLengkap,
		Publish:       b.Publish,
		Status:        b.Status,
		TanggalTerbit: b.TanggalTerbit,
		Kategori:      b.Kategori,
		WilayahID:     b.WilayahID,
		DaerahID:      b.DaerahID,
		Penulis:       penulis,
		Media:         fromMediaList(b.Media),
		ViewCount:     b.ViewCount,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
}
