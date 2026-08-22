package dto

import (
	"auth-service/internal/entity"

	"github.com/google/uuid"
)

type WilayahResponse struct {
	ID          uuid.UUID `json:"id"`
	NamaWilayah string    `json:"nama_wilayah"`
	KodeWilayah string    `json:"kode_wilayah"`
}

type DaerahResponse struct {
	ID         uuid.UUID `json:"id"`
	NamaDaerah string    `json:"nama_daerah"`
	KodeDaerah string    `json:"kode_daerah"`
}

func FromWilayah(w *entity.Wilayah) WilayahResponse {
	return WilayahResponse{
		ID:          w.ID,
		NamaWilayah: w.NamaWilayah,
		KodeWilayah: w.KodeWilayah,
	}
}

func FromWilayahList(list []entity.Wilayah) []WilayahResponse {
	out := make([]WilayahResponse, 0, len(list))
	for i := range list {
		out = append(out, FromWilayah(&list[i]))
	}
	return out
}

func FromDaerah(d *entity.Daerah) DaerahResponse {
	return DaerahResponse{
		ID:         d.ID,
		NamaDaerah: d.NamaDaerah,
		KodeDaerah: d.KodeDaerah,
	}
}

func FromDaerahList(list []entity.Daerah) []DaerahResponse {
	out := make([]DaerahResponse, 0, len(list))
	for i := range list {
		out = append(out, FromDaerah(&list[i]))
	}
	return out
}
