package dto

import (
	"gudang-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type GudangResponse struct {
	ID        uuid.UUID            `json:"id"`
	Nama      string               `json:"nama"`
	Slug      string               `json:"slug"`
	Alamat    string               `json:"alamat"`
	Tipe      string               `json:"tipe"`
	DaerahID  uuid.UUID            `json:"daerah_id"`
	WilayahID uuid.UUID            `json:"wilayah_id"`
	UserIDs   []GudangUserResponse `json:"user_ids"`
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
	Aktif     bool                 `json:"aktif"`
}

type GudangUserResponse struct {
	GudangID  uuid.UUID `json:"gudang_id"`
	UserID    uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromGudang(g *entity.Gudang) GudangResponse {
	users := make([]GudangUserResponse, 0, len(g.UserIDs))
	for _, u := range g.UserIDs {
		users = append(users, GudangUserResponse{
			GudangID:  u.GudangID,
			UserID:    u.UserID,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		})
	}
	return GudangResponse{
		ID:        g.ID,
		Nama:      g.Nama,
		Slug:      g.Slug,
		Alamat:    g.Alamat,
		Tipe:      g.Tipe,
		DaerahID:  g.DaerahID,
		WilayahID: g.WilayahID,
		UserIDs:   users,
		CreatedAt: g.CreatedAt,
		UpdatedAt: g.UpdatedAt,
		Aktif:     g.Aktif,
	}
}

func FromGudangList(list []entity.Gudang) []GudangResponse {
	out := make([]GudangResponse, 0, len(list))
	for i := range list {
		out = append(out, FromGudang(&list[i]))
	}
	return out
}
